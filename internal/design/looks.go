package design

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/gnxos/fittingroom/internal/datadir"
)

// LookPrefix keeps a project's own looks apart from the built-in systems and Hallmark's themes.
const LookPrefix = "look-"

// Look is a design system the person made or Claude wrote from a style: the same tokens as any system,
// plus where it came from. It lives in .fitting-room/looks/ and is only ever used on a preview or an apply.
type Look struct {
	Name   string            `json:"name"`
	Feel   string            `json:"feel"`
	Why    string            `json:"why,omitempty"`
	Style  string            `json:"style,omitempty"` // the style skill it was written from; empty for a hand-tuned look
	Tokens map[string]string `json:"tokens"`
	Dark   map[string]string `json:"dark,omitempty"`
}

func looksDir(project string) string { return filepath.Join(datadir.Path(project), "looks") }

var darkTokens = []string{"bg", "surface", "text", "muted", "line", "accent", "on-accent"}

// Optional parts of a system beyond the eleven every system has: the colours of states, a shadow, a spacing
// unit and the base text size. A look may leave them out; if it has one it must be plain.
var (
	shadowRe    = regexp.MustCompile(`^(none|(inset )?-?[0-9.]+(px)? -?[0-9.]+(px)? [0-9.]+(px)?( -?[0-9.]+(px)?)? (#[0-9a-fA-F]{3,8}|rgba?\([0-9., %/]+\)))$`)
	extraTokens = []struct {
		token string
		ok    *regexp.Regexp
	}{{"success", colourRe}, {"warning", colourRe}, {"danger", colourRe}, {"shadow", shadowRe}, {"space", lengthRe}, {"text-size", lengthRe}}
	darkExtras = []string{"success", "warning", "danger"}
)

// plain says whether every optional value a look carries is a plain one; empty ones are dropped.
func (l Look) plain() error {
	for _, k := range extraTokens {
		if v := l.Tokens[k.token]; v == "" {
			delete(l.Tokens, k.token)
		} else if !k.ok.MatchString(v) {
			return fmt.Errorf("%s is not a plain value: %q", k.token, v)
		}
	}
	for _, k := range darkExtras {
		if v := l.Dark[k]; v != "" && !colourRe.MatchString(v) {
			return fmt.Errorf("dark %s is not a plain colour: %q", k, v)
		}
	}
	return nil
}

// SaveLook checks every value is a plain colour, font list or length (the values end up in CSS), then stores it.
func SaveLook(project string, l Look) (System, error) {
	slug := strings.TrimPrefix(l.Name, LookPrefix)
	if !slugRe.MatchString(slug) || len(slug) > 40 {
		return System{}, errors.New("a look's name is lower-case words with dashes, up to 40 letters")
	}
	if len([]rune(l.Feel)) > 200 || len([]rune(l.Why)) > 300 || !slugRe.MatchString(l.Style+"x") && l.Style != "" {
		return System{}, errors.New("keep the feel under 200 characters, the reason under 300, and name the style as one word")
	}
	for _, k := range themeTokens {
		v := l.Tokens[k.token]
		if v == "" && k.fallback != "" {
			l.Tokens[k.token] = k.fallback
		} else if !k.ok.MatchString(v) {
			return System{}, fmt.Errorf("%s is not a plain value: %q", k.token, v)
		}
	}
	if l.Dark != nil {
		for _, k := range darkTokens {
			if !colourRe.MatchString(l.Dark[k]) {
				return System{}, fmt.Errorf("dark %s is not a plain colour: %q", k, l.Dark[k])
			}
		}
	}
	if err := l.plain(); err != nil {
		return System{}, err
	}
	l.Name = LookPrefix + slug
	if err := os.MkdirAll(looksDir(project), 0o755); err != nil {
		return System{}, err
	}
	if _, err := datadir.Ensure(project); err != nil {
		return System{}, err
	}
	data, _ := json.MarshalIndent(l, "", " ")
	if err := os.WriteFile(filepath.Join(looksDir(project), slug+".json"), data, 0o644); err != nil {
		return System{}, err
	}
	return l.system(), nil
}

func (l Look) system() System {
	feel := l.Feel
	if feel == "" {
		feel = "made on this board"
	}
	return System{Name: l.Name, Feel: feel, Tokens: l.Tokens, Dark: l.Dark}
}

// Looks lists the project's saved looks. A file that no longer passes the checks is left out.
func Looks(project string) []Look {
	files, _ := filepath.Glob(filepath.Join(looksDir(project), "*.json"))
	sort.Strings(files)
	var out []Look
	for _, f := range files {
		var l Look
		data, err := os.ReadFile(f)
		if err != nil || json.Unmarshal(data, &l) != nil || l.Tokens == nil {
			continue
		}
		slug := strings.TrimSuffix(filepath.Base(f), ".json")
		if l.Name != LookPrefix+slug || !slugRe.MatchString(slug) {
			continue
		}
		ok := true
		for _, k := range themeTokens {
			ok = ok && k.ok.MatchString(l.Tokens[k.token])
		}
		for _, k := range darkTokens {
			ok = ok && (l.Dark == nil || colourRe.MatchString(l.Dark[k]))
		}
		if ok && l.plain() == nil {
			out = append(out, l)
		}
	}
	return out
}

// DeleteLook removes a saved look and its previews.
func DeleteLook(project, name string) error {
	slug := strings.TrimPrefix(name, LookPrefix)
	if !slugRe.MatchString(slug) {
		return errors.New("not a look name")
	}
	_ = os.RemoveAll(PreviewDir(project, LookPrefix+slug))
	return os.Remove(filepath.Join(looksDir(project), slug+".json"))
}
