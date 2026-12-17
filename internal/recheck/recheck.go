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
	CompositionFingerprint string `json:"compositionFingerprint"`
	// Extra holds every numeric field of the audit by name, so a new check needs only the audit script and a table row.
	Extra            map[string]float64 `json:"-"`
	NoFocus          int                `json:"noFocus"`
	LowContrast      int                `json:"lowContrast"`
	TinyText         int                `json:"tinyText"`
	Unlabelled       int                `json:"unlabelled"`
	HeadingSkips     int                `json:"headingSkips"`
	SlopGradient     int                `json:"slopGradient"`
	SlopRounding     int                `json:"slopRounding"`
	SlopFonts        int                `json:"slopFonts"`
	TransitionAll    int                `json:"transitionAll"`
	TrackedCaps      int                `json:"trackedCaps"`
	MiddleDots       int                `json:"middleDots"`
	NoClip           int                `json:"noClip"`
	LiteralColours   int                `json:"literalColours"`
	LiteralFonts     int                `json:"literalFonts"`
	GridNoMin        int                `json:"gridNoMin"`
	NoReducedMotion  int                `json:"noReducedMotion"`
	ItalicHeading    int                `json:"italicHeading"`
	CardInCard       int                `json:"cardInCard"`
	Arrows           int                `json:"arrows"`
	HiddenAtRest     int                `json:"hiddenAtRest"`
	FocusTransition  int                `json:"focusTransition"`
	SvgNoName        int                `json:"svgNoName"`
	Eyebrows         int                `json:"eyebrows"`
	CapsTightLeading int                `json:"capsTightLeading"`
	StickyStack      int                `json:"stickyStack"`
	Emoji            int                `json:"emoji"`
	AutoplayVideo    int                `json:"autoplayVideo"`
	LabelWrap        int                `json:"labelWrap"`
	TextCovered      int                `json:"textCovered"`
	InventedMetrics  int                `json:"inventedMetrics"`
	FoldMiss         int                `json:"foldMiss"`
	BrowserBar       int                `json:"browserBar"`
	VhHero           int                `json:"vhHero"`
	RawSpacing       int                `json:"rawSpacing"`
	BorderShift      int                `json:"borderShift"`
	NoContainerCap   int                `json:"noContainerCap"`
	RadioTabs        int                `json:"radioTabs"`
	TooltipDelay     int                `json:"tooltipDelay"`
	AutoRotate       int                `json:"autoRotate"`
	FakeSend         int                `json:"fakeSend"`
	WordBudget       int                `json:"wordBudget"`
	NoStamp          int                `json:"noStamp"`
	Text             string             `json:"text"`
	OverflowX        int                `json:"overflowX"`
	Imgs             []struct {
		Broken bool `json:"broken"`
	} `json:"imgs"`
	Buttons []struct{ W, H int } `json:"buttons"`
	Icons   []any                `json:"icons"`
}

// pageOnly metrics describe marketing pages. The gate on a mock-up applies them; the recheck of a dense app does not.
var pageOnly = map[string]bool{"wordBudget": true, "orphanGrid": true, "noContainerCap": true, "foldMiss": true, "heroLow": true, "templateShape": true, "sameSeparation": true, "centredHero": true, "bareFigureHead": true, "decorationText": true, "sameComposition": true, "stockDisplayFont": true, "sectionGaps": true, "smallSectionHeads": true, "emptyPicture": true, "countingDevice": true, "photoWall": true, "stockClose": true, "wireframeSlots": true, "controlHeight": true, "accentCoverage": true, "namedLook": true, "cardTells": true, "aiChrome": true, "echoedFact": true, "nextSectionY": true, "deadBand": true, "thinSection": true, "pageInvariants": true, "scrollPatterns": true}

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
	{"gradientText", "desktop", "Gradient text: a heading filled with a colour ramp is a stock effect."},
	{"glow", "desktop", "Glow: a blurred orb or halo sits behind the content."},
	{"glassOrbs", "desktop", "Glow: a large radial gradient fills a block with nothing in it."},
	{"stockDisplayFont", "desktop", "The main heading uses a stock face (Inter, Roboto, Open Sans, Poppins, Lato or a system font)."},
	{"fontFamilies", "desktop", "More than three font families are in use."},
	{"italicDisplay", "desktop", "Every heading is italic, an italic display system."},
	{"monoCostume", "desktop", "Monospace is used as costume on small labels and captions that are not code."},
	{"capsLockup", "desktop", "A single-line capital lockup is set tighter than 1.02 line height."},
	{"strainedText", "desktop", "Text strains the eye: prose under 12px, small controls under 11px, or tight leading on multi-line prose."},
	{"proseMeasure", "desktop", "Running prose runs about 88 characters or more per line; keep lines to 45 to 75."},
	{"iconCoin", "desktop", "An icon sits in a coloured coin or tile."},
	{"emptyPicture", "desktop", "A picture slot or large gradient block shows nothing but its own background."},
	{"wireframeSlots", "desktop", "More than five picture slots are empty, so the page reads as a wireframe."},
	{"tinySlots", "desktop", "A picture slot renders under 40px."},
	{"countingDevice", "desktop", "Twenty-four or more identical marks stand for a quantity."},
	{"photoWall", "desktop", "Photographs cover more than a third of the page."},
	{"stockClose", "desktop", "The page closes on an email sign-up, the stock ending."},
	{"deviceFrame", "desktop", "A hand-built phone, laptop or device frame stands in for a real screenshot."},
	{"iconLibraries", "desktop", "Two icon libraries are loaded on one page."},
	{"crampedBox", "desktop", "Text sits tighter inside a filled or side-bordered box than 8px or half its size."},
	{"crowdedHead", "desktop", "A heading is nearer the content above it than the content it heads."},
	{"smallSectionHeads", "desktop", "Section headings are under 40px at 1440 wide."},
	{"sectionGaps", "desktop", "Sections sit under 64px apart, or every gap between them is the same."},
	{"transitionSpacing", "desktop", "A control transitions margin or padding, which animates layout."},
	{"bounceEasing", "desktop", "Bounce or overshoot easing is used on interface state."},
	{"noActiveState", "desktop", "There is no :active or :disabled styling for the controls."},
	{"videoNoPoster", "desktop", "A video has no poster image."},
	{"controlHeight", "desktop", "Controls are outside 44 to 52px tall."},
	{"footerWrap", "desktop", "A footer link, tab or breadcrumb wraps onto a second line."},
	{"pureSurface", "desktop", "A colour token resolves to pure black or white; tint it toward the accent."},
	{"zeroChroma", "desktop", "A neutral colour token has zero chroma, a dead grey next to the accent."},
	{"offScale", "desktop", "Spacing is off the 4px scale in more than three places."},
	{"stockSwatch", "desktop", "The palette uses a framework default (such as Tailwind indigo or violet)."},
	{"straightQuotes", "desktop", "Prose uses straight quotes or apostrophes; use typographic ones."},
	{"threeDots", "desktop", "Prose uses three periods; use a true ellipsis character."},
	{"noBalance", "desktop", "A display heading has no text-wrap: balance."},
	{"buttonRecipes", "desktop", "More than one filled button recipe is in use."},
	{"figuresNoTabular", "desktop", "Display-size figures have no tabular numerals."},
	{"avatarHotlinks", "desktop", "Face photos are hotlinked from a placeholder service."},
	{"lottie", "desktop", "A Lottie animation is used where CSS or SVG would do."},
	{"browserSurfaces", "desktop", "The page has a palette but no ::selection style."},
	{"fontWeights", "desktop", "More than three font weights are in use."},
	{"orphanGrid", "desktop", "A grid leaves one item alone on its last row."},
	{"justifyNoHyphens", "desktop", "Text is justified without hyphens: auto."},
	{"docMeta", "desktop", "The document lacks a language, a title or a meta description."},
	{"hairlineShadow", "desktop", "A hairline border sits under a wide soft shadow on one surface."},
	{"stubLine", "desktop", "A paragraph or heading leaves a stub on its last line."},
	{"accentCoverage", "desktop", "Accent colour covers more than 8% of the first screen."},
	{"accentedWord", "desktop", "One word in a heading is set apart by colour, weight or a highlight."},
	{"namedLook", "desktop", "The page is the named look: cream paper with a serif display head."},
	{"cardTells", "desktop", "Three equal tiles with an icon above a heading, the stock feature row."},
	{"aiChrome", "desktop", "The navigation or footer is the stock one (wordmark, links, button, hairline; or four link columns)."},
	{"echoedFact", "desktop", "One fact (a price, a time, a count) is printed in four or more sections."},
	{"sameHover", "desktop", "The same lift or scale is used on hover for several elements."},
	{"nextSectionY", "desktop", "At 1440 x 900 the next section starts above 760 or below 900."},
	{"deadBand", "desktop", "More than 160px of nothing sits between the hero and the next section."},
	{"thinSection", "desktop", "A section below the hero spans under three quarters of the container."},
	{"scrollPatterns", "desktop", "More than one scroll-choreography pattern is in use."},
	{"chunkyUnderline", "desktop", "An underline is thicker than 2px or offset more than a quarter em."},
	{"helperNoReserve", "desktop", "A helper-text slot has no reserved minimum height, so the form jumps."},
	{"pageInvariants", "desktop", "More than one container width or more than two column gaps on one page."},
	{"sliverText", "desktop", "A block of text is squeezed into a sliver four or more lines tall."},
	{"phoneMissing", "desktop", "About 40 words or more show on a desktop and are hidden on a phone, so phone users miss the content."},
	{"pillRadius", "desktop", "The pill radius is used on five or more things that are not controls, tags or badges."},
	{"drawnIllustration", "desktop", "A drawn illustration: a large SVG of an object, scene or figure stands in for a picture."},
	{"heroLow", "desktop", "The hero content sits low: more space above it than below it."},
	{"flexUnequal", "desktop", "A row of unequal-height items is not centred (align-items: center)."},
	{"outlierRoles", "desktop", "The outlier typeface carries more than one role."},
	{"templateShape", "desktop", "The page is the stock template: a hero, a row of three feature tiles, a short call to action, a footer."},
	{"sameSeparation", "desktop", "Every section is separated the same way with the same gap."},
	{"centredHero", "desktop", "The hero heading, paragraph, action and picture all sit on one centred axis."},
	{"bareFigureHead", "desktop", "A bare figure is the main heading with nothing saying what it means."},
	{"decorationText", "desktop", "Decoration text: rotated or vertical text, scroll cues, a version or beta badge, or a 01 / 4 count."},
	{"celebratoryToast", "desktop", "A celebratory toast or confetti marks an effect the person already sees."},
	{"imitationMaterial", "desktop", "Imitation material: a many-point clip-path or a decorative stripe or grid with nothing under it."},
	{"fakeProduct", "desktop", "A drawn product frame (browser bar or device frame) stands where a real screenshot belongs."},
	{"sameComposition", "desktop", "Several pages share the same section composition in the same order."},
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
			var m map[string]any
			if json.Unmarshal(v, &m) == nil {
				p.Extra = map[string]float64{}
				for name, val := range m {
					if f, ok := val.(float64); ok {
						p.Extra[name] = f
					}
				}
			}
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
		case "sameComposition":
			if p.CompositionFingerprint == "" || !strings.HasSuffix(k, "-desktop") {
				break
			}
			for k2, p2 := range d.pages {
				if k2 > k && strings.HasSuffix(k2, "-desktop") && p2.CompositionFingerprint == p.CompositionFingerprint {
					n++
				}
			}
		case "phoneMissing":
			if strings.HasSuffix(k, "-desktop") {
				if m, ok := d.pages[strings.TrimSuffix(k, "-desktop")+"-mobile"]; ok && missingWords(p.Text, m.Text) >= 40 {
					n++
				}
			}
		default:
			n += int(p.Extra[metric])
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
type GateOptions struct {
	App, Stamp bool
	Allow      map[string]bool // checks the user chose to accept, by name (for example drawnIllustration)
}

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
		if (o.App && pageOnly[m.name]) || (optIn[m.name] && !o.Stamp) || o.Allow[m.name] {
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
		if c.Kind != "fix" || c.Check == "" || c.Status == "struck" { // struck: the user does not want it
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

// GateOf names the Hallmark gate each measured check implements (Floor gates, Reflex gates and F-checks).
// A dash marks a check of our own that no Hallmark gate describes (for example console errors).
var GateOf = map[string]string{
	"templateShape":     "8",
	"sameSeparation":    "9",
	"centredHero":       "6b",
	"bareFigureHead":    "46b",
	"decorationText":    "66",
	"celebratoryToast":  "16",
	"imitationMaterial": "47c",
	"fakeProduct":       "84",
	"sameComposition":   "32",
	"drawnIllustration": "80",
	"heroLow":           "44a",
	"flexUnequal":       "F12",
	"outlierRoles":      "F13",
	"pillRadius":        "F7",
	"accentCoverage":    "23",
	"accentedWord":      "38iii",
	"namedLook":         "65",
	"cardTells":         "3",
	"aiChrome":          "42",
	"echoedFact":        "69",
	"sameHover":         "11",
	"nextSectionY":      "44c",
	"deadBand":          "79",
	"thinSection":       "77",
	"scrollPatterns":    "F8",
	"chunkyUnderline":   "F11",
	"helperNoReserve":   "F14",
	"pageInvariants":    "F15",
	"sliverText":        "F17",
	"phoneMissing":      "F25",
	"arrows":            "63",
	"autoRotate":        "18",
	"autoplayVideo":     "28a",
	"avatarHotlinks":    "F9",
	"borderShift":       "39a",
	"bounceEasing":      "12",
	"brokenImages":      "76",
	"browserBar":        "47a,84",
	"browserSurfaces":   "F16",
	"buttonRecipes":     "F4",
	"capsLockup":        "55b",
	"capsTightLeading":  "55a",
	"cardInCard":        "4",
	"controlHeight":     "39b",
	"countingDevice":    "82",
	"crampedBox":        "72",
	"crowdedHead":       "71",
	"deviceFrame":       "47b,84",
	"docMeta":           "F23",
	"emoji":             "30a",
	"emptyPicture":      "81",
	"errors":            "-",
	"eyebrows":          "54",
	"fakeSend":          "70",
	"figuresNoTabular":  "F6",
	"focusTransition":   "15",
	"foldMiss":          "44b",
	"fontFamilies":      "37",
	"fontWeights":       "F19",
	"footerWrap":        "49b",
	"glassOrbs":         "29",
	"glow":              "29",
	"gradientText":      "2b",
	"gridNoMin":         "50",
	"hairlineShadow":    "F24",
	"headingSkips":      "F21",
	"hiddenAtRest":      "62",
	"iconCoin":          "F5",
	"iconLibraries":     "30b",
	"inventedMetrics":   "46a",
	"italicDisplay":     "38ii",
	"italicHeading":     "38i",
	"justifyNoHyphens":  "F22",
	"labelWrap":         "49a",
	"literalColours":    "48,7a",
	"literalFonts":      "48",
	"lottie":            "F10",
	"lowContrast":       "40,41",
	"middleDots":        "63",
	"monoCostume":       "64",
	"noActiveState":     "26b",
	"noBalance":         "F3",
	"noClip":            "34",
	"noContainerCap":    "44d",
	"noFavicon":         "F23",
	"noFocus":           "26a",
	"noReducedMotion":   "27",
	"noStamp":           "20",
	"offScale":          "24b",
	"orphanGrid":        "F20",
	"overflowX":         "34",
	"photoWall":         "83",
	"proseMeasure":      "25",
	"pureSurface":       "7b",
	"radioTabs":         "53",
	"rawSpacing":        "24a",
	"sectionGaps":       "59",
	"slopCopy":          "19",
	"slopFonts":         "1",
	"slopGradient":      "2a",
	"slopRounding":      "F7",
	"smallSectionHeads": "78",
	"smallTargets":      "39b",
	"stickyStack":       "56",
	"stockClose":        "85",
	"stockDisplayFont":  "1",
	"stockSwatch":       "74",
	"straightQuotes":    "F1",
	"strainedText":      "75",
	"stubLine":          "F26",
	"svgNoName":         "33",
	"textCovered":       "73",
	"threeDots":         "F2",
	"tinySlots":         "F18",
	"tinyText":          "75",
	"tooltipDelay":      "17",
	"trackedCaps":       "67",
	"transitionAll":     "10a",
	"transitionSpacing": "10b",
	"unlabelled":        "F21",
	"vhHero":            "6a",
	"videoNoPoster":     "28b",
	"wireframeSlots":    "68",
	"wordBudget":        "58",
	"zeroChroma":        "22",
}

// missingWords counts the distinct words of a desktop page's text that its phone version does not show.
func missingWords(desktop, mobile string) int {
	have := map[string]int{}
	for _, w := range strings.Fields(strings.ToLower(mobile)) {
		have[w]++
	}
	n := 0
	for _, w := range strings.Fields(strings.ToLower(desktop)) {
		if have[w] > 0 {
			have[w]--
		} else {
			n++
		}
	}
	return n
}
