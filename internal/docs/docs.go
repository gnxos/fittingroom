// Package docs exports what was decided about an app as one readable Markdown file.
package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
	"github.com/gnxos/fittingroom/internal/design"
	"github.com/gnxos/fittingroom/internal/overview"
	"github.com/gnxos/fittingroom/internal/snapshot"
)

func stamp(c claims.Claim) string {
	s := time.Unix(c.At, 0).Format("2006-01-02")
	if c.Commit != "" {
		s += ", commit " + c.Commit
	}
	return s
}

func section(b *strings.Builder, title string, list []claims.Claim, none string) {
	fmt.Fprintf(b, "\n## %s\n\n", title)
	if len(list) == 0 {
		fmt.Fprintf(b, "_%s_\n", none)
		return
	}
	for _, c := range list {
		fmt.Fprintf(b, "- %s _(%s)_\n", c.Text, stamp(c))
	}
}

// Build writes the document from the project's points. Only confirmed points are stated as fact.
func Build(project string) string {
	var users, feel, fixed, open, marks, struck []claims.Claim
	if cs, err := claims.Open(project); err == nil {
		for _, c := range cs.List() {
			switch {
			case c.Status == "struck":
				struck = append(struck, c)
			case c.Kind == "users" && c.Confirmed():
				users = append(users, c)
			case c.Kind == "design" && c.Confirmed():
				feel = append(feel, c)
			case c.Kind == "fix" && c.Status == "fixed":
				fixed = append(fixed, c)
			case c.Kind == "fix" && (c.Status == "open" || c.Status == "queued"):
				open = append(open, c)
			case c.Kind == "redesign":
				marks = append(marks, c)
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Design record\n\nExported %s with Fitting Room. Dates and commits say when each point was confirmed or last changed; a point that is older than the code may no longer hold.\n", time.Now().Format("2006-01-02"))
	section(&b, "Who uses the app", users, "No confirmed points yet.")
	section(&b, "How the design feels and what works", feel, "No confirmed points yet.")
	if o, err := overview.Load(project); err == nil && o != nil {
		b.WriteString("\n" + o.Markdown())
	}
	b.WriteString("\n## Design system\n\n")
	if c, ok := design.Chosen(project); ok {
		fmt.Fprintf(&b, "Chosen: **%s** (%s).\n", c.System, c.At)
	} else {
		b.WriteString("_None chosen._\n")
	}
	section(&b, "Faults found and fixed", fixed, "None yet.")
	section(&b, "Faults still open", open, "None.")
	section(&b, "Marked for redesign", marks, "None.")
	section(&b, "Struck off (no longer true)", struck, "None.")
	b.WriteString("\n## Captures kept\n\n")
	if names := snapshot.List(project); len(names) > 0 {
		for i := len(names) - 1; i >= 0; i-- {
			fmt.Fprintf(&b, "- %s\n", snapshot.Label(names[i]))
		}
	} else {
		b.WriteString("_No earlier captures._\n")
	}
	return b.String()
}

// Write saves the document. out is relative to the project. A file outside .fitting-room that
// already exists is not replaced unless force is set, because it belongs to the user.
func Write(project, out string, force bool) (string, error) {
	if out == "" {
		out = filepath.Join(".fitting-room", "DESIGN.md")
	}
	path := out
	if !filepath.IsAbs(path) {
		path = filepath.Join(project, out)
	}
	if rel, err := filepath.Rel(project, path); err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("%s is outside the project; pick a path inside it", out)
	}
	inside := strings.HasPrefix(path, datadir.Path(project)+string(filepath.Separator))
	if _, err := os.Stat(path); err == nil && !inside && !force {
		return "", fmt.Errorf("%s already exists; pass --force to replace it", out)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(Build(project)), 0o644)
}
