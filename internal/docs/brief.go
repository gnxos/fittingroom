package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

// BriefPath is where the brief is kept. Claude may edit it in chat; WriteBrief never overwrites it unless asked.
func BriefPath(project string) string { return filepath.Join(datadir.Path(project), "brief.md") }

func bullets(b *strings.Builder, items []string, none string) {
	if len(items) == 0 {
		fmt.Fprintf(b, "_%s_\n", none)
		return
	}
	for _, i := range items {
		fmt.Fprintf(b, "- %s\n", i)
	}
}

// Brief drafts the short version Claude reads before designing.
func Brief(project string) string {
	p := gather(project)
	texts := func(list []claims.Claim) (out []string) {
		for _, c := range list {
			out = append(out, c.Text)
		}
		return out
	}
	var marks []string
	for _, c := range p.marks {
		m := c.Text
		if c.Evidence != "" {
			m += " (" + c.Evidence + ")"
		}
		marks = append(marks, m)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Design brief\n\nDrafted %s from the points you confirmed. Edit it freely; it is yours.\n\n", time.Now().Format("2006-01-02"))
	b.WriteString("## Who it is for\n")
	bullets(&b, texts(p.users), "Nothing confirmed yet. Check the points on the Understand step.")
	b.WriteString("\n## How it should feel, and what already works\n")
	bullets(&b, texts(p.feel), "Nothing confirmed yet.")
	b.WriteString("\n## What to change\n")
	bullets(&b, marks, "Nothing marked for redesign yet. Use Suggest a change on a design point.")
	b.WriteString("\n## Faults to fix first\n")
	bullets(&b, texts(p.open), "No open fixes.")
	b.WriteString("\n## Still assumptions (not yet confirmed)\n")
	bullets(&b, texts(p.assumed), "None.")
	b.WriteString("\n## Struck off, for the record\n")
	bullets(&b, texts(p.struck), "Nothing struck off.")
	return b.String()
}

// ReadBrief returns the saved brief, or a fresh draft (not saved) when there is none.
func ReadBrief(project string) string {
	if data, err := os.ReadFile(BriefPath(project)); err == nil {
		return string(data)
	}
	return Brief(project)
}

// WriteBrief saves a fresh draft. A saved brief is kept until the points change; the old one is then
// moved to brief.old.md, so edited lines are not lost.
func WriteBrief(project string, force bool) (string, error) {
	p := BriefPath(project)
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
	return p, os.WriteFile(p, []byte(Brief(project)), 0o644)
}
