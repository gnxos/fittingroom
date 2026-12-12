// Package recheck turns what the capture measured into fixes, and tests every fix again.
// A fix is a claim of kind "fix"; its Check says how to tell that it is repaired:
//
//	screen:<name>:<device>   the screen was captured (it is no longer skipped)
//	audit:<metric>:<device>  the measured count for that device is 0
package recheck

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

type page struct {
	NoFocus          int    `json:"noFocus"`
	LowContrast      int    `json:"lowContrast"`
	TinyText         int    `json:"tinyText"`
	Unlabelled       int    `json:"unlabelled"`
	HeadingSkips     int    `json:"headingSkips"`
	SlopGradient     int    `json:"slopGradient"`
	SlopRounding     int    `json:"slopRounding"`
	SlopFonts        int    `json:"slopFonts"`
	TransitionAll    int    `json:"transitionAll"`
	TrackedCaps      int    `json:"trackedCaps"`
	MiddleDots       int    `json:"middleDots"`
	NoClip           int    `json:"noClip"`
	LiteralColours   int    `json:"literalColours"`
	LiteralFonts     int    `json:"literalFonts"`
	GridNoMin        int    `json:"gridNoMin"`
	NoReducedMotion  int    `json:"noReducedMotion"`
	ItalicHeading    int    `json:"italicHeading"`
	CardInCard       int    `json:"cardInCard"`
	Arrows           int    `json:"arrows"`
	HiddenAtRest     int    `json:"hiddenAtRest"`
	FocusTransition  int    `json:"focusTransition"`
	SvgNoName        int    `json:"svgNoName"`
	Eyebrows         int    `json:"eyebrows"`
	CapsTightLeading int    `json:"capsTightLeading"`
	StickyStack      int    `json:"stickyStack"`
	Emoji            int    `json:"emoji"`
	AutoplayVideo    int    `json:"autoplayVideo"`
	LabelWrap        int    `json:"labelWrap"`
	TextCovered      int    `json:"textCovered"`
	InventedMetrics  int    `json:"inventedMetrics"`
	FoldMiss         int    `json:"foldMiss"`
	BrowserBar       int    `json:"browserBar"`
	VhHero           int    `json:"vhHero"`
	RawSpacing       int    `json:"rawSpacing"`
	BorderShift      int    `json:"borderShift"`
	NoContainerCap   int    `json:"noContainerCap"`
	RadioTabs        int    `json:"radioTabs"`
	TooltipDelay     int    `json:"tooltipDelay"`
	AutoRotate       int    `json:"autoRotate"`
	FakeSend         int    `json:"fakeSend"`
	WordBudget       int    `json:"wordBudget"`
	NoStamp          int    `json:"noStamp"`
	Text             string `json:"text"`
	OverflowX        int    `json:"overflowX"`
	Imgs             []struct {
		Broken bool `json:"broken"`
	} `json:"imgs"`
	Buttons []struct{ W, H int } `json:"buttons"`
	Icons   []any                `json:"icons"`
}

// pageOnly metrics describe marketing pages. The gate on a mock-up applies them; the recheck of a dense app does not.
var pageOnly = map[string]bool{"wordBudget": true, "noContainerCap": true, "foldMiss": true}

// optIn metrics apply only when asked for: the stamp is Hallmark's provenance mark, not a design property.
var optIn = map[string]bool{"noStamp": true}

// metrics are the measured faults. Small tap targets only count on a phone, where fingers are used.
var metrics = []struct{ name, device, text string }{
	{"noFocus", "", "Some controls show no focus outline when you move with the keyboard."},
	{"overflowX", "mobile", "The page scrolls sideways on a phone."},
	{"brokenImages", "", "Some images do not load."},
	{"smallTargets", "mobile", "Some buttons are smaller than 44px, hard to tap on a phone."},
	{"noFavicon", "desktop", "The page has no favicon (the small icon on the browser tab)."},
	{"errors", "", "The page logs errors in the browser console."},
	{"lowContrast", "desktop", "Some text is hard to read: it has too little contrast with its background."},
	{"unlabelled", "desktop", "Some buttons, links or fields have no name a screen reader can read."},
	{"tinyText", "desktop", "Some text is smaller than 11px."},
	{"headingSkips", "desktop", "Headings skip a level (for example from a main heading straight to a third-level one)."},
	// signs of a generic, machine-made look
	{"slopFonts", "desktop", "Looks generic: the page uses only stock system fonts, so it has no typographic voice."},
	{"slopGradient", "desktop", "Looks generic: a purple-to-blue gradient, the stock look of machine-made pages."},
	{"slopRounding", "desktop", "Looks generic: nearly every shape has the same rounded corners, so nothing stands out."},
	// rules from the design checklist that code can decide
	{"transitionAll", "desktop", "A control animates every property (transition: all), which makes the page feel sluggish and can animate layout."},
	{"trackedCaps", "desktop", "Labels are set in spaced-out capitals, a stock look; use plain sentence case."},
	{"middleDots", "desktop", "Text strings are joined with middle dots (for example \"Reading · 2 to check\"); use words or parentheses."},
	{"noClip", "desktop", "The page does not clip sideways overflow on the page and body (overflow-x: clip), so one wide element can make the whole page scroll."},
	{"literalColours", "desktop", "Colours are written straight into rules instead of coming from named tokens (CSS variables), so the palette cannot be changed in one place."},
	{"literalFonts", "desktop", "Fonts are written straight into rules instead of coming from a token, so the typeface cannot be changed in one place."},
	{"gridNoMin", "desktop", "A grid uses bare fr tracks; use minmax(0, 1fr) so a wide picture or word cannot push the page sideways."},
	{"noReducedMotion", "desktop", "The page animates but has no prefers-reduced-motion rule for people who turn motion off."},
	{"italicHeading", "desktop", "A heading sets one word in italics inside roman text, a stock flourish."},
	{"cardInCard", "desktop", "A bordered or shadowed box sits inside another one (a card inside a card)."},
	{"hiddenAtRest", "desktop", "Content is invisible until a script reveals it (opacity 0 at rest), so it is missing if the script fails or is off."},
	{"focusTransition", "desktop", "The focus ring is animated; it must appear instantly so keyboard users see where they are."},
	{"svgNoName", "desktop", "An SVG has neither aria-hidden nor a label, so screen readers meet an unnamed graphic."},
	{"eyebrows", "desktop", "A small label sits above a heading (an eyebrow, such as \"01 / FEATURES\"), a stock look; let the heading carry it."},
	{"capsTightLeading", "desktop", "Capital letters are set with line height under 1, so lines collide."},
	{"stickyStack", "desktop", "More than one bar sticks to the top of the screen, so they stack and cover the content."},
	{"emoji", "desktop", "Emoji are used as icons; draw real icons instead."},
	{"autoplayVideo", "desktop", "A video autoplays with sound; add muted or drop autoplay."},
	{"labelWrap", "desktop", "A button or navigation label wraps onto more than one line."},
	{"textCovered", "desktop", "Text is painted under another box or picture, so part of it cannot be read."},
	{"inventedMetrics", "desktop", "The copy states a number or claim (for example 10x faster or 50,000+ teams); make sure it is real and supplied by the owner."},
	{"foldMiss", "desktop", "At 1280 x 800 the main heading, the paragraph after it or the first action falls below the first screen."},
	{"browserBar", "desktop", "A hand-drawn browser bar (three small circles in a row) stands in for a real screenshot."},
	{"vhHero", "desktop", "A block is sized in vh, which jumps on phones as the address bar moves; use dvh or a min-height."},
	{"rawSpacing", "desktop", "Spacing is written as raw lengths although the page defines --space tokens; use the tokens."},
	{"borderShift", "desktop", "An input changes its border width on focus, so the field jumps; draw the focus ring with outline."},
	{"noContainerCap", "desktop", "Text runs the full width of a wide window with no max-width on its container, so lines get too long and the layout spreads on big screens."},
	{"radioTabs", "desktop", "CSS-only radio tabs sit at position absolute, top 0, so the page jumps on every click; keep radios in flow or guard with a script."},
	{"tooltipDelay", "desktop", "A tooltip has the same delay on keyboard focus as on hover; make focus instant."},
	{"autoRotate", "desktop", "Content moves on its own (an infinite animation) with no pause on hover and focus."},
	{"fakeSend", "desktop", "A script prints a success message (for example Thanks, you are on the list) with no request behind it."},
	{"wordBudget", "desktop", "More than about 80 words fall in one 900px stretch of the page; cut the copy."},
	{"noStamp", "desktop", "The first line of the CSS is not the Hallmark stamp comment."},
	{"slopCopy", "desktop", "Looks generic: filler or marketing words in the copy (for example \"seamless\" or \"lorem ipsum\")."},
}

// fillerWords are phrases that show up in placeholder or boilerplate copy.
var fillerWords = []string{"lorem ipsum", "your text here", "click here", "unlock the power", "supercharge", "seamless", "revolutionize", "elevate your", "next-generation", "cutting-edge", "game-changing", "your all-in-one"}

type data struct {
	pages  map[string]page // "<page>-<device>"
	errors map[string]int  // "<device>" -> count
	flows  map[string]bool // "<name>|<device>" -> captured
	skips  []struct{ name, device, reason string }
}

func load(project string) (data, error) { return loadDir(datadir.Path(project)) }

func loadDir(dir string) (data, error) {
	d := data{pages: map[string]page{}, errors: map[string]int{}, flows: map[string]bool{}}
	raw, err := os.ReadFile(filepath.Join(dir, "audit.json"))
	if err != nil {
		return d, fmt.Errorf("no capture yet: run the capture first (%w)", err)
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return d, err
	}
	for k, v := range all {
		if strings.HasPrefix(k, "errors-") {
			var list []any
			_ = json.Unmarshal(v, &list)
			parts := strings.Split(k, "-") // errors-<device>-<theme>
			if len(parts) >= 2 {
				d.errors[parts[1]] += len(list)
			}
			continue
		}
		var p page
		if json.Unmarshal(v, &p) == nil {
			d.pages[k] = p
		}
	}
	if fr, err := os.ReadFile(filepath.Join(dir, "flows.json")); err == nil {
		var f struct {
			Screens []struct {
				Name, Device, Reason string
				OK                   bool
			} `json:"screens"`
		}
		_ = json.Unmarshal(fr, &f)
		for _, s := range f.Screens {
			d.flows[s.Name+"|"+s.Device] = s.OK
			if !s.OK {
				d.skips = append(d.skips, struct{ name, device, reason string }{s.Name, s.Device, s.Reason})
			}
		}
	}
	return d, nil
}

// count measures one metric over the pages of a device ("" means every device).
func (d data) count(metric, device string) int {
	if metric == "errors" {
		n := 0
		for dev, c := range d.errors {
			if device == "" || dev == device {
				n += c
			}
		}
		return n
	}
	n := 0
	for k, p := range d.pages {
		if device != "" && !strings.HasSuffix(k, "-"+device) {
			continue
		}
		switch metric {
		case "noFocus":
			n += p.NoFocus
		case "overflowX":
			if p.OverflowX > 0 {
				n++
			}
		case "brokenImages":
			for _, i := range p.Imgs {
				if i.Broken {
					n++
				}
			}
		case "smallTargets":
			for _, b := range p.Buttons {
				if b.W > 0 && b.H > 0 && (b.W < 44 || b.H < 44) {
					n++
				}
			}
		case "lowContrast":
			n += p.LowContrast
		case "unlabelled":
			n += p.Unlabelled
		case "tinyText":
			n += p.TinyText
		case "headingSkips":
			n += p.HeadingSkips
		case "slopFonts":
			n += p.SlopFonts
		case "slopGradient":
			n += p.SlopGradient
		case "slopRounding":
			n += p.SlopRounding
		case "transitionAll":
			n += p.TransitionAll
		case "trackedCaps":
			n += p.TrackedCaps
		case "middleDots":
			n += p.MiddleDots + p.Arrows
		case "noClip":
			n += p.NoClip
		case "literalColours":
			n += p.LiteralColours
		case "literalFonts":
			n += p.LiteralFonts
		case "gridNoMin":
			n += p.GridNoMin
		case "noReducedMotion":
			n += p.NoReducedMotion
		case "italicHeading":
			n += p.ItalicHeading
		case "cardInCard":
			n += p.CardInCard
		case "hiddenAtRest":
			n += p.HiddenAtRest
		case "focusTransition":
			n += p.FocusTransition
		case "svgNoName":
			n += p.SvgNoName
		case "eyebrows":
			n += p.Eyebrows
		case "capsTightLeading":
			n += p.CapsTightLeading
		case "stickyStack":
			n += p.StickyStack
		case "emoji":
			n += p.Emoji
		case "autoplayVideo":
			n += p.AutoplayVideo
		case "labelWrap":
			n += p.LabelWrap
		case "textCovered":
			n += p.TextCovered
		case "inventedMetrics":
			n += p.InventedMetrics
		case "foldMiss":
			n += p.FoldMiss
		case "browserBar":
			n += p.BrowserBar
		case "vhHero":
			n += p.VhHero
		case "rawSpacing":
			n += p.RawSpacing
		case "borderShift":
			n += p.BorderShift
		case "noContainerCap":
			n += p.NoContainerCap
		case "radioTabs":
			n += p.RadioTabs
		case "tooltipDelay":
			n += p.TooltipDelay
		case "autoRotate":
			n += p.AutoRotate
		case "fakeSend":
			n += p.FakeSend
		case "wordBudget":
			n += p.WordBudget
		case "noStamp":
			n += p.NoStamp
		case "slopCopy":
			low := strings.ToLower(p.Text)
			for _, w := range fillerWords {
				if strings.Contains(low, w) {
					n++
				}
			}
		case "noFavicon":
			if len(p.Icons) == 0 {
				n++
			}
		}
	}
	return n
}

// Evaluate says whether a check passes now, and what it saw.
func (d data) Evaluate(check string) (pass bool, detail string, known bool) {
	parts := strings.Split(check, ":")
	switch {
	case len(parts) == 3 && parts[0] == "screen":
		ok, seen := d.flows[parts[1]+"|"+parts[2]]
		if !seen {
			return false, "that screen is not in the last capture", true
		}
		return ok, "captured: " + fmt.Sprint(ok), true
	case len(parts) == 3 && parts[0] == "audit":
		n := d.count(parts[1], parts[2])
		return n == 0, fmt.Sprintf("%d found", n), true
	}
	return false, "", false
}

// Gate lists what is wrong with a page that was just captured into dir (a proposed design, say):
// the generic-look signs and the accessibility faults, on every device. An empty list means clean.
func Gate(dir string) ([]string, error) { return GateWith(dir, GateOptions{}) }

// GateOptions say what kind of page is checked and which opt-in rules apply.
type GateOptions struct{ App, Stamp bool }

// GateScoped is Gate for a page (app false) or an app screen (app true).
func GateScoped(dir string, app bool) ([]string, error) { return GateWith(dir, GateOptions{App: app}) }

// GateWith checks a capture. An app screen is exempt from the page-only rules, as Hallmark exempts it with
// --scope app: the word budget, the container cap and the fold. The stamp applies only with Stamp.
func GateWith(dir string, o GateOptions) ([]string, error) {
	d, err := loadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range metrics {
		if m.name == "noFavicon" || m.name == "noFocus" || m.name == "errors" {
			continue // a mock-up has no icon, and these say nothing about the look
		}
		if (o.App && pageOnly[m.name]) || (optIn[m.name] && !o.Stamp) {
			continue
		}
		dev := ""
		if m.device == "mobile" { // tap size and sideways scrolling only matter on a phone; desktop buttons may be smaller
			dev = "mobile"
		}
		if n := d.count(m.name, dev); n > 0 {
			out = append(out, fmt.Sprintf("%s (%d found)", m.text, n))
		}
	}
	return out, nil
}

// Run adds a fix for every measured fault that has none, tests every fix that has a check,
// and returns one line per fix. Fixes without a check are left for the user to mark.
func Run(project string) ([]string, error) {
	d, err := load(project)
	if err != nil {
		return nil, err
	}
	cs, err := claims.Open(project)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, c := range cs.List() {
		have[c.Check] = true
	}
	var lines []string
	add := func(text, evidence, check string) {
		if have[check] {
			return
		}
		have[check] = true
		if _, err := cs.Add(claims.Claim{Kind: "fix", Text: text, Evidence: evidence, Check: check, Confidence: "high"}); err == nil {
			lines = append(lines, "NEW: "+text)
		}
	}
	for _, s := range d.skips {
		add(fmt.Sprintf("The screen %q could not be reached on %s.", s.name, s.device), "capture skipped it: "+s.reason, "screen:"+s.name+":"+s.device)
	}
	for _, m := range metrics {
		if pageOnly[m.name] || optIn[m.name] {
			continue
		}
		devs := []string{m.device}
		if m.device == "" {
			devs = []string{"desktop", "mobile"}
		}
		for _, dev := range devs {
			if n := d.count(m.name, dev); n > 0 {
				add(m.text+" ("+dev+")", fmt.Sprintf("capture measured %d on %s", n, dev), "audit:"+m.name+":"+dev)
			}
		}
	}
	list := cs.List()
	for _, c := range list {
		if c.Kind != "fix" || c.Check == "" {
			continue
		}
		pass, detail, known := d.Evaluate(c.Check)
		if !known {
			continue
		}
		st := "open"
		if c.Status == "queued" {
			st = "queued" // still broken: it stays queued for Claude
		}
		if pass {
			st = "fixed"
		}
		if c.Status != st {
			if _, err := cs.Update(c.ID, claims.Patch{Status: &st}); err != nil {
				return lines, err
			}
		}
		if pass {
			lines = append(lines, "FIXED: "+c.Text)
		} else {
			lines = append(lines, "STILL OPEN: "+c.Text+" ("+detail+")")
		}
	}
	return lines, nil
}
