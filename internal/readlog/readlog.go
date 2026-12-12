// Package readlog keeps a note per screen of what was read from it, with the screenshot's hash,
// so a later reading only looks at screens that are new or have changed.
package readlog

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/gnxos/fittingroom/internal/datadir"
)

// Entry is what was read from one screenshot.
type Entry struct {
	Screen string `json:"screen"` // screenshot file name
	Hash   string `json:"hash"`   // of that file when it was read
	Note   string `json:"note"`   // what was seen, in a line or two
	At     string `json:"at"`
}

func file(project string) string { return filepath.Join(datadir.Path(project), "readlog.json") }
func shot(project, name string) string {
	return filepath.Join(datadir.Path(project), "screens", filepath.Base(name))
}

func hash(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// List returns the entries, sorted by screen.
func List(project string) []Entry {
	out := []Entry{} // never nil: the board reads .length of the JSON
	if data, err := os.ReadFile(file(project)); err == nil {
		_ = json.Unmarshal(data, &out)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Screen < out[j].Screen })
	return out
}

// Add records a note for a screen, replacing an earlier one. The screen must exist.
func Add(project, screen, note string) error {
	h := hash(shot(project, screen))
	if h == "" {
		return fmt.Errorf("no screenshot named %q in the current capture", screen)
	}
	if _, err := datadir.Ensure(project); err != nil {
		return err
	}
	list := []Entry{}
	for _, e := range List(project) {
		if e.Screen != filepath.Base(screen) {
			list = append(list, e)
		}
	}
	list = append(list, Entry{Screen: filepath.Base(screen), Hash: h, Note: note, At: time.Now().Format("2006-01-02")})
	data, _ := json.MarshalIndent(list, "", " ")
	return os.WriteFile(file(project), data, 0o644)
}

// Pending lists the current screenshots that were never read, or changed since they were read.
func Pending(project string) []string {
	logged := map[string]string{}
	for _, e := range List(project) {
		logged[e.Screen] = e.Hash
	}
	out := []string{} // never nil: the board reads .length of the JSON
	files, _ := filepath.Glob(filepath.Join(datadir.Path(project), "screens", "*.png"))
	for _, f := range files {
		if h, ok := logged[filepath.Base(f)]; !ok || h != hash(f) {
			out = append(out, filepath.Base(f))
		}
	}
	sort.Strings(out)
	return out
}
