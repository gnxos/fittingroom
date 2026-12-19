package design

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gnxos/fittingroom/internal/styles"
)

// themePrefix keeps Hallmark's theme names apart from the built-in systems.
const themePrefix = "hallmark-"

// Theme is one of the installed Hallmark themes: a System plus what the gallery shows and searches.
type Theme struct {
	System
	Title    string `json:"title"`
	Keywords string `json:"keywords"`
	Picture  string `json:"picture"`
}

// ThemeDir is where the installed Hallmark style keeps its themes.
func ThemeDir(project string) string {
	return filepath.Join(styles.Dir(project, "hallmark"), "references", "themes")
}

var (
	slugRe   = regexp.MustCompile(`^[a-z0-9-]+$`)
	declRe   = regexp.MustCompile(`(--[a-z0-9-]+)\s*:\s*([^;{}\n]+);`)
	colourRe = regexp.MustCompile(`^(#[0-9a-fA-F]{3,8}|(oklch|oklab|hsl|rgb)a?\([0-9a-z.%\s/,+-]+\))$`)
	fontRe   = regexp.MustCompile(`^[A-Za-z0-9 ,'"-]+$`)
	lengthRe = regexp.MustCompile(`^(0|[0-9.]+(px|rem|em))$`)
)

// The theme files are someone else's text and their values end up in CSS, so each one must be a plain
// colour, font list or length. Nothing else in the file is used.
var themeTokens = []struct {
	token, variable, fallback string
	ok                        *regexp.Regexp
}{
	{"bg", "--color-paper", "", colourRe},
	{"surface", "--color-paper-2", "", colourRe},
	{"text", "--color-ink", "", colourRe},
	{"muted", "--color-muted", "", colourRe},
	{"line", "--color-rule", "", colourRe},
	{"accent", "--color-accent", "", colourRe},
	{"on-accent", "--color-accent-ink", "", colourRe},
	{"font-display", "--font-display", "", fontRe},
	{"font-body", "--font-body", "", fontRe},
	{"radius", "--radius-card", "0", lengthRe},
	{"border", "--rule-hair", "1px", lengthRe},
}

// parseTheme reads a theme file; ok is false when a colour or font is missing or is not plain.
func parseTheme(slug, text string) (Theme, bool) {
	t := Theme{System: System{Name: themePrefix + slug, Tokens: map[string]string{}}, Title: slug, Picture: slug + ".jpg"}
	head, rest, found := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---")
	if !found {
		return t, false
	}
	for _, l := range strings.Split(head, "\n") {
		switch k, v, _ := strings.Cut(l, ":"); k {
		case "name":
			t.Title = strings.TrimSpace(v)
		case "genre":
			t.Feel = strings.TrimSpace(v)
		case "keywords":
			t.Keywords = strings.TrimSpace(v)
		}
	}
	vars := map[string]string{}
	for _, m := range declRe.FindAllStringSubmatch(rest, -1) {
		if _, seen := vars[m[1]]; !seen { // the first block is the theme; later ones are variants
			vars[m[1]] = strings.TrimSpace(m[2])
		}
	}
	for _, k := range themeTokens {
		v := vars[k.variable]
		if ref, ok := strings.CutPrefix(v, "var("); ok { // "the same as that one"; still checked below
			v = vars[strings.TrimSuffix(ref, ")")]
		}
		if !k.ok.MatchString(v) {
			if v = k.fallback; v == "" {
				return t, false
			}
		}
		t.Tokens[k.token] = v
	}
	return t, true
}

// Themes lists the installed Hallmark themes that have a picture and readable colours.
func Themes(project string) []Theme {
	out := []Theme{}
	entries, _ := os.ReadDir(ThemeDir(project))
	for _, e := range entries {
		slug, md := strings.CutSuffix(e.Name(), ".md")
		if !md || !slugRe.MatchString(slug) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(ThemeDir(project), e.Name()))
		if err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(ThemeDir(project), slug+".jpg")); err != nil {
			continue
		}
		if t, ok := parseTheme(slug, string(data)); ok {
			out = append(out, t)
		}
	}
	return out
}

// Find is Get, plus the project's installed themes.
func Find(project, name string) (System, error) {
	s, err := Get(name)
	if err == nil {
		return s, nil
	}
	if c, ok := CustomSystem(project); ok && name == CustomName {
		return c, nil
	}
	for _, l := range Looks(project) {
		if l.Name == name {
			return l.system(), nil
		}
	}
	for _, t := range Themes(project) {
		if t.Name == name {
			return t.System, nil
		}
	}
	return System{}, fmt.Errorf("%w, or a hallmark- theme", err)
}
