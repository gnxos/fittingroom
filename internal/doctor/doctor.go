// Package doctor reports whether the tools Fitting Room relies on are installed.
package doctor

import "os/exec"

// Check is the result for one tool.
type Check struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Path string `json:"path,omitempty"`
	Fix  string `json:"fix,omitempty"`
}

// Run looks for each required tool on PATH.
func Run() []Check {
	tools := []struct{ name, bin, fix string }{
		{"git", "git", "install git"},
		{"Claude Code CLI", "claude", "install Claude Code and sign in"},
	}
	out := make([]Check, 0, len(tools))
	for _, t := range tools {
		p, err := exec.LookPath(t.bin)
		c := Check{Name: t.name, OK: err == nil, Path: p}
		if err != nil {
			c.Fix = t.fix
		}
		out = append(out, c)
	}
	return out
}
