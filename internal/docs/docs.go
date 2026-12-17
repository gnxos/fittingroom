// Package docs exports what was decided about an app as one readable Markdown file.
package docs

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/design"
	"github.com/gnxos/fittingroom/internal/overview"
	"github.com/gnxos/fittingroom/internal/snapshot"
)

func stamp(c claims.Claim) string {
	s := time.Unix(c.At, 0).Format("2006-01-02")
	if c.Commit != "" {
		s += ", commit " + c.Commit[strings.LastIndex(c.Commit, "-")+1:] // a capture code ends in the commit
	}
	return s
}

func section(b *strings.Builder, title string, list []claims.Claim, none string) {
	if len(list) > 0 {
		fmt.Fprintf(b, "\n## %s (%d)\n\n", title, len(list))
	} else {
		fmt.Fprintf(b, "\n## %s\n\n", title)
	}
	if len(list) == 0 {
		fmt.Fprintf(b, "_%s_\n", none)
		return
	}
	for _, c := range list {
		fmt.Fprintf(b, "- %s _(%s)_\n", c.Text, stamp(c))
	}
}

var rePart = regexp.MustCompile(`(?i)^suggestion: ([^.]{2,40})\.\s*`)

// byPart leads each suggestion with the part it is about, so the list can be scanned.
func byPart(list []claims.Claim) []claims.Claim {
	out := slices.Clone(list)
	for i := range out {
		if m := rePart.FindStringSubmatch(out[i].Text); m != nil {
			out[i].Text = "**" + strings.ToUpper(m[1][:1]) + m[1][1:] + ".** " + out[i].Text[len(m[0]):]
		}
	}
	return out
}

// points is every point sorted once; the report and the brief are both written from it.
type points struct{ users, feel, assumed, marks, open, fixed, built, struck []claims.Claim }

func gather(project string) (p points) {
	cs, err := claims.Open(project)
	if err != nil {
		return p
	}
	for _, c := range cs.List() {
		switch {
		case c.Status == "struck":
			p.struck = append(p.struck, c)
		case c.Kind == "users" && c.Confirmed():
			p.users = append(p.users, c)
		case c.Kind == "design" && c.Confirmed():
			p.feel = append(p.feel, c)
		case (c.Kind == "users" || c.Kind == "design") && c.Text != "" && c.Status == "unreviewed":
			p.assumed = append(p.assumed, c)
		case c.Kind == "fix" && c.Status == "fixed":
			p.fixed = append(p.fixed, c)
		case c.Kind == "fix" && (c.Status == "open" || c.Status == "queued"):
			p.open = append(p.open, c)
		case c.Kind == "redesign" && (c.Status == "done" || c.Status == "fixed"):
			p.built = append(p.built, c)
		case c.Kind == "redesign":
			p.marks = append(p.marks, c)
		}
	}
	return p
}

// Build writes the report from the project's points. Only confirmed points are stated as fact.
func Build(project string) string {
	p := gather(project)
	var b strings.Builder
	fmt.Fprintf(&b, "# Design record\n\nExported %s with Fitting Room. The date and code version (commit) show when each point was confirmed or last changed. If the app has changed since, the point may no longer be true.\n", time.Now().Format("2006-01-02"))
	section(&b, "Faults still open", p.open, "None.")
	section(&b, "Marked for redesign", byPart(p.marks), "None.")
	section(&b, "Who uses the app", p.users, "No confirmed points yet.")
	section(&b, "How the design feels and what works", p.feel, "No confirmed points yet.")
	if o, err := overview.Load(project); err == nil && o != nil {
		b.WriteString("\n" + o.Markdown())
	}
	b.WriteString("\n## Design system\n\n")
	if c, ok := design.Chosen(project); ok {
		fmt.Fprintf(&b, "Chosen: **%s** (%s).\n", c.System, c.At)
	} else {
		b.WriteString("_None chosen._\n")
	}
	section(&b, "Faults found and fixed", p.fixed, "None yet.")
	if len(p.built) > 0 {
		section(&b, "Redesigns done", p.built, "")
	}
	section(&b, "Struck off (no longer true)", p.struck, "None.")
	if names := snapshot.List(project); len(names) > 0 {
		fmt.Fprintf(&b, "\n## Captures kept (%d)\n\n", len(names))
		for i := len(names) - 1; i >= 0; i-- {
			fmt.Fprintf(&b, "- %s\n", snapshot.Label(names[i]))
		}
	} else {
		b.WriteString("\n## Captures kept\n\n_No earlier captures._\n")
	}
	return b.String()
}
