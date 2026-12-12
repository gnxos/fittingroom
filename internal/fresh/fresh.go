// Package fresh tells whether the app's files changed after the last capture, so the board can say that its
// screenshots, readings and overview may be out of date. It compares file times with the capture, so it sees
// uncommitted edits too, in a project with or without git.
package fresh

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/gnxos/fittingroom/internal/datadir"
)

// Report says what changed since the capture.
type Report struct {
	CapturedAt int64    `json:"capturedAt"` // when the last capture finished; 0 when there is none
	Changed    bool     `json:"changed"`
	Total      int      `json:"total"` // how many files changed
	Files      []string `json:"files"` // the most recently changed, newest first
}

// skip are folders that hold generated or other people's files, not the app's own.
var skip = map[string]bool{".git": true, "node_modules": true, ".fitting-room": true, "vendor": true, "dist": true, "build": true, "out": true, "target": true, ".next": true, ".nuxt": true, ".cache": true, "__pycache__": true, ".venv": true, "venv": true, "coverage": true, ".idea": true, ".vscode": true}

// maxFiles stops a very large folder from making the board slow.
const maxFiles = 40000

// grace ignores changes in the instant after a capture, such as the files the capture itself wrote.
const grace = 3 * time.Second

// Check lists the files modified after the last capture.
func Check(project string) Report {
	st, err := os.Stat(filepath.Join(datadir.Path(project), "audit.json"))
	if err != nil {
		return Report{Files: []string{}}
	}
	since := st.ModTime().Add(grace)
	type hit struct {
		name string
		at   time.Time
	}
	var hits []hit
	seen := 0
	_ = filepath.WalkDir(project, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != project && (skip[d.Name()]) {
				return filepath.SkipDir
			}
			return nil
		}
		if seen++; seen > maxFiles {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(since) {
			rel, _ := filepath.Rel(project, p)
			hits = append(hits, hit{rel, info.ModTime()})
		}
		return nil
	})
	sort.Slice(hits, func(i, j int) bool { return hits[i].at.After(hits[j].at) })
	r := Report{CapturedAt: st.ModTime().Unix(), Changed: len(hits) > 0, Total: len(hits), Files: []string{}}
	for i, h := range hits {
		if i == 8 {
			break
		}
		r.Files = append(r.Files, h.name)
	}
	return r
}
