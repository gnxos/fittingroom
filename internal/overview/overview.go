// Package overview holds Claude's written understanding of what an app does: its purpose, features, flows and
// screens. Claude writes .fitting-room/overview.json after reading the app's code (read only) and its screens;
// the board shows it, and the report includes it.
package overview

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gnxos/fittingroom/internal/datadir"
)

// Overview is the whole understanding.
type Overview struct {
	Purpose  string       `json:"purpose"`
	Users    []string     `json:"users"`
	Features []Feature    `json:"features"`
	Flows    []Flow       `json:"flows"`
	Screens  []ScreenNote `json:"screens"`
	Unknown  []string     `json:"unknown"` // what Claude could not tell from the code and the screens
}

// Feature is one thing the app lets a person do.
type Feature struct {
	Name    string   `json:"name"`
	What    string   `json:"what"`
	Screens []string `json:"screens"`
}

// Flow is a journey through the screens, at design level (no typing or error states).
type Flow struct {
	Name  string `json:"name"`
	Goal  string `json:"goal"`
	Steps []Step `json:"steps"`
}

// Step is one screen in a flow and what the person does there.
type Step struct {
	Screen string `json:"screen"`
	Action string `json:"action"`
}

// ScreenNote says what one screen is for.
type ScreenNote struct {
	Name    string   `json:"name"`
	Purpose string   `json:"purpose"`
	Actions []string `json:"actions"`
}

// Path is where Claude writes the overview.
func Path(project string) string { return filepath.Join(datadir.Path(project), "overview.json") }

// Load returns the overview, nil when none has been written, or an error when the file cannot be understood.
func Load(project string) (*Overview, error) {
	b, err := os.ReadFile(Path(project))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var o Overview
	if err := json.Unmarshal(b, &o); err != nil {
		return nil, fmt.Errorf("overview.json is not valid JSON: %w", err)
	}
	if strings.TrimSpace(o.Purpose) == "" && len(o.Features) == 0 && len(o.Screens) == 0 {
		return nil, fmt.Errorf("overview.json has no purpose, features or screens")
	}
	return &o, nil
}

// Screen finds the note for one screen by name, ignoring case.
func (o *Overview) Screen(name string) *ScreenNote {
	for i := range o.Screens {
		if strings.EqualFold(o.Screens[i].Name, name) {
			return &o.Screens[i]
		}
	}
	return nil
}

// Markdown renders the overview for the report.
func (o *Overview) Markdown() string {
	var b strings.Builder
	b.WriteString("## What this app does\n\n")
	if o.Purpose != "" {
		fmt.Fprintf(&b, "%s\n\n", o.Purpose)
	}
	if len(o.Users) > 0 {
		b.WriteString("**Who uses it:** " + strings.Join(o.Users, "; ") + "\n\n")
	}
	if len(o.Features) > 0 {
		fmt.Fprintf(&b, "### Features (%d)\n\n", len(o.Features))
		for _, f := range o.Features {
			fmt.Fprintf(&b, "- **%s**: %s", f.Name, f.What)
			if len(f.Screens) > 0 {
				fmt.Fprintf(&b, " (screens: %s)", strings.Join(f.Screens, ", "))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(o.Flows) > 0 {
		fmt.Fprintf(&b, "### Flows (%d)\n\n", len(o.Flows))
		for _, f := range o.Flows {
			fmt.Fprintf(&b, "**%s**", f.Name)
			if f.Goal != "" {
				fmt.Fprintf(&b, ": %s", f.Goal)
			}
			b.WriteString("\n\n")
			for i, st := range f.Steps {
				fmt.Fprintf(&b, "%d. %s: %s\n", i+1, st.Screen, st.Action)
			}
			b.WriteString("\n")
		}
	}
	if len(o.Screens) > 0 {
		fmt.Fprintf(&b, "### Screens (%d)\n\n", len(o.Screens))
		for _, s := range o.Screens {
			fmt.Fprintf(&b, "- **%s**: %s\n", s.Name, s.Purpose)
		}
		b.WriteString("\n")
	}
	if len(o.Unknown) > 0 {
		fmt.Fprintf(&b, "### What Claude could not tell (%d)\n\n", len(o.Unknown))
		for _, u := range o.Unknown {
			fmt.Fprintf(&b, "- %s\n", u)
		}
	}
	return b.String()
}
