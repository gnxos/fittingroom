package capture

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/storage"
	"github.com/chromedp/chromedp"
)

// Screen is a view of the app that is reached by clicking: a tab, a menu, a panel, a dialog.
// It is loaded fresh from Path, then Actions run in order, then it is photographed.
type Screen struct {
	Name    string   `json:"name"`
	Path    string   `json:"path"`    // page to load first; "/" when empty
	Actions []string `json:"actions"` // "click:<css selector>", "click:text=<visible text>", "wait:<ms>"
	Devices []string `json:"devices"` // "desktop", "mobile"; both when empty
	Trail   string   `json:"trail"`   // optional: the names a person clicks, "Design > Screens"
}

// FlowResult says whether one screen was captured on one device.
type FlowResult struct {
	Name   string `json:"name"`
	Device string `json:"device"`
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"` // why it was skipped
}

const (
	maxScreens = 40
	maxActions = 8
	maxWait    = 5000
)

var actionRe = regexp.MustCompile(`^(click|wait):(.+)$`)

// LoadFlow reads and checks a flow file: {"screens": [...]}. Mistakes are reported before any
// browser opens.
func LoadFlow(file string) ([]Screen, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var f struct {
		Screens []Screen `json:"screens"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w", file, err)
	}
	if len(f.Screens) == 0 || len(f.Screens) > maxScreens {
		return nil, fmt.Errorf("%s must list between 1 and %d screens", file, maxScreens)
	}
	for i := range f.Screens {
		s := &f.Screens[i]
		if strings.TrimSpace(s.Name) == "" {
			return nil, fmt.Errorf("screen %d has no name", i+1)
		}
		if s.Path == "" {
			s.Path = "/"
		}
		if !strings.HasPrefix(s.Path, "/") {
			return nil, fmt.Errorf("screen %q: path must start with /", s.Name)
		}
		if len(s.Actions) > maxActions {
			return nil, fmt.Errorf("screen %q: at most %d actions", s.Name, maxActions)
		}
		for _, a := range s.Actions {
			m := actionRe.FindStringSubmatch(a)
			if m == nil {
				return nil, fmt.Errorf("screen %q: unknown action %q (use click:<selector> or wait:<ms>)", s.Name, a)
			}
			if ms, err := strconv.Atoi(m[2]); m[1] == "wait" && (err != nil || ms < 0 || ms > maxWait) {
				return nil, fmt.Errorf("screen %q: wait must be 0 to %d ms", s.Name, maxWait)
			}
		}
		for _, d := range s.Devices {
			if d != "desktop" && d != "mobile" {
				return nil, fmt.Errorf("screen %q: device must be desktop or mobile, not %q", s.Name, d)
			}
		}
	}
	return f.Screens, nil
}

func (s Screen) on(device string) bool {
	if len(s.Devices) == 0 {
		return true
	}
	for _, d := range s.Devices {
		if d == device {
			return true
		}
	}
	return false
}

// clicks says whether the screen is reached by clicking, not by its address alone.
func (s Screen) clicks() bool {
	return slices.ContainsFunc(s.Actions, func(a string) bool { return strings.HasPrefix(a, "click:") })
}

// clickJS clicks the first visible element for a selector, but only if it is plain
// navigation: anything whose label says it changes data, or that submits a form, is refused.
// It returns "" on success, otherwise the reason.
const clickJS = `(sel) => {
  const DENY = /\b(delete|remove|erase|reset|clear|save|submit|send|invite|pay|buy|purchase|sign out|log out|logout|confirm|unsubscribe)\b/i;
  const visible = e => { const r = e.getBoundingClientRect(), c = getComputedStyle(e); return r.width > 0 && r.height > 0 && c.visibility !== 'hidden' && c.display !== 'none'; };
  let els;
  if (sel.startsWith('text=')) {
    const want = sel.slice(5).trim().toLowerCase();
    els = [...document.querySelectorAll('button,a,[role=tab],[role=button],[role=menuitem],summary,label,li')]
      .filter(e => (e.innerText || e.getAttribute('aria-label') || '').trim().toLowerCase() === want);
  } else {
    try { els = [...document.querySelectorAll(sel)]; } catch (e) { return 'not a valid selector: ' + sel; }
  }
  if (!els.length) return 'nothing on the page matches ' + sel;
  const el = els.find(visible);
  if (!el) return sel + ' exists but is not visible at this screen size';
  const label = [el.innerText, el.getAttribute('aria-label'), el.title, el.value].filter(Boolean).join(' ').trim();
  if (DENY.test(label) || (el.type === 'submit' && el.form)) return 'refused: "' + label.slice(0, 40) + '" looks like it changes data';
  el.scrollIntoView({block: 'center'});
  el.focus({preventScroll: true}); // a real click focuses the button; menus that open on focus need it
  el.click();
  return '';
}`

// openScreen loads the screen's page and runs its actions. reason is non-empty when the screen
// cannot be reached (it is skipped, not an error); err is a real failure.
func openScreen(ctx context.Context, base string, s Screen, css string) (reason string, err error) {
	// Leaving through a blank page forces a real reload: navigating to the same page with
	// only a different #hash would keep the previous screen's open dialog or panel.
	// What an earlier screen saved (an open panel, the chosen tab) must not show up in this one.
	var origin string
	if u, e := url.Parse(base); e == nil {
		origin = u.Scheme + "://" + u.Host
	}
	if err := chromedp.Run(ctx, chromedp.Navigate("about:blank"), storage.ClearDataForOrigin(origin, "local_storage"), chromedp.Navigate(strings.TrimRight(base, "/")+s.Path), chromedp.Sleep(settle)); err != nil {
		return "", err
	}
	if err := injectCSS(ctx, css); err != nil {
		return "", err
	}
	for _, a := range s.Actions {
		m := actionRe.FindStringSubmatch(a)
		if m[1] == "wait" {
			ms, _ := strconv.Atoi(m[2])
			if err := chromedp.Run(ctx, chromedp.Sleep(time.Duration(ms)*time.Millisecond)); err != nil {
				return "", err
			}
			continue
		}
		var why string
		call := fmt.Sprintf("(%s)(%s)", clickJS, jsString(m[2]))
		if err := chromedp.Run(ctx, chromedp.Evaluate(call, &why), chromedp.Sleep(settle/2)); err != nil {
			return "", err
		}
		if why != "" {
			return why, nil
		}
	}
	var now string
	if err := chromedp.Run(ctx, chromedp.Evaluate(`location.href`, &now)); err != nil {
		return "", err
	}
	if b, e1 := url.Parse(base); e1 == nil {
		if n, e2 := url.Parse(now); e2 == nil && n.Host != b.Host {
			return "the click left the app (went to " + n.Host + ")", nil
		}
	}
	return "", nil
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// dismissDialogs closes any alert, confirm or prompt the app opens, so a click can never
// block the browser or approve something.
func dismissDialogs(ctx context.Context) {
	chromedp.ListenTarget(ctx, func(ev any) {
		if _, ok := ev.(*page.EventJavascriptDialogOpening); ok {
			go func() { _ = chromedp.Run(ctx, page.HandleJavaScriptDialog(false)) }()
		}
	})
}

// injectCSS adds a style element to the open page. An empty string does nothing.
func injectCSS(ctx context.Context, css string) error {
	if css == "" {
		return nil
	}
	q, _ := json.Marshal(css)
	js := "(()=>{const s=document.createElement('style');s.id='fitting-room-preview';s.textContent=" + string(q) + ";document.head.appendChild(s);})()"
	return chromedp.Run(ctx, chromedp.Evaluate(js, nil))
}
