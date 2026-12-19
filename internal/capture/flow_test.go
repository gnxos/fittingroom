package capture

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/gnxos/fittingroom/internal/doctor"
)

func writeFlow(t *testing.T, content string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "flow.json")
	if err := os.WriteFile(f, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestLoadFlowAcceptsAGoodFileAndDefaultsThePath(t *testing.T) {
	got, err := LoadFlow(writeFlow(t, `{"screens":[{"name":"Week","actions":["click:#week","wait:300"]},{"name":"Menu","path":"/app","actions":["click:text=Create"],"devices":["mobile"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Path != "/" || got[1].Path != "/app" || !got[0].on("desktop") || got[1].on("desktop") || !got[1].on("mobile") {
		t.Errorf("got %+v", got)
	}
}

func TestLoadFlowRejectsMistakesBeforeAnyBrowserOpens(t *testing.T) {
	cases := map[string]string{
		"not json":         `nope`,
		"no screens":       `{"screens":[]}`,
		"no name":          `{"screens":[{"name":" ","actions":[]}]}`,
		"relative path":    `{"screens":[{"name":"x","path":"app"}]}`,
		"typing is out":    `{"screens":[{"name":"x","actions":["type:#a=hello"]}]}`,
		"keys are out":     `{"screens":[{"name":"x","actions":["key:Enter"]}]}`,
		"wait too long":    `{"screens":[{"name":"x","actions":["wait:60000"]}]}`,
		"wait not number":  `{"screens":[{"name":"x","actions":["wait:soon"]}]}`,
		"too many actions": `{"screens":[{"name":"x","actions":["click:a","click:a","click:a","click:a","click:a","click:a","click:a","click:a","click:a"]}]}`,
		"bad device":       `{"screens":[{"name":"x","devices":["tablet"]}]}`,
	}
	for name, content := range cases {
		if _, err := LoadFlow(writeFlow(t, content)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if _, err := LoadFlow(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("a missing file must be an error")
	}
}

const navPage = `<!doctype html><title>App</title><style>@media (prefers-color-scheme: dark){html{background:#000;color:#fff}}</style><body>
<nav><button id="t1" onclick="show('a')">Week</button> <button id="t2" onclick="show('b')">Reports</button>
 <button id="del" onclick="fetch('/deleted')">Delete account</button>
 <button id="reveal" onclick="pii.style.display='block'">Contacts</button>
 <a id="out" href="@@OTHER@@/elsewhere">Elsewhere</a>
 <button class="gone" style="display:none">Hidden</button></nav>
<div id="a">Week view</div><div id="b" style="display:none">Reports view</div>
<div id="pii" style="display:none">jane.doe@gmail.com</div>
<script>function show(x){a.style.display=x=='a'?'block':'none';b.style.display=x=='b'?'block':'none'}</script></body>`

func navApp(t *testing.T) (app *httptest.Server, deleted *atomic.Int32) {
	t.Helper()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<title>other</title>other site"))
	}))
	t.Cleanup(other.Close)
	deleted = new(atomic.Int32)
	app = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/deleted" {
			deleted.Add(1)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(strings.ReplaceAll(navPage, "@@OTHER@@", other.URL)))
	}))
	t.Cleanup(app.Close)
	return app, deleted
}

func TestFlowCapturesNavigationAndRefusesTheRest(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	app, deleted := navApp(t)
	out := t.TempDir()
	desk := []string{"desktop"}
	flow := []Screen{
		{Name: "Week view", Path: "/", Devices: desk},
		{Name: "Reports", Path: "/", Actions: []string{"click:#t2"}, Devices: desk},
		{Name: "Reports by text", Path: "/", Actions: []string{"click:text=Reports"}, Devices: desk},
		{Name: "Delete", Path: "/", Actions: []string{"click:text=Delete account"}, Devices: desk},
		{Name: "Missing", Path: "/", Actions: []string{"click:#nope"}, Devices: desk},
		{Name: "Hidden", Path: "/", Actions: []string{"click:.gone"}, Devices: desk},
		{Name: "Elsewhere", Path: "/", Actions: []string{"click:#out"}, Devices: desk},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	res, err := Run(ctx, Options{BaseURL: app.URL, Paths: []string{"/"}, Out: out, Flow: flow})
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]FlowResult{}
	for _, f := range res.Flow {
		byName[f.Name] = f
	}
	for _, name := range []string{"Week view", "Reports", "Reports by text"} {
		if !byName[name].OK {
			t.Errorf("%s should be captured: %+v", name, byName[name])
		}
	}
	wantReason := map[string]string{"Delete": "changes data", "Missing": "nothing on the page matches", "Hidden": "not visible", "Elsewhere": "left the app"}
	for name, want := range wantReason {
		if f := byName[name]; f.OK || !strings.Contains(f.Reason, want) {
			t.Errorf("%s: got %+v, want skipped with %q", name, f, want)
		}
	}
	if deleted.Load() != 0 {
		t.Error("the Delete button must never be clicked")
	}
	for _, file := range []string{"flow-01-week-view-desktop-light.png", "flow-02-reports-desktop-dark.png", "flow-03-reports-by-text-desktop-light.png"} {
		if fi, err := os.Stat(filepath.Join(out, "screens", file)); err != nil || fi.Size() < 500 {
			t.Errorf("missing screenshot %s: %v", file, err)
		}
	}
	for _, file := range []string{"flow-04-delete-desktop-light.png", "flow-05-missing-desktop-light.png"} {
		if _, err := os.Stat(filepath.Join(out, "screens", file)); err == nil {
			t.Errorf("%s must not exist for a skipped screen", file)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "flows.json")); err != nil {
		t.Error("flows.json should record what happened to each screen")
	}
}

func TestFlowScreensAreScannedForPersonalDataToo(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	app, _ := navApp(t)
	flow := []Screen{{Name: "Contacts", Path: "/", Actions: []string{"click:text=Contacts"}, Devices: []string{"desktop"}}}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	out := t.TempDir()
	_, err := Run(ctx, Options{BaseURL: app.URL, Paths: []string{"/"}, Out: out, Flow: flow})
	var ude *UserDataError
	if !errors.As(err, &ude) || len(ude.Pages) != 1 || ude.Pages[0].Page != "screen: Contacts" {
		t.Fatalf("got %v, want personal data found on the Contacts screen (the plain pages are clean)", err)
	}
	if shots, _ := filepath.Glob(filepath.Join(out, "screens", "*.png")); len(shots) != 0 {
		t.Errorf("nothing may be saved when a screen is blocked, found %d files", len(shots))
	}
	if _, err := Run(ctx, Options{BaseURL: app.URL, Paths: []string{"/"}, Out: t.TempDir(), Flow: flow, AllowUserData: true}); err != nil {
		t.Errorf("with the flag it should capture: %v", err)
	}
}

func TestEachScreenStartsFromAFreshLoad(t *testing.T) {
	if _, ok := doctor.Chrome(); !ok {
		t.Skip("Chrome is not installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><title>t</title><button id="open" onclick="dlg.style.display='block'">Open</button><div id="dlg" style="display:none">dialog</div>`))
	}))
	defer srv.Close()
	actx, cancel := allocator(context.Background(), Options{BaseURL: srv.URL})
	defer cancel()
	ctx, cancelC := chromedp.NewContext(actx)
	defer cancelC()
	ctx, cancelT := context.WithTimeout(ctx, 60*time.Second)
	defer cancelT()

	if why, err := openScreen(ctx, srv.URL, Screen{Name: "open", Path: "/", Actions: []string{"click:#open"}}, ""); err != nil || why != "" {
		t.Fatalf("opening the dialog: %q, %v", why, err)
	}
	// Same page, only the hash differs: without a real reload the dialog would stay open.
	if why, err := openScreen(ctx, srv.URL, Screen{Name: "next", Path: "/#week"}, ""); err != nil || why != "" {
		t.Fatalf("next screen: %q, %v", why, err)
	}
	var shown string
	if err := chromedp.Run(ctx, chromedp.Evaluate(`document.getElementById('dlg').style.display`, &shown)); err != nil {
		t.Fatal(err)
	}
	if shown != "none" {
		t.Errorf("the previous screen's dialog leaked into the next one (display=%q)", shown)
	}
}
