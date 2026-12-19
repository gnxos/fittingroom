package capture

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gnxos/fittingroom/internal/doctor"
)

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{"/": "home", "": "home", "/settings": "settings", "/a/b": "a-b", "/Admin.html": "admin-html", "/x?y=1": "x-y-1"} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCheckBase(t *testing.T) {
	local := []string{"http://localhost:3000", "https://localhost:5173", "http://127.0.0.1:8080", "http://[::1]:9000",
		"http://myapp.test", "http://shop.localhost:3000", "http://mac.local:8000", "http://192.168.1.20:3000", "http://10.0.0.5", "http://172.16.4.2:80"}
	for _, ok := range local {
		if err := CheckBase(ok, false); err != nil {
			t.Errorf("CheckBase(%q) = %v, want nil", ok, err)
		}
	}
	remote := []string{"https://example.com", "http://example.com", "http://8.8.8.8", "http://172.32.0.1", "http://localhost.evil.example", "http://192.169.1.1"}
	for _, bad := range remote {
		if err := CheckBase(bad, false); err == nil {
			t.Errorf("CheckBase(%q) = nil, want an error without --allow-remote", bad)
		}
		if err := CheckBase(bad, true); err != nil {
			t.Errorf("CheckBase(%q, allowRemote) = %v, want nil", bad, err)
		}
	}
	for _, invalid := range []string{"", "localhost:3000", "ftp://localhost", "http://", "not a url"} {
		if err := CheckBase(invalid, true); err == nil {
			t.Errorf("CheckBase(%q) = nil, want an error even with --allow-remote", invalid)
		}
	}
}

func TestRunCapturesScreensAndAudit(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><title>Test page</title><style>@media (prefers-color-scheme: dark){html{background:#000;color:#fff}}</style></head><body><h1>Hello</h1><button>Go</button></body></html>`))
	}))
	defer srv.Close()

	out := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	res, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/", "/about"}, Out: out})
	if err != nil {
		t.Fatal(err)
	}
	if res.Screens < 8 {
		t.Errorf("wrote %d screenshots, want at least 8 (2 pages x 2 themes x 2 devices)", res.Screens)
	}
	for _, name := range []string{"home-desktop-light.png", "home-desktop-dark.png", "about-mobile-light-1.png", "about-mobile-dark-1.png"} {
		fi, err := os.Stat(filepath.Join(out, "screens", name))
		if err != nil || fi.Size() < 500 {
			t.Errorf("missing or empty screenshot %s: %v", name, err)
		}
	}
	data, err := os.ReadFile(filepath.Join(out, "audit.json"))
	if err != nil {
		t.Fatal(err)
	}
	var audit map[string]any
	if err := json.Unmarshal(data, &audit); err != nil {
		t.Fatalf("audit.json is not valid JSON: %v", err)
	}
	home, _ := audit["home-desktop"].(map[string]any)
	if home["title"] != "Test page" {
		t.Errorf("audit for home-desktop has title %v, want %q", home["title"], "Test page")
	}
	if _, ok := audit["errors-mobile-dark"].([]any); !ok {
		t.Error("audit.json is missing the error list for mobile dark")
	}
}

func TestRunRefusesNonLocalAddress(t *testing.T) {
	if _, err := Run(context.Background(), Options{BaseURL: "http://example.com", Paths: []string{"/"}, Out: t.TempDir()}); err == nil {
		t.Fatal("expected an error for an address outside this machine and network")
	}
}

func TestRunExplainsAnUnreachableApp(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := httptest.NewServer(http.NotFoundHandler())
	addr := srv.URL
	srv.Close() // nothing listens here any more
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, err := Run(ctx, Options{BaseURL: addr, Paths: []string{"/"}, Out: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "is your app running") {
		t.Fatalf("got %v, want a hint that the app is not running", err)
	}
}

func TestDiscoverFindsSameSitePagesFromLinks(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><title>t</title><nav>
			<a href="/pricing">Pricing</a> <a href="/settings?tab=1">Settings</a> <a href="/pricing">again</a>
			<a href="/guide.pdf">pdf</a> <a href="#top">top</a> <a href="mailto:a@b.c">mail</a>
			<a href="https://other.example/x">elsewhere</a> <a href="/team/">Team</a> <a href="/preview.html" target="_blank">preview</a></nav>`))
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	got, err := Discover(ctx, Options{BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/", "/pricing", "/settings", "/team/"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("Discover = %v, want %v", got, want)
	}
}

func pageServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><title>t</title><body>" + body + "</body>"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRunStopsWhenAPageShowsPersonalData(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := pageServer(t, `<h1>Members</h1><p>jane.doe@gmail.com</p>`)
	out := t.TempDir()
	shots := filepath.Join(out, "screens")
	_ = os.MkdirAll(shots, 0o755)
	old := filepath.Join(shots, "home-desktop-light.png")
	_ = os.WriteFile(old, []byte("earlier capture"), 0o644)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/"}, Out: out})
	var ude *UserDataError
	if !errors.As(err, &ude) || len(ude.Pages) != 1 || ude.Pages[0].Page != "/" {
		t.Fatalf("got %v, want a UserDataError for /", err)
	}
	if b, _ := os.ReadFile(old); string(b) != "earlier capture" {
		t.Error("the earlier capture must stay untouched when capture is blocked")
	}
	if _, err := os.Stat(filepath.Join(out, "audit.json")); err == nil {
		t.Error("no audit may be written when capture is blocked")
	}
	if strings.Contains(err.Error(), "jane.doe") {
		t.Error("the message must not repeat the full value")
	}
}

func TestRunProceedsWithAllowUserData(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := pageServer(t, `<h1>Members</h1><p>jane.doe@gmail.com</p>`)
	out := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	res, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/"}, Out: out, AllowUserData: true})
	if err != nil || res.Screens == 0 {
		t.Fatalf("got %d screens, %v; want a capture", res.Screens, err)
	}
}

func TestRunNoticesPersonalDataTypedIntoFormFields(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := pageServer(t, `<h1>Profile</h1><input value="someone.real@gmail.com">`)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/"}, Out: t.TempDir()})
	var ude *UserDataError
	if !errors.As(err, &ude) {
		t.Fatalf("got %v, want a UserDataError for the form value", err)
	}
}

func TestRunAcceptsSampleData(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := pageServer(t, `<h1>Members</h1><p>test@example.com, Call 555-0142</p>`)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if _, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/"}, Out: t.TempDir()}); err != nil {
		t.Fatalf("sample data must not block capture: %v", err)
	}
}

func TestAuditMeasuresContrastLabelsHeadingsAndGenericLook(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := pageServer(t, `<h1>Title</h1><h3>Skipped a level</h3>
	<p style="color:#aaa;background:#fff">pale text</p><p style="font-size:9px">tiny</p>
	<button></button><div style="height:40px;background:linear-gradient(90deg,#6d28d9,#3b82f6)">grad</div>`)
	out := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if _, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/"}, Out: out}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(out, "audit.json"))
	var audit map[string]json.RawMessage
	if err := json.Unmarshal(data, &audit); err != nil {
		t.Fatal(err)
	}
	var home map[string]any
	if err := json.Unmarshal(audit["home-desktop"], &home); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"lowContrast", "tinyText", "unlabelled", "headingSkips", "slopGradient", "slopFonts"} {
		if n, _ := home[k].(float64); n < 1 {
			t.Errorf("%s should be at least 1 on this page, got %v", k, home[k])
		}
	}
}

func TestExtraCSSIsInjectedIntoEveryPage(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := pageServer(t, `<h1>Hello</h1>`)
	out := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	css := "h1{font-family:'Previewed Face' !important}"
	if _, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/"}, Out: out, ExtraCSS: css}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(out, "audit.json"))
	if !strings.Contains(string(data), "Previewed Face") {
		t.Fatalf("the audit should see the injected font:\n%s", data)
	}
}

func TestKeptScreensSurviveACapture(t *testing.T) {
	out := t.TempDir()
	screens := filepath.Join(out, "screens")
	os.MkdirAll(screens, 0o755)
	os.MkdirAll(filepath.Join(out, "kept"), 0o755)
	os.WriteFile(filepath.Join(out, "kept", "flow-99-setup-desktop-light.png"), []byte("kept"), 0o644)
	if err := restoreKept(out, screens); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(screens, "flow-99-setup-desktop-light.png")); string(got) != "kept" {
		t.Fatalf("kept screen not restored: %q", got)
	}
}

func TestAuditMeasuresChecklistRules(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/good" {
			_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Good</title><style>html,body{overflow-x:clip}</style></head><body><h1>Hello</h1><p>Reading (2 to check)</p></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Bad</title><style>button{transition:all .2s}.l{text-transform:uppercase;letter-spacing:.1em}</style></head><body><h1>Hello</h1><button>Go</button><span class="l">Label</span><p>Reading · 2 to check</p></body></html>`))
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	out := t.TempDir()
	if _, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/bad", "/good"}, Out: out}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(out, "audit.json"))
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	num := func(page, key string) float64 {
		var m map[string]any
		_ = json.Unmarshal(all[page+"-desktop"], &m)
		v, _ := m[key].(float64)
		return v
	}
	for _, k := range []string{"transitionAll", "trackedCaps", "middleDots", "noClip"} {
		if num("bad", k) < 1 {
			t.Errorf("bad page: %s not measured", k)
		}
		if num("good", k) != 0 {
			t.Errorf("good page: %s = %v, want 0", k, num("good", k))
		}
	}
}

func TestAuditReadsStylesheetRules(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Path == "/good" {
			_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><title>Good</title><style>/* Hallmark · shape: test */
:root{--bg:#fff;--font:Arial,sans-serif;--line:#ccc}body{background:var(--bg);font-family:var(--font)}.g{display:grid;grid-template-columns:minmax(0,1fr)}.c{border:1px solid var(--line);border-radius:8px;padding:12px;width:300px;height:100px}button{transition:opacity .2s}@media (prefers-reduced-motion:reduce){button{transition:none}}</style></head><body><h1>Make this pop</h1><div class="g"><div class="c">One</div></div><a href="#">Next</a><button>Go</button></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><title>Bad</title><style>body{background:#fff;font-family:Arial,sans-serif}.g{display:grid;grid-template-columns:1fr 1fr}.c{border:1px solid #ccc;border-radius:8px;padding:12px;width:400px;height:200px}.d{width:300px;height:100px;border:1px solid #ccc;border-radius:8px;padding:12px}h1 em{font-style:italic}button{transition:opacity .2s}a:focus-visible{outline:2px solid;transition:outline .2s}.cap{text-transform:uppercase;line-height:.9;font-size:20px}.s1{position:sticky;top:0}.tab-radio{position:absolute;top:0}.carousel{animation:slide 10s linear infinite}@keyframes slide{from{opacity:1}to{opacity:.9}}.tooltip:hover{transition-delay:300ms}.tooltip:focus{transition-delay:300ms}:root{--space-4:16px}.pad{padding:13px}.hero{height:100vh}input{border:1px solid #888}input:focus{border:3px solid #00f}.s2{position:sticky;top:0}</style></head><body><h1>Make <em>this</em> pop</h1><p style="opacity:0">Hidden until a script runs</p><div style="font-size:12px;letter-spacing:.1em;text-transform:uppercase">01 / Features</div><h2 style="font-size:32px">Title</h2><svg width="10" height="10"></svg><div>✨</div><span class="cap">Caps</span><video autoplay src="x.mp4"></video><p>10x faster, trusted by 50,000+ teams</p><div class="hero"></div><div style="display:flex;gap:6px"><i style="width:10px;height:10px;border-radius:50%;background:red"></i><i style="width:10px;height:10px;border-radius:50%;background:red"></i><i style="width:10px;height:10px;border-radius:50%;background:red"></i></div><button style="width:60px">A very long button label here</button><input aria-label="n"><input type="radio" class="tab-radio" aria-label="t"><form><button type="submit">Join</button></form><script>document.querySelector("form").addEventListener("submit",function(e){e.preventDefault();alert("Thanks, you are on the list")})</script><div class="carousel">Slide</div><button class="tooltip">Tip</button><p>word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word word </p><div class="g"><div class="c"><div class="d">Inner</div></div></div><a href="#">Next →</a><button>Go</button></body></html>`))
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	out := t.TempDir()
	if _, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/bad", "/good"}, Out: out}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(out, "audit.json"))
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	num := func(page, key string) float64 {
		var m map[string]any
		_ = json.Unmarshal(all[page+"-desktop"], &m)
		v, _ := m[key].(float64)
		return v
	}
	for _, k := range []string{"literalColours", "literalFonts", "gridNoMin", "noReducedMotion", "italicHeading", "cardInCard", "arrows", "hiddenAtRest", "focusTransition", "svgNoName", "eyebrows", "capsTightLeading", "stickyStack", "emoji", "autoplayVideo", "inventedMetrics", "vhHero", "rawSpacing", "borderShift", "browserBar", "labelWrap", "radioTabs", "fakeSend", "autoRotate", "tooltipDelay", "wordBudget", "noStamp"} {
		if num("bad", k) < 1 {
			t.Errorf("bad page: %s not measured", k)
		}
		if num("good", k) != 0 {
			t.Errorf("good page: %s = %v, want 0", k, num("good", k))
		}
	}
}

func TestAuditMeasuresReflexAndFinishRules(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Path == "/good" {
			_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><title>Good</title><meta name="description" content="A good page."><style>:root{--bg:#f6f4ee;--ink:#1c1b19;--accent:#2f5d50;--font:Georgia,serif;caret-color:var(--accent);scrollbar-color:var(--accent) var(--bg)}::selection{background:var(--accent)}body{background:var(--bg);color:var(--ink);font:18px/1.6 var(--font)}h1,h2{text-wrap:balance;font-weight:700}button{background:var(--accent);color:var(--bg);border:0;border-radius:4px;padding:8px 12px}button:active{transform:translateY(1px)}</style></head><body><h1>A clear heading</h1><p>A plain sentence with “quotes” and an ellipsis…</p><button>Go</button></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<!doctype html><html><head><meta charset="utf-8"><style>:root{--paper:#fff;--grey:oklch(50% 0 0);--a:#6366f1;--b:#8b5cf6}h2{background:linear-gradient(90deg,red,blue);-webkit-background-clip:text;background-clip:text;color:transparent}.glow{filter:blur(40px);width:100px;height:100px}h1,h2{font-style:italic}.mono{font-family:monospace;font-size:12px}.caps{text-transform:uppercase;line-height:.9;font-size:20px}.small{font-size:10px}.coin{width:40px;height:40px;border-radius:50%;background:#ccc;display:inline-block}.b1{background:#222;color:#fff;border:0;padding:8px}.b2{background:#a00;color:#fff;border:0;padding:20px;border-radius:20px}.t{transition:margin .3s cubic-bezier(.2,2,.4,1)}.card{border:1px solid #ccc;box-shadow:0 10px 40px rgba(0,0,0,.2);padding:13px}.w{font-weight:300}.w2{font-weight:500}.w3{font-weight:600}.just{text-align:justify}</style></head><body><h1>Big heading</h1><h2>Gradient words</h2><div class="glow"></div><span class="mono">META LABEL</span><span class="caps">Caps lockup</span><p class="small">tiny prose here</p><span class="coin"><svg width="10" height="10"></svg></span><div data-slot="hero" style="width:200px;height:100px"></div><video src="x.mp4"></video><button class="b1">One</button><button class="b2">Two</button><div class="t">Transition</div><div class="card">Card</div><p class="w">Light weight text that is long enough to count</p><p class="w2">Medium weight text that is long enough to count</p><p class="w3">Semibold weight text that is long enough to count</p><p class="just">Justified text that is long enough to wrap onto several lines so that the justify matters here, and keep going on and on.</p><p>He said "hello" and it's fine... really</p><svg width="200" height="200"><path d="M10 100 C 50 20, 120 20, 160 100" fill="#8a6"/><path d="M20 150 C 60 90, 120 90, 180 150" fill="#6a8"/><ellipse cx="100" cy="60" rx="30" ry="20" fill="#ec6"/></svg><div style="display:flex;align-items:flex-start"><div>Short</div><div style="height:120px">Tall</div></div></body></html>`))
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	out := t.TempDir()
	if _, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/bad", "/good"}, Out: out}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(out, "audit.json"))
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	num := func(page, key string) float64 {
		var m map[string]any
		_ = json.Unmarshal(all[page+"-desktop"], &m)
		v, _ := m[key].(float64)
		return v
	}
	for _, k := range []string{"gradientText", "glow", "italicDisplay", "monoCostume", "capsLockup", "strainedText", "iconCoin", "emptyPicture", "videoNoPoster", "pureSurface", "zeroChroma", "stockSwatch", "straightQuotes", "threeDots", "noBalance", "buttonRecipes", "fontWeights", "justifyNoHyphens", "docMeta", "hairlineShadow", "bounceEasing", "noActiveState", "browserSurfaces", "transitionSpacing", "drawnIllustration", "flexUnequal"} {
		if num("bad", k) < 1 {
			t.Errorf("bad page: %s not measured", k)
		}
		if num("good", k) != 0 {
			t.Errorf("good page: %s = %v, want 0", k, num("good", k))
		}
	}
}

func TestAuditFlagsCandidatesForTheJudgedGates(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Path == "/good" {
			_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><title>Good</title></head><body><main><h1>Plant care for small flats</h1><p>Water on a schedule that fits your week.</p></main></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Bad</title><style>section{margin:0 0 40px;background:#fff}.hero{text-align:center}.three{display:flex}.three>div{width:200px}</style></head><body><main><section class="hero"><h1>50%</h1><p>Lede text</p><a href="#">Go</a></section><section class="three"><div><h3>A</h3><p>x</p></div><div><h3>B</h3><p>x</p></div><div><h3>C</h3><p>x</p></div></section><section><h2>Call</h2><a href="#">Start</a></section><section><p>More</p><span>Scroll</span><div class="toast">Saved!</div><div style="width:400px;height:100px;clip-path:polygon(0 0,10% 5%,20% 0,30% 5%,40% 0,50% 5%,60% 0,70% 5%,100% 0,100% 100%,0 100%)"></div><div class="phone-frame" style="width:200px;height:300px"></div></section></main><footer>f</footer></body></html>`))
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	out := t.TempDir()
	if _, err := Run(ctx, Options{BaseURL: srv.URL, Paths: []string{"/bad", "/good"}, Out: out}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(out, "audit.json"))
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	num := func(page, key string) float64 {
		var m map[string]any
		_ = json.Unmarshal(all[page+"-desktop"], &m)
		v, _ := m[key].(float64)
		return v
	}
	for _, k := range []string{"templateShape", "sameSeparation", "centredHero", "bareFigureHead", "decorationText", "celebratoryToast", "imitationMaterial", "fakeProduct"} {
		if num("bad", k) < 1 {
			t.Errorf("bad page: %s not flagged", k)
		}
		if num("good", k) != 0 {
			t.Errorf("good page: %s = %v, want 0", k, num("good", k))
		}
	}
}
