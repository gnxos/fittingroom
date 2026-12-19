// Package capture takes screenshots and a design audit of a running local app by driving
// the machine's own Chrome through the DevTools protocol.
package capture

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

//go:embed audit.js
var auditJS string

// wideJS runs at 1920 x 1080 and returns 1 when the page's text has no max-width on any container,
// or sits closer than 120px to the left edge.
// foldJS runs at 1280 x 800: 1 when the main heading, the paragraph after it or the first link or button after it ends below the first screen.
const foldJS = `(() => { const h = document.querySelector('h1'); if (!h) return 0; const after = e => h.compareDocumentPosition(e) & Node.DOCUMENT_POSITION_FOLLOWING; const lede = [...document.querySelectorAll('p')].find(after), act = [...document.querySelectorAll('a[href], button')].find(after); const bottom = e => e ? e.getBoundingClientRect().bottom + scrollY : 0; return Math.max(bottom(h), bottom(lede), bottom(act)) > innerHeight ? 1 : 0; })()`

const wideJS = `(() => { const own = e => [...e.childNodes].some(n => n.nodeType === 3 && n.textContent.trim()); const els = [...document.querySelectorAll('body *')].filter(e => own(e) && e.getClientRects().length > 0 && getComputedStyle(e).visibility !== 'hidden');
  const noCap = els.some(e => { if (e.getBoundingClientRect().width <= 1100) return false; for (let n = e; n && n !== document.body && n !== document.documentElement; n = n.parentElement) if (getComputedStyle(n).maxWidth !== 'none') return false; return true; });
  const left = els.length ? Math.min(...els.map(e => e.getBoundingClientRect().left)) : 999; return noCap || left < 120 ? 1 : 0; })()`

// Options says what to capture and where the results go.
type Options struct {
	BaseURL string   // address of the running app, for example http://localhost:3000
	Paths   []string // pages to capture, for example "/" and "/settings"
	Out     string   // the .fitting-room folder; screens/ and audit.json are written inside
	// AllowRemote lets capture open addresses outside this machine and network, for a
	// deployed site the user owns. Off by default.
	AllowRemote bool
	// AllowUserData lets capture go ahead when pages look like they show personal data.
	// Off by default: capture stops and tells the user instead.
	AllowUserData bool
	// Flow lists extra screens reached by clicking (tabs, menus, panels). Optional.
	Flow []Screen
	// ExtraCSS is injected into every page after it loads, to preview another look on the user's
	// own site. It only changes the browser tab; nothing is written to the project.
	ExtraCSS string
}

// Result says what a capture produced.
type Result struct {
	Screens int
	Pages   []string // the pages captured, found automatically when none were given
	Flow    []FlowResult
}

type view struct {
	device string
	w, h   int64
	mobile bool
}

var views = []view{{"desktop", 1440, 900, false}, {"mobile", 390, 844, true}}

const (
	maxHeight = 3600 // taller pages are cut here so screenshots stay readable
	settle    = 1500 * time.Millisecond
)

var nonWord = regexp.MustCompile(`\W+`)

// Slug turns a URL path into a file-name part: "/" becomes "home", "/a/b" becomes "a-b".
func Slug(path string) string {
	s := strings.Trim(nonWord.ReplaceAllString(strings.Trim(path, "/"), "-"), "-")
	if s == "" {
		return "home"
	}
	return strings.ToLower(s)
}

// IsLocalHost reports whether host is on this machine or a private network: localhost and
// development domains (.localhost, .local, .test), loopback, private and link-local addresses.
func IsLocalHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".test") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast())
}

// CheckBase validates the app address. http and https are accepted. Addresses outside this
// machine and network are refused unless allowRemote is set, because capture is meant for
// apps being built here, and what a page says is read later by an agent.
func CheckBase(base string, allowRemote bool) error {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return fmt.Errorf("%q is not a valid address; use something like http://localhost:3000", base)
	}
	if IsLocalHost(u.Hostname()) || allowRemote {
		return nil
	}
	return fmt.Errorf("%q is not on this machine or network. Capture is meant for the app you are building; "+
		"to capture a deployed site you own, add --allow-remote", u.Hostname())
}

// pageTextJS returns what a person could read on the page: its text and the values typed
// into its form fields (passwords and hidden fields excluded).
const pageTextJS = `(() => document.body.innerText + "\n" + [...document.querySelectorAll('input:not([type=password]):not([type=hidden]),textarea,select')].map(e => e.value).join("\n"))()`

// scanPages opens every page once, before anything is captured or written, and reports
// the ones that look like they show personal data.
func scanPages(ctx context.Context, o Options) ([]PageHits, error) {
	actx, cancel := allocator(ctx, o)
	defer cancel()
	bctx, cancelB := chromedp.NewContext(actx)
	defer cancelB()
	dismissDialogs(bctx)
	if err := chromedp.Run(bctx, emulation.SetDeviceMetricsOverride(1440, 900, 1, false)); err != nil {
		return nil, fmt.Errorf("could not start Chrome: %w (is Google Chrome installed?)", err)
	}
	var found []PageHits
	for _, p := range o.Paths {
		var text string
		target := strings.TrimRight(o.BaseURL, "/") + p
		if err := chromedp.Run(bctx, chromedp.Navigate(target), chromedp.Sleep(settle), chromedp.Evaluate(pageTextJS, &text)); err != nil {
			return nil, fmt.Errorf("open %s: %w", target, explain(o, err))
		}
		if hits := ScanText(text); len(hits) > 0 {
			found = append(found, PageHits{Page: p, Hits: hits})
		}
	}
	for _, sc := range o.Flow {
		reason, err := openScreen(bctx, o.BaseURL, sc, "")
		if err != nil {
			return nil, fmt.Errorf("screen %q: %w", sc.Name, explain(o, err))
		}
		if reason != "" {
			continue // reported later as skipped
		}
		var text string
		if err := chromedp.Run(bctx, chromedp.Evaluate(pageTextJS, &text)); err != nil {
			return nil, err
		}
		if hits := ScanText(text); len(hits) > 0 {
			found = append(found, PageHits{Page: "screen: " + sc.Name, Hits: hits})
		}
	}
	return found, nil
}

// linkJS lists the same-site pages a page links to, in document order. A link that opens a new tab is a document or
// preview, not a screen of the app, so it is left out.
const linkJS = `(() => [...document.querySelectorAll('a[href]:not([target=_blank])')].map(a => { try { const u = new URL(a.href, location.href); return u.origin === location.origin ? u.pathname : null } catch (e) { return null } }).filter(Boolean))()`

var assetExt = regexp.MustCompile(`(?i)\.(pdf|png|jpe?g|gif|svg|webp|ico|zip|gz|json|xml|txt|css|js|mp4|mp3|woff2?)$`)

const maxDiscovered = 8

// Discover opens the app's home page and returns it plus the pages it links to on the
// same site (at most eight), so the user does not have to list them.
func Discover(ctx context.Context, o Options) ([]string, error) {
	actx, cancel := allocator(ctx, o)
	defer cancel()
	bctx, cancelB := chromedp.NewContext(actx)
	defer cancelB()
	var links []string
	err := chromedp.Run(bctx,
		emulation.SetDeviceMetricsOverride(1440, 900, 1, false),
		chromedp.Navigate(strings.TrimRight(o.BaseURL, "/")+"/"), chromedp.Sleep(settle),
		chromedp.Evaluate(linkJS, &links))
	if err != nil {
		return nil, explain(o, err)
	}
	pages, seen := []string{"/"}, map[string]bool{"/": true}
	for _, l := range links {
		if len(pages) >= maxDiscovered {
			break
		}
		if !seen[l] && !assetExt.MatchString(l) {
			seen[l] = true
			pages = append(pages, l)
		}
	}
	return pages, nil
}

func explain(o Options, err error) error {
	if strings.Contains(err.Error(), "ERR_CONNECTION_REFUSED") {
		return fmt.Errorf("could not reach %s: is your app running on that address?", o.BaseURL)
	}
	return err
}

func allocator(ctx context.Context, o Options) (context.Context, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.Flag("hide-scrollbars", true))
	if u, err := url.Parse(o.BaseURL); err == nil && IsLocalHost(u.Hostname()) {
		// Local dev servers often use self-signed certificates.
		opts = append(opts, chromedp.Flag("ignore-certificate-errors", true))
	}
	return chromedp.NewExecAllocator(ctx, opts...)
}

// Run captures every path in every view and theme, replacing any earlier capture. With no
// paths it discovers them from the app's own links.
func Run(ctx context.Context, o Options) (Result, error) {
	if err := CheckBase(o.BaseURL, o.AllowRemote); err != nil {
		return Result{}, err
	}
	if len(o.Paths) == 0 {
		pages, err := Discover(ctx, o)
		if err != nil {
			return Result{}, err
		}
		o.Paths = pages
	}
	res := Result{Pages: o.Paths}
	if !o.AllowUserData {
		found, err := scanPages(ctx, o)
		if err != nil {
			return res, err
		}
		if len(found) > 0 {
			return res, &UserDataError{Pages: found}
		}
	}
	// Pictures are taken aside and swapped in at the end, so the board never reads a half-written set.
	final := filepath.Join(o.Out, "screens")
	dir := final + ".new"
	if err := os.RemoveAll(dir); err != nil {
		return res, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return res, err
	}

	actx, cancel := allocator(ctx, o)
	defer cancel()
	bctx, cancelB := chromedp.NewContext(actx)
	defer cancelB()

	audit := map[string]any{}
	for _, v := range views {
		for _, scheme := range []string{"light", "dark"} {
			n, errs, err := captureView(bctx, o, v, scheme, dir, audit, &res)
			res.Screens += n
			if err != nil {
				return res, err
			}
			audit["errors-"+v.device+"-"+scheme] = errs
		}
	}
	dropTwinScheme(dir)
	if err := restoreKept(o.Out, dir); err != nil {
		return res, err
	}
	if err := os.RemoveAll(final); err != nil {
		return res, err
	}
	if err := os.Rename(dir, final); err != nil {
		return res, err
	}
	data, err := json.MarshalIndent(audit, "", " ")
	if err != nil {
		return res, err
	}
	if len(o.Flow) > 0 {
		fd, _ := json.MarshalIndent(map[string]any{"screens": res.Flow}, "", " ")
		if err := os.WriteFile(filepath.Join(o.Out, "flows.json"), fd, 0o644); err != nil {
			return res, err
		}
	}
	return res, os.WriteFile(filepath.Join(o.Out, "audit.json"), data, 0o644)
}

func captureView(bctx context.Context, o Options, v view, scheme, dir string, audit map[string]any, res *Result) (int, []string, error) {
	tctx, cancel := chromedp.NewContext(bctx)
	defer cancel()
	dismissDialogs(tctx)

	var mu sync.Mutex
	errs := []string{}
	chromedp.ListenTarget(tctx, func(ev any) {
		mu.Lock()
		defer mu.Unlock()
		switch e := ev.(type) {
		case *runtime.EventExceptionThrown:
			errs = append(errs, "exception: "+e.ExceptionDetails.Error())
		case *runtime.EventConsoleAPICalled:
			if e.Type == runtime.APITypeError && len(e.Args) > 0 {
				errs = append(errs, "console.error: "+strings.Trim(string(e.Args[0].Value), `"`))
			}
		case *network.EventLoadingFailed:
			if !e.Canceled {
				errs = append(errs, "request failed: "+e.ErrorText)
			}
		}
	})
	setup := chromedp.Tasks{
		emulation.SetDeviceMetricsOverride(v.w, v.h, 1, v.mobile),
		emulation.SetEmulatedMedia().WithFeatures([]*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: scheme}}),
	}
	if err := chromedp.Run(tctx, setup); err != nil {
		return 0, nil, fmt.Errorf("could not start Chrome: %w (is Google Chrome installed?)", err)
	}

	n := 0
	for _, p := range o.Paths {
		target := strings.TrimRight(o.BaseURL, "/") + p
		if err := chromedp.Run(tctx, chromedp.Navigate(target), chromedp.Sleep(settle)); err != nil {
			return n, nil, fmt.Errorf("open %s: %w", target, explain(o, err))
		}
		if err := injectCSS(tctx, o.ExtraCSS); err != nil {
			return n, nil, err
		}
		shots, err := shoot(tctx, dir, fmt.Sprintf("%s-%s-%s", Slug(p), v.device, scheme), v)
		n += shots
		if err != nil {
			return n, nil, err
		}
		if scheme == "light" {
			var a any
			// a real key press first, so scripted focus() shows the keyboard focus ring a keyboard user would see
			if err := chromedp.Run(tctx, chromedp.KeyEvent(kb.Tab), chromedp.Evaluate("("+auditJS+")()", &a, func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) })); err == nil {
				if m, ok := a.(map[string]any); ok && v.device == "desktop" {
					// the same page at 1920 x 1080: does the container stop growing, and are the gutters wide enough?
					var wide int
					if chromedp.Run(tctx, emulation.SetDeviceMetricsOverride(1920, 1080, 1, false), chromedp.Sleep(300*time.Millisecond), chromedp.Evaluate(wideJS, &wide)) == nil {
						m["noContainerCap"] = wide
					}
					var fold int
					if chromedp.Run(tctx, emulation.SetDeviceMetricsOverride(1280, 800, 1, false), chromedp.Sleep(300*time.Millisecond), chromedp.Evaluate(foldJS, &fold)) == nil {
						m["foldMiss"] = fold
					}
					_ = chromedp.Run(tctx, emulation.SetDeviceMetricsOverride(int64(v.w), int64(v.h), 1, v.mobile))
				}
				audit[Slug(p)+"-"+v.device] = a
			}
		}
	}
	for i, sc := range o.Flow {
		if !sc.on(v.device) {
			continue
		}
		reason, err := openScreen(tctx, o.BaseURL, sc, o.ExtraCSS)
		if err != nil {
			return n, nil, fmt.Errorf("screen %q: %w", sc.Name, explain(o, err))
		}
		if reason == "" {
			tag := fmt.Sprintf("flow-%02d-%s-%s-%s", i+1, Slug(sc.Name), v.device, scheme)
			var shots int
			var err error
			if sc.clicks() {
				// what a click opens sits where the person is looking, not at the top of the page
				var buf []byte
				if err = chromedp.Run(tctx, chromedp.CaptureScreenshot(&buf)); err == nil {
					name := tag
					if v.mobile {
						name += "-1"
					}
					shots, err = 1, os.WriteFile(filepath.Join(dir, name+".png"), buf, 0o644)
				}
			} else {
				shots, err = shoot(tctx, dir, tag, v)
			}
			n += shots
			if err != nil {
				return n, nil, err
			}
		}
		if scheme == "light" { // report each screen once per device
			res.Flow = append(res.Flow, FlowResult{Name: sc.Name, Device: v.device, OK: reason == "", Reason: reason})
		}
	}
	mu.Lock()
	defer mu.Unlock()
	return n, errs, nil
}

// shoot saves one screenshot of the whole page. The phone one keeps its "-1" name, which the readers expect.
func shoot(ctx context.Context, dir, tag string, v view) (int, error) {
	// a pinned bar would be drawn across the middle of a whole-page picture; unpinned it sits where it belongs
	const unstick = `document.querySelectorAll('*').forEach(e => { if (getComputedStyle(e).position === 'sticky') e.style.position = 'static' })`
	var h float64
	if err := chromedp.Run(ctx, chromedp.Evaluate(unstick, nil), chromedp.Evaluate(`document.documentElement.scrollHeight`, &h)); err != nil {
		return 0, err
	}
	if v.device == "mobile" {
		tag += "-1"
	}
	return 1, clip(ctx, filepath.Join(dir, tag+".png"), 0, float64(v.w), min(h, maxHeight))
}

func clip(ctx context.Context, file string, y, w, h float64) error {
	var buf []byte
	err := chromedp.Run(ctx, chromedp.ActionFunc(func(c context.Context) error {
		var err error
		buf, err = page.CaptureScreenshot().WithCaptureBeyondViewport(true).
			WithClip(&page.Viewport{X: 0, Y: y, Width: w, Height: h, Scale: 1}).Do(c)
		return err
	}))
	if err != nil {
		return err
	}
	return os.WriteFile(file, buf, 0o644)
}

// restoreKept copies screenshots from <out>/kept into the screens folder after a capture, so screens
// that cannot be reached by clicking (a first-run setup page, which needs an empty database) survive
// the next capture. The files must be named like captures, for example flow-99-setup-desktop-light.png.
func restoreKept(out, screens string) error {
	files, _ := filepath.Glob(filepath.Join(out, "kept", "*.png"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(screens, filepath.Base(f)), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
