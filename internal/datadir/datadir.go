// Package datadir owns the .fitting-room folder inside a project.
package datadir

import (
	"errors"
	"os"
	"path/filepath"
)

// Name is the folder Fitting Room keeps its data in.
const Name = ".fitting-room"

// Path returns the data folder of a project.
func Path(project string) string { return filepath.Join(project, Name) }

// Ensure creates the data folder and makes it ignore itself in git, so captures and
// state never end up in the user's commits. It returns the folder path.
func Ensure(project string) (string, error) {
	dir := Path(project)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	gi := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(gi); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(gi, []byte("*\n"), 0o644); err != nil {
			return "", err
		}
	}
	return dir, nil
}
