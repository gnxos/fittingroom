// Package brief writes the design brief: who the app is for, the feel, what the user marked to
// change and what is broken, from the points the user confirmed. Nothing in it is made up.
package brief

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

// Path is where the brief is kept. Claude may edit it in chat; Write never overwrites it unless asked.
func Path(project string) string { return filepath.Join(datadir.Path(project), "brief.md") }

func list(b *strings.Builder, items []string, none string) {
	if len(items) == 0 {
		fmt.Fprintf(b, "_%s_\n", none)
		return
	}
	for _, i := range items {
		fmt.Fprintf(b, "- %s\n", i)
	}
}

// Build drafts the brief from the project's points.
func Build(project string) string {
	var users, feel, assumed, marks, fixes, struck []string
	if cs, err := claims.Open(project); err == nil {
		for _, c := range cs.List() {
			switch {
			case c.Kind == "redesign" && c.Status == "open":
				m := c.Text
				if c.Evidence != "" {
					m += " (" + c.Evidence + ")"
				}
				marks = append(marks, m)
			case c.Kind == "fix" && (c.Status == "open" || c.Status == "queued"):
				fixes = append(fixes, c.Text)
			case c.Status == "struck":
				struck = append(struck, c.Text)
			case c.Kind == "users" && c.Confirmed():
				users = append(users, c.Text)
			case c.Kind == "design" && c.Confirmed():
				feel = append(feel, c.Text)
			case (c.Kind == "users" || c.Kind == "design") && c.Text != "" && c.Status == "unreviewed":
				assumed = append(assumed, c.Text)
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Design brief\n\nDrafted %s from the points you confirmed. Edit it freely; it is yours.\n\n", time.Now().Format("2006-01-02"))
	b.WriteString("## Who it is for\n")
	list(&b, users, "Nothing confirmed yet. Check the points on the Understand step.")
	b.WriteString("\n## How it should feel, and what already works\n")
	list(&b, feel, "Nothing confirmed yet.")
	b.WriteString("\n## What to change\n")
	list(&b, marks, "Nothing marked for redesign yet. Use Suggest a change on a design point.")
	b.WriteString("\n## Faults to fix first\n")
	list(&b, fixes, "No open fixes.")
	b.WriteString("\n## Still assumptions (not yet confirmed)\n")
	list(&b, assumed, "None.")
	b.WriteString("\n## Struck off, for the record\n")
	list(&b, struck, "Nothing struck off.")
	return b.String()
}

// Read returns the saved brief, or a fresh draft (not saved) when there is none.
func Read(project string) string {
	if data, err := os.ReadFile(Path(project)); err == nil {
		return string(data)
	}
	return Build(project)
}

// Write saves a fresh draft. A saved brief is kept until the points change; the old one is then
// moved to brief.old.md, so edited lines are not lost.
func Write(project string, force bool) (string, error) {
	p := Path(project)
	if saved, err := os.Stat(p); err == nil && !force {
		points, perr := os.Stat(filepath.Join(datadir.Path(project), "claims.json"))
		if perr != nil || !points.ModTime().After(saved.ModTime()) {
			return p, nil
		}
		if err := os.Rename(p, filepath.Join(datadir.Path(project), "brief.old.md")); err != nil {
			return "", err
		}
	}
	if _, err := datadir.Ensure(project); err != nil {
		return "", err
	}
	return p, os.WriteFile(p, []byte(Build(project)), 0o644)
}
