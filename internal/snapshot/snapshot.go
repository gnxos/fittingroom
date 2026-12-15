// Package snapshot keeps dated copies of earlier captures, so the board can show what changed.
package snapshot

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

// Keep is how many snapshots are kept; older ones are deleted. Each holds the screens as they were, so the
// board can show how a screen changed over time (a var so a test can lower it).
var Keep = 50

func root(project string) string { return filepath.Join(datadir.Path(project), "snapshots") }

// Dir is the folder of one snapshot.
func Dir(project, name string) string { return filepath.Join(root(project), name) }

func hash(file string) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	_, _ = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func pngs(dir string) map[string]string {
	out := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(dir, "*.png"))
	for _, f := range files {
		out[filepath.Base(f)] = hash(f)
	}
	return out
}

// List returns snapshot names, oldest first. Names start with the date and time, so they sort.
func List(project string) []string {
	entries, _ := os.ReadDir(root(project))
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// Diff says how the current screens differ from the latest snapshot.
type Diff struct {
	Snapshot string   `json:"snapshot"` // empty when there is no snapshot yet
	Changed  []string `json:"changed"`
	New      []string `json:"new"`
	Removed  []string `json:"removed"`
}

// Same reports whether nothing differs.
func (d Diff) Same() bool { return len(d.Changed)+len(d.New)+len(d.Removed) == 0 }

// Changed compares the current screens with the latest snapshot, screen by screen.
func Changed(project string) Diff {
	names := List(project)
	if len(names) == 0 {
		return Diff{Changed: []string{}, New: []string{}, Removed: []string{}}
	}
	d := Diff{Snapshot: names[len(names)-1], Changed: []string{}, New: []string{}, Removed: []string{}}
	then := pngs(Dir(project, d.Snapshot))
	now := pngs(filepath.Join(datadir.Path(project), "screens"))
	for f, h := range now {
		old, had := then[f]
		switch {
		case !had:
			d.New = append(d.New, f)
		case old != h:
			d.Changed = append(d.Changed, f)
		}
	}
	for f := range then {
		if _, ok := now[f]; !ok {
			d.Removed = append(d.Removed, f)
		}
	}
	sort.Strings(d.Changed)
	sort.Strings(d.New)
	sort.Strings(d.Removed)
	return d
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}

// Take copies the current screens, audit and flow results into a new dated snapshot and prunes
// old ones. It does nothing (and returns "") when there are no screens yet or nothing differs from
// the latest snapshot. The name is the date, time and git commit.
func Take(project string) (string, error) {
	dir := filepath.Join(datadir.Path(project), "screens")
	shots, _ := filepath.Glob(filepath.Join(dir, "*.png"))
	if len(shots) == 0 {
		return "", nil
	}
	if len(List(project)) > 0 && Changed(project).Same() {
		return "", nil
	}
	name := time.Now().Format("20060102-150405")
	if c := claims.Head(project); c != "" {
		name += "-" + c
	}
	dest := Dir(project, name)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	for _, f := range shots {
		if err := copyFile(f, filepath.Join(dest, filepath.Base(f))); err != nil {
			return "", err
		}
	}
	for _, f := range []string{"audit.json", "flows.json"} {
		_ = copyFile(filepath.Join(datadir.Path(project), f), filepath.Join(dest, f)) // may not exist
	}
	all := List(project)
	for len(all) > Keep {
		if err := os.RemoveAll(Dir(project, all[0])); err != nil {
			return name, err
		}
		all = all[1:]
	}
	return name, nil
}

// Version is one look of a screen: a kept snapshot (Snapshot empty for a screen not captured into one yet).
// Now marks the look the screen has today, which is always the last.
type Version struct {
	Snapshot string `json:"snapshot"`
	Label    string `json:"label"`
	Now      bool   `json:"now"`
}

// History lists how one screenshot looked over time, oldest first, ending with now. A capture that left this
// screen as it was adds nothing, so every entry is a real change.
func History(project, file string) []Version {
	var out []Version
	last := ""
	for _, n := range List(project) {
		h := hash(filepath.Join(Dir(project, n), file))
		if h != "" && h != last {
			out = append(out, Version{Snapshot: n, Label: Label(n)})
			last = h
		}
	}
	if h := hash(filepath.Join(datadir.Path(project), "screens", file)); h != "" {
		if h == last && len(out) > 0 {
			out[len(out)-1].Now = true
		} else {
			out = append(out, Version{Label: "now", Now: true})
		}
	}
	return out
}

// Label turns a snapshot name into words for the board: "2026-12-12 14:03, commit abc123".
func Label(name string) string {
	t, rest, _ := strings.Cut(name, "-")
	clock, commit, _ := strings.Cut(rest, "-")
	if len(t) == 8 && len(clock) == 6 {
		out := fmt.Sprintf("%s-%s-%s %s:%s", t[:4], t[4:6], t[6:], clock[:2], clock[2:4])
		if commit != "" {
			out += ", commit " + commit
		}
		return out
	}
	return name
}
