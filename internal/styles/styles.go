// Package styles keeps a small shelf of third-party design skills ("styles") the user can switch between
// when redesigning a screen. A style is installed only when asked for, pinned to one exact commit, and copied
// into the project's .fitting-room folder, so nothing is added to the user's own project or user settings.
package styles

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/gnxos/fittingroom/internal/datadir"
)

//go:embed styles.json
var registryJSON []byte

// Style is one entry on the shelf.
type Style struct {
	Name      string `json:"name"`
	Feel      string `json:"feel"`
	Repo      string `json:"repo"`
	SHA       string `json:"sha"`
	Subpath   string `json:"subpath"`
	License   string `json:"license"`
	Starter   bool   `json:"starter,omitempty"`
	Installed bool   `json:"installed"`
}

var nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,40}$`)
var shaRe = regexp.MustCompile(`^[0-9a-f]{40}$`)

// maxBytes stops a style that is far larger than a set of instructions from filling the disk.
const maxBytes = 64 << 20

// Dir is where one style lives inside the project's data folder.
func Dir(project, name string) string { return filepath.Join(datadir.Path(project), "styles", name) }

// Registry returns the pinned shelf.
func Registry() ([]Style, error) {
	var out []Style
	if err := json.Unmarshal(registryJSON, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// List is the shelf with what is already installed in this project marked.
func List(project string) ([]Style, error) {
	all, err := Registry()
	if err != nil {
		return nil, err
	}
	for i := range all {
		_, err := os.Stat(filepath.Join(Dir(project, all[i].Name), "SKILL.md"))
		all[i].Installed = err == nil
	}
	return all, nil
}

// Add installs a style from the shelf by name.
func Add(project, name string) error {
	all, err := Registry()
	if err != nil {
		return err
	}
	for _, s := range all {
		if s.Name == name {
			return AddFrom(project, s)
		}
	}
	return fmt.Errorf("no style named %q on the shelf (see: fitting-room styles list)", name)
}

// AddFrom fetches exactly s.SHA from s.Repo and copies s.Subpath into the project's style folder.
func AddFrom(project string, s Style) error {
	if !nameRe.MatchString(s.Name) || !shaRe.MatchString(s.SHA) || filepath.IsAbs(s.Subpath) || filepath.Clean(s.Subpath) != s.Subpath || s.Subpath == ".." || len(s.Subpath) > 1 && s.Subpath[:2] == ".." {
		return fmt.Errorf("style %q has an unsafe name, commit or path", s.Name)
	}
	if _, err := datadir.Ensure(project); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "fitting-room-style-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", s.Repo}, {"fetch", "-q", "--depth", "1", "origin", s.SHA}, {"checkout", "-q", "FETCH_HEAD"}} {
		if out, err := exec.Command("git", append([]string{"-C", tmp}, args...)...).CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %s", args[0], string(out))
		}
	}
	src := filepath.Join(tmp, s.Subpath)
	if _, err := os.Stat(filepath.Join(src, "SKILL.md")); err != nil {
		return fmt.Errorf("%s has no SKILL.md at %s in that commit", s.Name, s.Subpath)
	}
	dst := Dir(project, s.Name)
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return copyTree(src, dst)
}

// copyTree copies files only: symbolic links are skipped, so a style cannot point outside its own folder.
func copyTree(src, dst string) error {
	var total int64
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case d.Type()&fs.ModeSymlink != 0 || !d.Type().IsRegular():
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if total += int64(len(b)); total > maxBytes {
			return fmt.Errorf("style is larger than %d MB; not installed", maxBytes>>20)
		}
		return os.WriteFile(target, b, 0o644)
	})
}

// Remove deletes an installed style.
func Remove(project, name string) error {
	if !nameRe.MatchString(name) {
		return fmt.Errorf("not a style name: %q", name)
	}
	return os.RemoveAll(Dir(project, name))
}
