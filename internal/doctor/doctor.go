// Package doctor reports whether the tools Fitting Room relies on are installed.
package doctor

import (
	"os"
	"os/exec"
)

// Check is the result for one tool.
type Check struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Path string `json:"path,omitempty"`
	Fix  string `json:"fix,omitempty"`
}

// Chrome returns the path of an installed Chrome or Chromium, which capture drives.
func Chrome() (string, bool) {
	for _, p := range []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Chromium.app/Contents/MacOS/Chromium"} {
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
	}
	for _, b := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(b); err == nil {
			return p, true
		}
	}
	return "", false
}

// Run looks for each required tool.
func Run() []Check {
	tools := []struct{ name, bin, fix string }{
		{"git", "git", "install git"},
		{"Claude Code CLI", "claude", "install Claude Code and sign in"},
	}
	out := make([]Check, 0, len(tools)+1)
	for _, t := range tools {
		p, err := exec.LookPath(t.bin)
		c := Check{Name: t.name, OK: err == nil, Path: p}
		if err != nil {
			c.Fix = t.fix
		}
		out = append(out, c)
	}
	p, ok := Chrome()
	c := Check{Name: "Google Chrome", OK: ok, Path: p}
	if !ok {
		c.Fix = "install Google Chrome; capture drives it"
	}
	return append(out, c)
}
