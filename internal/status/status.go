// Package status works out where a project is in the Fitting Room steps and what comes next,
// from the files in .fitting-room. It is plain code so the next step is never a guess.
package status

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gnxos/fittingroom/internal/apply"
	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

// Stages, in the order a project moves through them.
const (
	Capture   = "capture"   // no screenshots yet
	Read      = "read"      // screenshots, but no reading
	Fix       = "fix"       // the user queued fixes for Claude to repair
	Rework    = "rework"    // the user marked points wrong or not sure
	Review    = "review"    // points are waiting for the user on the board
	Confirmed = "confirmed" // every point is confirmed
	Applied   = "applied"   // design changes sit on their own branch, waiting for the user to merge or undo them
)

// Report is the state of one project.
type Report struct {
	Stage         string `json:"stage"`
	Next          string `json:"next"`
	ClaudeNext    bool   `json:"claudeNext"` // true when the next step is Claude's, false when it is the user's
	Screens       int    `json:"screens"`
	Skipped       int    `json:"skipped"`
	Claims        int    `json:"claims"`
	Confirmed     int    `json:"confirmed"`
	Unreviewed    int    `json:"unreviewed"`
	Wrong         int    `json:"wrong"`
	Unsure        int    `json:"unsure"`
	OpenQuestions int    `json:"openQuestions"`
	Fixes         int    `json:"fixes"`
	OpenFixes     int    `json:"openFixes"`
	QueuedFixes   int    `json:"queuedFixes"`
	ToRedesign    int    `json:"toRedesign"`
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Compute reads the project's data folder. A project with no data is simply at the start.
func Compute(project string) Report {
	var r Report
	dir := datadir.Path(project)
	if shots, err := filepath.Glob(filepath.Join(dir, "screens", "*.png")); err == nil {
		r.Screens = len(shots)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "flows.json")); err == nil {
		var f struct {
			Screens []struct {
				OK bool `json:"ok"`
			} `json:"screens"`
		}
		if json.Unmarshal(data, &f) == nil {
			for _, s := range f.Screens {
				if !s.OK {
					r.Skipped++
				}
			}
		}
	}
	if cs, err := claims.Open(project); err == nil {
		for _, c := range cs.List() {
			if c.Kind == "fix" {
				r.Fixes++
				if c.Status == "open" {
					r.OpenFixes++
				}
				if c.Status == "queued" {
					r.QueuedFixes++
				}
				continue
			}
			if c.Kind == "redesign" {
				if c.Status == "open" {
					r.ToRedesign++
				}
				continue
			}
			if c.Status == "struck" {
				continue // struck off by the user: on record, not waiting for anything
			}
			r.Claims++
			switch {
			case c.Confirmed():
				r.Confirmed++
			case c.Status == "wrong":
				r.Wrong++
			case c.Status == "unsure":
				r.Unsure++
			default:
				r.Unreviewed++
			}
			if c.Text == "" && c.Question != "" && c.Answer == "" {
				r.OpenQuestions++
			}
		}
	}

	rec, applyOpen := apply.Load(project)
	branch := rec.Branch
	switch {
	case applyOpen:
		r.Stage = Applied
		r.Next = fmt.Sprintf("Review the changes on branch %s (the board shows the diff): merge it yourself, or undo it with `fitting-room apply undo`.", branch)
	case r.Screens == 0:
		r.Stage, r.ClaudeNext = Capture, true
		r.Next = "Capture your running app."
	case r.Claims == 0:
		r.Stage, r.ClaudeNext = Read, true
		r.Next = "Write the reading: who uses the app and what its design is."
	case r.QueuedFixes > 0:
		r.Stage, r.ClaudeNext = Fix, true
		r.Next = fmt.Sprintf("Repair %s you asked Claude to fix.", plural(r.QueuedFixes, "fix", "fixes"))
	case r.Wrong+r.Unsure > 0:
		r.Stage, r.ClaudeNext = Rework, true
		r.Next = fmt.Sprintf("Rework %s you marked wrong or not sure.", plural(r.Wrong+r.Unsure, "point", "points"))
	case r.Unreviewed > 0:
		r.Stage = Review
		r.Next = fmt.Sprintf("Check %s in the Reading panel on the right of the board: keep, edit, mark wrong, or answer the questions.", plural(r.Unreviewed, "point", "points"))
	default:
		r.Stage = Confirmed
		r.Next = fmt.Sprintf("Your reading is confirmed (%s). Next: mark what to redesign, pick a look with /fitting-room:design, then put it in your project with /fitting-room:apply.", plural(r.Confirmed, "point", "points"))
	}
	return r
}
