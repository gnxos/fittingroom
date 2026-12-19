// Package design holds a small library of design systems, each a set of semantic tokens, and
// turns one into CSS that can be previewed on the user's own site or applied to it.
package design

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gnxos/fittingroom/internal/datadir"
)

// System is one design system. Tokens are semantic: what a value is for, not what it is called in any app.
type System struct {
	Name   string            `json:"name"`
	Feel   string            `json:"feel"`
	Tokens map[string]string `json:"tokens"`
	Dark   map[string]string `json:"dark,omitempty"` // colours only, for people whose device is dark
}

// Systems is the library. Fonts are named with a fallback so a page without the font still reads.
var Systems = []System{
	{"warm-paper", "Warm and calm, like a good notebook: cream paper, soft corners, a serif for headings.", map[string]string{
		"bg": "#faf5ec", "surface": "#fffdf8", "text": "#2b2520", "muted": "#6b6259", "line": "#e5dccd", "accent": "#b4532a", "on-accent": "#ffffff",
		"radius": "14px", "border": "1px", "font-display": "'Fraunces', Georgia, serif", "font-body": "'Nunito Sans', system-ui, sans-serif"}, nil},
	{"quiet-ink", "Plain and precise: white, near-black ink, one blue accent, small corners, a sturdy sans.", map[string]string{
		"bg": "#ffffff", "surface": "#f7f7f8", "text": "#16181d", "muted": "#5c616b", "line": "#dcdee3", "accent": "#1f4fd8", "on-accent": "#ffffff",
		"radius": "4px", "border": "1px", "font-display": "'IBM Plex Sans', system-ui, sans-serif", "font-body": "'IBM Plex Sans', system-ui, sans-serif"}, nil},
	{"bold-blocks", "Loud and clear: flat colour blocks, thick black borders, square corners, a geometric sans.", map[string]string{
		"bg": "#fff7d6", "surface": "#ffffff", "text": "#111111", "muted": "#4a4a4a", "line": "#111111", "accent": "#e8412c", "on-accent": "#ffffff",
		"radius": "0px", "border": "3px", "font-display": "'Space Grotesk', system-ui, sans-serif", "font-body": "'DM Sans', system-ui, sans-serif"}, nil},
	// from web-design-systems/designs/printout (light theme)
	{"printout", "Printed on dotted paper: two-pixel ink boxes, square corners, one signal blue, pixel headings over a book serif.", map[string]string{
		"bg": "#fafaf5", "surface": "#f3f1e8", "text": "#1a1a1a", "muted": "#62625f", "line": "#1a1a1a", "accent": "#3553ff", "on-accent": "#fafaf5",
		"radius": "0px", "border": "2px", "font-display": "'VT323', ui-monospace, monospace", "font-body": "'Literata', Georgia, serif"}, nil},
}

// Get finds a system by name.
func Get(name string) (System, error) {
	var names []string
	for _, s := range Systems {
		if s.Name == name {
			return s, nil
		}
		names = append(names, s.Name)
	}
	return System{}, fmt.Errorf("no design system %q; the choices are %s", name, strings.Join(names, ", "))
}

// Map says which of the app's own CSS variables hold each token, for example {"bg": "--background"}.
type Map map[string]string

// LoadMap reads .fitting-room/tokenmap.json. A missing file is not an error: it returns nil.
func LoadMap(project string) (Map, error) {
	data, err := os.ReadFile(filepath.Join(datadir.Path(project), "tokenmap.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m Map
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("tokenmap.json is not valid: %w", err)
	}
	return m, nil
}

// darkColours is each system's dark palette: colours only, since radius, borders and fonts do not change with the scheme.
var darkColours = map[string]map[string]string{
	"warm-paper":  {"bg": "#1e1a16", "surface": "#27221d", "text": "#f1e9dc", "muted": "#b3a897", "line": "#3a332b", "accent": "#e08a5f", "on-accent": "#1e1a16"},
	"quiet-ink":   {"bg": "#0f1115", "surface": "#171a20", "text": "#e8eaee", "muted": "#9aa1ad", "line": "#2a2f38", "accent": "#6c8cff", "on-accent": "#0f1115"},
	"bold-blocks": {"bg": "#1a1608", "surface": "#25200c", "text": "#fff7d6", "muted": "#cfc7a3", "line": "#fff7d6", "accent": "#ff6a4f", "on-accent": "#111111"},
	"printout":    {"bg": "#0a0d1a", "surface": "#131830", "text": "#e8e6dc", "muted": "#a3a6b0", "line": "#e8e6dc", "accent": "#6b8eff", "on-accent": "#0a0d1a"},
}

func init() {
	for i := range Systems {
		Systems[i].Dark = darkColours[Systems[i].Name]
	}
}

// vars writes the app's variables for the tokens given, skipping any the map does not name.
func vars(tokens map[string]string, m Map) string {
	keys := make([]string, 0, len(tokens))
	for k := range tokens {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		if v := m[k]; v != "" {
			fmt.Fprintf(&b, "  %s: %s;\n", v, tokens[k])
		}
	}
	return b.String()
}

// Root is the :root block for the app's own variables, then the dark palette for people whose device is
// set to dark. Tokens the map does not name are left out.
func Root(s System, m Map) string {
	css := ":root{\n" + vars(s.Tokens, m) + "}\n"
	if d := s.Dark; d != nil {
		css += "@media (prefers-color-scheme: dark){\n:root{\n" + vars(d, m) + "}\n}\n"
	}
	return css
}

// Preview is CSS injected into every page of a capture. It sets the app's variables (when mapped)
// and, as a floor, the page's own background, text and font, so a preview shows something even
// when the app's styles do not use variables. It is only ever injected into a browser tab; it never touches the project.
func Preview(s System, m Map) string {
	t := s.Tokens
	css := Root(s, m) + fmt.Sprintf("html,body{background:%s !important;color:%s !important;font-family:%s !important}\nh1,h2,h3{font-family:%s !important}\n",
		t["bg"], t["text"], t["font-body"], t["font-display"])
	if d := s.Dark; d != nil { // a dark capture must show the dark palette, not the light one forced on top
		css += fmt.Sprintf("@media (prefers-color-scheme: dark){html,body{background:%s !important;color:%s !important}}\n", d["bg"], d["text"])
	}
	return css
}

// Choice is the design system the user picked.
type Choice struct {
	System string `json:"system"`
	At     string `json:"at"`
}

// Choose records the choice in .fitting-room/design.json.
func Choose(project, name string) (Choice, error) {
	if _, err := Find(project, name); err != nil {
		return Choice{}, err
	}
	dir, err := datadir.Ensure(project)
	if err != nil {
		return Choice{}, err
	}
	c := Choice{System: name, At: time.Now().Format("2006-01-02")}
	data, _ := json.MarshalIndent(c, "", " ")
	return c, os.WriteFile(filepath.Join(dir, "design.json"), data, 0o644)
}

// Chosen returns the recorded choice, or false when none was made.
func Chosen(project string) (Choice, bool) {
	data, err := os.ReadFile(filepath.Join(datadir.Path(project), "design.json"))
	var c Choice
	if err != nil || json.Unmarshal(data, &c) != nil || c.System == "" {
		return Choice{}, false
	}
	return c, true
}

// PreviewDir is where a preview capture of one system is kept.
func PreviewDir(project, name string) string {
	return filepath.Join(datadir.Path(project), "previews", name)
}

// The mark that the design system is settled: the board then opens Design straight at the screens.
func donePath(project string) string { return filepath.Join(datadir.Path(project), "design-done") }

// Done reports whether the design system was marked complete.
func Done(project string) bool {
	_, err := os.Stat(donePath(project))
	return err == nil
}

// SetDone marks the design system complete, or opens it again.
func SetDone(project string, done bool) error {
	if !done {
		if err := os.Remove(donePath(project)); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if _, err := datadir.Ensure(project); err != nil {
		return err
	}
	return os.WriteFile(donePath(project), nil, 0o644)
}
