package design

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

// CustomName is the look Claude wrote for this app, when no theme fits.
const CustomName = "made-for-this-app"

// Suggestions is Claude's polite opinion of the current look for the app's users, and what else could
// serve them: up to three themes, or why none fits, with an optional look of its own.
type Suggestions struct {
	View   string  `json:"view"` // how the current look serves the users: what works, what may not
	Picks  []Pick  `json:"picks"`
	None   string  `json:"none"`
	Custom *Custom `json:"custom,omitempty"`
	Points string  `json:"points"` // stamp of the confirmed points these were chosen from
}

// Pick is one suggested theme and the reason.
type Pick struct {
	Theme string `json:"theme"`
	Why   string `json:"why"`
}

// Custom is a look made for this app.
type Custom struct {
	Why    string            `json:"why"`
	Tokens map[string]string `json:"tokens"`
}

func suggestionsFile(project string) string {
	return filepath.Join(datadir.Path(project), "suggestions.json")
}

// PointsStamp changes when the confirmed points about users and design do.
func PointsStamp(project string) string {
	var texts []string
	if store, err := claims.Open(project); err == nil {
		for _, c := range store.List() {
			if c.Confirmed() && (c.Kind == "users" || c.Kind == "design") {
				texts = append(texts, c.Kind+": "+c.Text)
			}
		}
	}
	sort.Strings(texts)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(texts, "\n"))))[:12]
}

func reason(s string) bool { s = strings.TrimSpace(s); return s != "" && len([]rune(s)) <= 200 }

// SaveSuggestions checks what Claude wrote and keeps it, stamped with the current points.
func SaveSuggestions(project string, data []byte) error {
	var s Suggestions
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("not valid JSON: %w", err)
	}
	if v := strings.TrimSpace(s.View); v == "" || len([]rune(v)) > 500 {
		return errors.New(`say in "view" how the current look serves the users: what works and what may not (under 500 characters)`)
	}
	if len(s.Picks) > 3 {
		return errors.New("give at most three picks")
	}
	if len(s.Picks) == 0 && !reason(s.None) {
		return errors.New(`with no picks, say in "none" why no theme fits (under 200 characters)`)
	}
	for _, p := range s.Picks {
		if !strings.HasPrefix(p.Theme, themePrefix) || !reason(p.Why) {
			return fmt.Errorf("pick %q: name a hallmark- theme and give a reason under 200 characters", p.Theme)
		}
		if _, err := Find(project, p.Theme); err != nil {
			return err
		}
	}
	if c := s.Custom; c != nil {
		if !reason(c.Why) {
			return errors.New("the custom look needs a reason under 200 characters")
		}
		for _, k := range themeTokens {
			if !k.ok.MatchString(c.Tokens[k.token]) {
				return fmt.Errorf("custom token %q must be a plain colour, font list or length", k.token)
			}
		}
		if len(c.Tokens) != len(themeTokens) {
			return errors.New("the custom look has tokens that are not used")
		}
	}
	s.Points = PointsStamp(project)
	if _, err := datadir.Ensure(project); err != nil {
		return err
	}
	out, _ := json.MarshalIndent(s, "", " ")
	return os.WriteFile(suggestionsFile(project), out, 0o644)
}

// LoadSuggestions returns the saved suggestions, or false when there are none.
func LoadSuggestions(project string) (Suggestions, bool) {
	var s Suggestions
	data, err := os.ReadFile(suggestionsFile(project))
	if err != nil || json.Unmarshal(data, &s) != nil {
		return s, false
	}
	return s, true
}

// CustomSystem is the look made for this app, if there is one and its values are still plain.
func CustomSystem(project string) (System, bool) {
	s, ok := LoadSuggestions(project)
	if !ok || s.Custom == nil {
		return System{}, false
	}
	for _, k := range themeTokens {
		if !k.ok.MatchString(s.Custom.Tokens[k.token]) {
			return System{}, false
		}
	}
	return System{Name: CustomName, Feel: "made for this app", Tokens: s.Custom.Tokens}, true
}
