package recheck

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

func write(t *testing.T, project, audit, flows string) {
	t.Helper()
	dir, err := datadir.Ensure(project)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "audit.json"), []byte(audit), 0o644)
	os.WriteFile(filepath.Join(dir, "flows.json"), []byte(flows), 0o644)
}

func TestFixesAreFoundThenCheckedAgain(t *testing.T) {
	p := t.TempDir()
	bad := `{"home-mobile":{"noFocus":3,"overflowX":0,"icons":[],"buttons":[{"W":30,"H":30}]},"errors-mobile-light":[]}`
	skipped := `{"screens":[{"name":"Tasks panel","device":"mobile","ok":false,"reason":"not visible"}]}`
	write(t, p, bad, skipped)
	lines, err := Run(p)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"Tasks panel", "focus outline", "smaller than 44px"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing a fix about %q in:\n%s", want, joined)
		}
	}
	// running again must not add the same fixes twice
	cs, _ := claims.Open(p)
	n := len(cs.List())
	if _, err := Run(p); err != nil || len(cs.List()) != n {
		t.Fatalf("a second run added fixes: %d -> %d (%v)", n, len(cs.List()), err)
	}
	// after the repairs are captured, every fix is marked fixed
	good := `{"home-mobile":{"noFocus":0,"overflowX":0,"icons":[{}],"buttons":[{"W":50,"H":50}]},"errors-mobile-light":[]}`
	ok := `{"screens":[{"name":"Tasks panel","device":"mobile","ok":true}]}`
	write(t, p, good, ok)
	if _, err := Run(p); err != nil {
		t.Fatal(err)
	}
	for _, c := range cs.List() {
		if c.Kind == "fix" && c.Status != "fixed" {
			t.Errorf("%q should be fixed, is %s", c.Text, c.Status)
		}
	}
	// a fix that breaks again is reopened
	write(t, p, bad, skipped)
	Run(p)
	reopened := 0
	for _, c := range cs.List() {
		if c.Kind == "fix" && c.Status == "open" {
			reopened++
		}
	}
	if reopened == 0 {
		t.Error("a fault that came back should reopen its fix")
	}
}

func TestNewMeasuresBecomeFixes(t *testing.T) {
	p := t.TempDir()
	page := `{"home-desktop":{"lowContrast":4,"unlabelled":2,"tinyText":0,"headingSkips":1,"slopFonts":1,"slopGradient":0,"slopRounding":0,"icons":[{}],"text":"Seamless, cutting-edge notes"}}`
	write(t, p, page, `{"screens":[]}`)
	lines, err := Run(p)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"too little contrast", "no name a screen reader", "skip a level", "stock system fonts", "filler or marketing"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "smaller than 11px") {
		t.Error("a measure of 0 should not become a fix")
	}
}

func TestAQueuedFixStaysQueuedUntilItPasses(t *testing.T) {
	p := t.TempDir()
	bad := `{"home-mobile":{"noFocus":0,"overflowX":0,"icons":[{}],"buttons":[{"W":30,"H":30}]}}`
	write(t, p, bad, `{"screens":[]}`)
	if _, err := Run(p); err != nil {
		t.Fatal(err)
	}
	cs, _ := claims.Open(p)
	var id string
	for _, c := range cs.List() {
		if c.Kind == "fix" {
			id = c.ID
		}
	}
	queued := "queued"
	_, _ = cs.Update(id, claims.Patch{Status: &queued})
	_, _ = Run(p)
	for _, c := range cs.List() {
		if c.ID == id && c.Status != "queued" {
			t.Fatalf("a still-broken queued fix should stay queued, is %s", c.Status)
		}
	}
	good := `{"home-mobile":{"noFocus":0,"overflowX":0,"icons":[{}],"buttons":[{"W":50,"H":50}]}}`
	write(t, p, good, `{"screens":[]}`)
	_, _ = Run(p)
	for _, c := range cs.List() {
		if c.ID == id && c.Status != "fixed" {
			t.Fatalf("a passing queued fix should be fixed, is %s", c.Status)
		}
	}
}

func TestGateListsGenericLookAndAccessibilityIssues(t *testing.T) {
	d := t.TempDir()
	bad := `{"home-desktop":{"slopFonts":1,"slopGradient":1,"lowContrast":2,"icons":[],"text":"Unlock the power of notes"},"home-mobile":{"overflowX":9,"icons":[]}}`
	if err := os.WriteFile(filepath.Join(d, "audit.json"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err := Gate(d)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(issues, "\n")
	for _, want := range []string{"stock system fonts", "purple-to-blue", "too little contrast", "filler or marketing", "scrolls sideways"} {
		if !strings.Contains(joined, want) {
			t.Errorf("gate missed %q in:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "favicon") {
		t.Error("a mock-up must not be failed for having no favicon")
	}
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"text":"A clear heading"}}`), 0o644)
	if issues, _ := Gate(d); len(issues) != 0 {
		t.Fatalf("a clean page should pass, got %v", issues)
	}
}

func TestGateOnlyCountsSmallButtonsOnAPhone(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"buttons":[{"w":80,"h":30}]},"home-mobile":{"icons":[],"buttons":[{"w":120,"h":48}]}}`), 0o644)
	if issues, _ := Gate(d); len(issues) != 0 {
		t.Fatalf("a 30px desktop button must not fail the gate: %v", issues)
	}
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[]},"home-mobile":{"icons":[],"buttons":[{"w":120,"h":30}]}}`), 0o644)
	if issues, _ := Gate(d); len(issues) != 1 || !strings.Contains(issues[0], "44px") {
		t.Fatalf("a 30px phone button must fail the gate: %v", issues)
	}
}

func TestGateReportsChecklistRules(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"transitionAll":2,"trackedCaps":1,"middleDots":3,"noClip":1}}`), 0o644)
	issues, _ := Gate(d)
	joined := strings.Join(issues, "\n")
	for _, want := range []string{"transition: all", "spaced-out capitals", "middle dots", "overflow-x: clip"} {
		if !strings.Contains(joined, want) {
			t.Errorf("gate missed %q in:\n%s", want, joined)
		}
	}
}

func TestGateReportsStylesheetRules(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"literalColours":3,"literalFonts":1,"gridNoMin":1,"noReducedMotion":1,"italicHeading":1,"cardInCard":2,"hiddenAtRest":1,"focusTransition":1,"svgNoName":1,"eyebrows":1,"capsTightLeading":1,"stickyStack":1,"emoji":1,"autoplayVideo":1,"labelWrap":1,"textCovered":1,"inventedMetrics":1,"foldMiss":1,"browserBar":1,"vhHero":1,"rawSpacing":1,"borderShift":1,"noContainerCap":1,"radioTabs":1,"tooltipDelay":1,"autoRotate":1,"fakeSend":1,"wordBudget":1}}`), 0o644)
	issues, _ := Gate(d)
	joined := strings.Join(issues, "\n")
	for _, want := range []string{"named tokens", "typeface cannot be changed", "minmax(0, 1fr)", "prefers-reduced-motion", "italics", "card inside a card", "invisible until a script", "focus ring is animated", "unnamed graphic", "eyebrow", "line height under 1", "sticks to the top", "Emoji are used", "autoplays with sound", "wraps onto more than one line", "painted under another box", "number or claim", "below the first screen", "hand-drawn browser bar", "sized in vh", "--space tokens", "border width on focus", "max-width", "radio tabs", "same delay on keyboard focus", "no pause on hover", "success message", "900px"} {
		if !strings.Contains(joined, want) {
			t.Errorf("gate missed %q in:\n%s", want, joined)
		}
	}
}

func TestAppScopeSkipsPageOnlyRules(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"wordBudget":1,"noContainerCap":1}}`), 0o644)
	if issues, _ := GateScoped(d, true); len(issues) != 0 {
		t.Fatalf("an app screen is exempt from the word budget and container cap: %v", issues)
	}
	if issues, _ := GateScoped(d, false); len(issues) != 2 {
		t.Fatalf("a page must fail both: %v", issues)
	}
}

func TestStampIsOptIn(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"noStamp":1}}`), 0o644)
	if issues, _ := Gate(d); len(issues) != 0 {
		t.Fatalf("the stamp must not be required unless asked for: %v", issues)
	}
	issues, _ := GateWith(d, GateOptions{Stamp: true})
	if len(issues) != 1 || !strings.Contains(issues[0], "Hallmark stamp") {
		t.Fatalf("with the stamp option it must fail: %v", issues)
	}
}

func TestEveryMeasuredCheckNamesItsGate(t *testing.T) {
	for _, m := range metrics {
		if GateOf[m.name] == "" {
			t.Errorf("check %s has no Hallmark gate in GateOf", m.name)
		}
	}
}

func TestEveryMeasuredCheckReachesTheGate(t *testing.T) {
	skip := map[string]bool{"noFavicon": true, "noFocus": true, "errors": true, "noStamp": true, "phoneMissing": true, "brokenImages": true, "slopCopy": true, "smallTargets": true, "overflowX": true, "sameComposition": true}
	fields := ""
	for _, m := range metrics {
		if !skip[m.name] && m.device != "mobile" {
			fields += `"` + m.name + `":1,`
		}
	}
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{`+fields+`"icons":[]}}`), 0o644)
	issues, err := Gate(d)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(issues, "\n")
	for _, m := range metrics {
		if skip[m.name] || m.device == "mobile" {
			continue
		}
		if m.name == "arrows" || m.name == "middleDots" || m.name == "slopFonts" {
			continue // these reuse another field or another message
		}
		if !strings.Contains(joined, m.text) {
			t.Errorf("check %s never reaches the gate: %q", m.name, m.text)
		}
	}
}

func TestAntislopCommandCoversTheJudgedGates(t *testing.T) {
	_, here, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(here), "..", "..", "commands", "design-slop.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"gate 8", "gate 9", "gate 6b", "gate 46b", "gate 84", "gate 47c", "gate 66", "gate 16"} {
		if !strings.Contains(string(b), g) {
			t.Errorf("/fitting-room:design-slop does not cover Hallmark's judged %s", g)
		}
	}
}

func TestSameCompositionNeedsTwoPagesWithTheSameShape(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"compositionFingerprint":"3:HIB/2:HT/4:HIB/1:A"},"about-desktop":{"icons":[],"compositionFingerprint":"3:HIB/2:HT/4:HIB/1:A"}}`), 0o644)
	if issues, _ := Gate(d); !strings.Contains(strings.Join(issues, "\n"), "same section composition") {
		t.Fatalf("two pages with one shape must be reported: %v", issues)
	}
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"compositionFingerprint":"3:HIB/2:HT/4:HIB/1:A"},"about-desktop":{"icons":[],"compositionFingerprint":"2:H/5:TTT/1:F/2:HB"}}`), 0o644)
	if issues, _ := Gate(d); strings.Contains(strings.Join(issues, "\n"), "same section composition") {
		t.Fatalf("different shapes must not be reported: %v", issues)
	}
}

func TestAllowAcceptsANamedCheck(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "audit.json"), []byte(`{"home-desktop":{"icons":[],"drawnIllustration":2}}`), 0o644)
	if issues, _ := Gate(d); len(issues) != 1 {
		t.Fatalf("the illustration must be reported by default: %v", issues)
	}
	if issues, _ := GateWith(d, GateOptions{Allow: map[string]bool{"drawnIllustration": true}}); len(issues) != 0 {
		t.Fatalf("an allowed check must not be reported: %v", issues)
	}
}

// Every measured check must be named in /fitting-room:design-slop, either as repairable or as one it leaves alone, so a new
// check cannot be added without deciding what --fix does with it.
func TestDesignSlopNamesEveryMeasuredCheck(t *testing.T) {
	_, here, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(here), "..", "..", "commands", "design-slop.md"))
	if err != nil {
		t.Fatal(err)
	}
	for name := range GateOf {
		if !strings.Contains(string(b), "`"+name+"`") {
			t.Errorf("design-slop.md does not say what --fix does with %s", name)
		}
	}
}
