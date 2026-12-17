// Package apply keeps approved design changes on their own git branch, so the user can see the diff, merge it or undo it.
package apply

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gnxos/fittingroom/internal/datadir"
)

const prefix = "fitting-room/"

// Record says which branch the changes live on and where the user was before.
type Record struct {
	Branch string `json:"branch"`
	Base   string `json:"base"`
}

func file(project string) string { return filepath.Join(datadir.Path(project), "apply.json") }

func git(project string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", project}, args...)...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// Load returns the open branch record, or false when none is open.
func Load(project string) (Record, bool) {
	var r Record
	b, err := os.ReadFile(file(project))
	if err != nil || json.Unmarshal(b, &r) != nil || r.Branch == "" {
		return r, false
	}
	return r, true
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// Start creates fitting-room/<name> from the current branch and switches to it.
// It refuses when files have uncommitted changes, so the user's own work is never carried onto it.
func Start(project, name string) (Record, error) {
	if r, ok := Load(project); ok {
		return r, fmt.Errorf("changes are already on %s; merge or undo them first", r.Branch)
	}
	slug := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if slug == "" {
		return Record{}, fmt.Errorf("give the change a short name, such as warm-paper")
	}
	if out, err := git(project, "status", "--porcelain", "--untracked-files=no"); err != nil {
		return Record{}, fmt.Errorf("not a git project: %s", out)
	} else if out != "" {
		return Record{}, fmt.Errorf("you have uncommitted changes; commit or stash them first so they stay yours")
	}
	base, err := git(project, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || base == "HEAD" {
		return Record{}, fmt.Errorf("the project is not on a branch")
	}
	r := Record{Branch: prefix + slug, Base: base}
	if out, err := git(project, "switch", "-c", r.Branch); err != nil {
		return Record{}, fmt.Errorf("could not create %s: %s", r.Branch, out)
	}
	if _, err := datadir.Ensure(project); err != nil {
		return r, err
	}
	b, _ := json.Marshal(r)
	return r, os.WriteFile(file(project), b, 0o644)
}

// Diff is what the branch changed compared with where it started.
func Diff(project string) (string, error) {
	r, ok := Load(project)
	if !ok {
		return "", fmt.Errorf("no changes are open; run apply start first")
	}
	return git(project, "diff", "--stat", "-p", r.Base+"..."+r.Branch)
}

// Undo switches back to the starting branch and deletes the change branch.
func Undo(project string) (Record, error) {
	r, ok := Load(project)
	if !ok {
		return r, fmt.Errorf("no changes are open")
	}
	if !strings.HasPrefix(r.Branch, prefix) {
		return r, fmt.Errorf("refusing to delete %s: not a Fitting Room branch", r.Branch)
	}
	if out, err := git(project, "status", "--porcelain", "--untracked-files=no"); err == nil && out != "" {
		return r, fmt.Errorf("the branch has uncommitted edits; commit or discard them first")
	}
	if out, err := git(project, "switch", r.Base); err != nil {
		return r, fmt.Errorf("could not switch back to %s: %s", r.Base, out)
	}
	if out, err := git(project, "branch", "-D", r.Branch); err != nil {
		return r, fmt.Errorf("could not delete %s: %s", r.Branch, out)
	}
	return r, os.Remove(file(project))
}

// Close forgets the record after the user merged the branch themselves.
func Close(project string) error { return os.Remove(file(project)) }

// Continue returns the open change and switches to its branch, so a second screen is applied on the same branch.
func Continue(project string) (Record, error) {
	r, ok := Load(project)
	if !ok {
		return r, fmt.Errorf("no changes are open; run apply start first")
	}
	cur, _ := git(project, "rev-parse", "--abbrev-ref", "HEAD")
	if cur != r.Branch {
		if out, _ := git(project, "status", "--porcelain", "--untracked-files=no"); out != "" {
			return r, fmt.Errorf("you have uncommitted changes; commit or stash them first so they stay yours")
		}
		if out, err := git(project, "switch", r.Branch); err != nil {
			return r, fmt.Errorf("could not switch to %s: %s", r.Branch, out)
		}
	}
	return r, nil
}

// Merge brings the change branch into the branch it started from and closes the change.
// A conflict is undone and reported, and the change stays open on its own branch.
func Merge(project string) (Record, error) {
	r, ok := Load(project)
	if !ok {
		return r, fmt.Errorf("no changes are open")
	}
	if !strings.HasPrefix(r.Branch, prefix) {
		return r, fmt.Errorf("refusing to merge %s: not a Fitting Room branch", r.Branch)
	}
	if out, _ := git(project, "status", "--porcelain", "--untracked-files=no"); out != "" {
		return r, fmt.Errorf("the branch has uncommitted edits; commit or discard them first")
	}
	if out, err := git(project, "switch", r.Base); err != nil {
		return r, fmt.Errorf("could not switch to %s: %s", r.Base, out)
	}
	if out, err := git(project, "merge", "--no-ff", "-m", "Merge the Fitting Room design changes ("+r.Branch+")", r.Branch); err != nil {
		_, _ = git(project, "merge", "--abort")
		_, _ = git(project, "switch", r.Branch)
		return r, fmt.Errorf("merging into %s would conflict, so nothing was changed: %s", r.Base, out)
	}
	_, _ = git(project, "branch", "-d", r.Branch)
	if sha, err := git(project, "rev-parse", "HEAD"); err == nil {
		b, _ := json.Marshal(Merged{Commit: sha, Base: r.Base, Branch: r.Branch})
		_ = os.WriteFile(keptFile(project), b, 0o644) // lost only means no Revert button; git still has the merge
	}
	return r, Close(project)
}

// Merged is the last change that was kept, so it can still be taken back.
type Merged struct {
	Commit string `json:"commit"`
	Base   string `json:"base"`
	Branch string `json:"branch"`
}

func keptFile(project string) string { return filepath.Join(datadir.Path(project), "kept.json") }

// LastKept returns the last kept change, or false when there is none to take back.
func LastKept(project string) (Merged, bool) {
	var m Merged
	b, err := os.ReadFile(keptFile(project))
	if err != nil || json.Unmarshal(b, &m) != nil || !shaRe.MatchString(m.Commit) {
		return m, false
	}
	return m, true
}

var shaRe = regexp.MustCompile(`^[0-9a-f]{40,64}$`)

// Revert takes back the last kept change with a new commit, so history is not rewritten.
// A conflict is undone and reported, and nothing changes.
func Revert(project string) (Merged, error) {
	m, ok := LastKept(project)
	if !ok {
		return m, fmt.Errorf("there is no kept change to take back")
	}
	if _, open := Load(project); open {
		return m, fmt.Errorf("another change is open; keep or undo it first")
	}
	if out, _ := git(project, "status", "--porcelain", "--untracked-files=no"); out != "" {
		return m, fmt.Errorf("you have uncommitted changes; commit or stash them first so they stay yours")
	}
	if cur, _ := git(project, "rev-parse", "--abbrev-ref", "HEAD"); cur != m.Base {
		return m, fmt.Errorf("switch to %s first: that is where the change was kept", m.Base)
	}
	if out, err := git(project, "revert", "-m", "1", "--no-edit", m.Commit); err != nil {
		_, _ = git(project, "revert", "--abort")
		return m, fmt.Errorf("reverting would conflict with later changes, so nothing was changed: %s", out)
	}
	return m, os.Remove(keptFile(project))
}
