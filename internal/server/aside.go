package server

import (
	"cmp"
	"errors"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/gnxos/aside/queue"
	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
	"github.com/gnxos/fittingroom/internal/docs"
	"github.com/gnxos/fittingroom/internal/jobs"
)

// The side panel is the aside program running next to the board: the board only links to it (in a frame) and
// hands it the fixes. AsideURL and AsideQueue stay empty when it could not start, and the board works without it.

func (s *Server) asideAPI(w http.ResponseWriter, _ *http.Request) {
	// shots is where screenshots are, as a path from the project, which is how Aside is told about a picture.
	shots, _ := filepath.Rel(s.Project, filepath.Join(datadir.Path(s.Project), "screens"))
	review, queued := 0, 0        // what is waiting for you: decisions and questions, and notes not sent yet
	rejected := map[string]bool{} // changes the reviewer or your check failed; notes sent together are one
	if s.AsideQueue != nil {
		for _, it := range s.AsideQueue.List() {
			if it.Status == queue.Review && (it.Verdict == "fail" || it.Check == "failed") {
				rejected[cmp.Or(it.Batch, it.ID)] = true
			}
			switch it.Status {
			case queue.Review, queue.Asking:
				review++
			case queue.Queued:
				queued++
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"url": s.AsideURL, "shots": shots, "review": review, "queued": queued, "rejected": len(rejected)})
}

// AsideContext is what Aside's chat is told about a page: the points you confirmed, so it answers with them in mind.
func (s *Server) AsideContext(page string) string {
	cs, err := s.claimStore()
	if err != nil {
		return ""
	}
	var b strings.Builder
	for _, c := range cs.List() {
		if (c.Kind == "users" || c.Kind == "design") && (c.Status == "kept" || c.Status == "edited") {
			b.WriteString("- " + c.Text + "\n")
		}
	}
	if b.Len() == 0 {
		return ""
	}
	if b.Len() > 3000 {
		return "Points the user confirmed about the app:\n" + b.String()[:3000]
	}
	return "Points the user confirmed about the app:\n" + b.String()
}

var mockupInEvidence = regexp.MustCompile(`mockup: ([a-z0-9][a-z0-9._-]*)`)

// noteText is what Aside is told. A chosen mock-up is named by file, so Claude builds that look and not its own idea of it.
func noteText(c claims.Claim) string {
	if m := mockupInEvidence.FindStringSubmatch(c.Evidence); m != nil {
		return "Make the real page match the mock-up that was chosen. First open .fitting-room/mockups/" + m[1] + ".html and copy its layout, words, sizes and states exactly. " +
			"Keep what the page already has that the mock-up does not show, and change nothing else. (" + c.Text + ")"
	}
	if c.Change != "" { // the wording the user accepted or wrote
		return c.Text + " Change to make: " + c.Change + " (" + c.Evidence + ")"
	}
	return c.Text + " (" + c.Evidence + ")"
}

var shotInEvidence = regexp.MustCompile(`screen: ([A-Za-z0-9._-]+\.png)`)

// makeChange puts one suggestion or fault in the Aside queue, with its screenshot. You still press Send there.
func (s *Server) makeChange(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	if s.AsideQueue == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Aside is not running"})
		return
	}
	var in struct{ Target string }
	if !decode(w, r, &in) {
		return
	}
	cs, err := s.claimStore()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	for _, c := range cs.List() {
		if c.ID != r.PathValue("id") || (c.Kind != "fix" && c.Kind != "redesign") || c.Status != "open" {
			continue
		}
		var images []string
		if m := shotInEvidence.FindStringSubmatch(c.Evidence); m != nil {
			shot := filepath.Join(datadir.Path(s.Project), "screens", m[1])
			if rel, err := filepath.Rel(s.Project, shot); err == nil {
				if _, err := os.Stat(shot); err == nil {
					images = []string{rel}
				}
			}
		}
		var only []string
		for _, f := range strings.Split(c.Files, ",") {
			if f = strings.TrimSpace(f); f != "" {
				only = append(only, f)
			}
		}
		it, err := s.AsideQueue.AddNote(queue.Note{Text: noteText(c), Target: in.Target, Images: images, Only: only})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		queued := "queued"
		if _, err := cs.Update(c.ID, claims.Patch{Status: &queued, Note: &it.ID}); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"note": it.ID})
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "there is nothing open to change with that id"})
}

// syncNotes says where each queued change stands in Aside, and finishes the ones you kept there.
func (s *Server) syncNotes(cs *claims.Store) map[string]string {
	out := map[string]string{}
	if s.AsideQueue == nil {
		return out
	}
	items := s.AsideQueue.List()
	for _, c := range cs.List() {
		if c.Status != "queued" {
			continue
		}
		for _, it := range items {
			// fixes queued before notes were remembered are found by their words
			if it.ID != c.Note && (c.Note != "" || it.Text != noteText(c)) {
				continue
			}
			out[c.ID] = it.Status
			if it.Status == queue.Approved {
				done := "done"
				if c.Kind == "fix" {
					done = "fixed"
				}
				_, _ = cs.Update(c.ID, claims.Patch{Status: &done})
			}
			break
		}
	}
	return out
}

// dropNote takes a change out of the Aside queue. A change Claude has already made must be decided there first.
func (s *Server) dropNote(cs *claims.Store, id string) error {
	if s.AsideQueue == nil {
		return nil
	}
	for _, c := range cs.List() {
		if c.ID != id || c.Status != "queued" {
			continue
		}
		for _, it := range s.AsideQueue.List() {
			if it.ID != c.Note {
				continue
			}
			switch it.Status {
			case queue.Running, queue.Review, queue.Asking:
				return errors.New("Claude has started working on this. Decide it in Aside first.")
			case queue.Approved:
				return nil
			}
			return s.AsideQueue.Remove(it.ID)
		}
	}
	return nil
}

var reportPage = template.Must(template.New("report").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Design report</title>
<style>
:root{color-scheme:light dark;--bg:#fafaf5;--ink:#1a1a1a;--mute:#62625f;--accent:#3553ff}
@media (prefers-color-scheme:dark){:root{--bg:#0a0d1a;--ink:#e8e6dc;--mute:#9a9894;--accent:#6b8eff}}
body{margin:0;background:var(--bg);color:var(--ink);font:17px/1.6 Literata,"Iowan Old Style",Georgia,serif}
main{max-width:46rem;margin:0 auto;padding:32px 16px 64px}
h1,h2,h3{font-family:"VT323",ui-monospace,"SF Mono",Menlo,monospace;font-weight:400;line-height:1.2;text-wrap:balance}h3{font-size:22px}
summary{list-style:none}summary::-webkit-details-marker{display:none}summary::before{content:"\25B8";margin-right:8px}details[open]>summary::before{content:"\25BE"}
h1{font-size:40px;margin:0}h2{font-size:26px;margin-top:32px}
@font-face{font-family:"VT323";font-weight:400;font-display:swap;src:url(/fonts/vt323-400.woff2) format("woff2")}
.top{display:flex;justify-content:space-between;align-items:center;gap:16px;flex-wrap:wrap}
.dl{font:inherit;padding:6px 14px;color:var(--ink);background:var(--bg);border:2px solid var(--ink);box-shadow:2px 2px 0 0 var(--ink);text-decoration:none}
.foot{margin-top:48px;padding-top:12px;border-top:1px solid var(--mute);color:var(--mute);font-size:15px}li{margin:10px 0}summary{cursor:pointer;padding:10px 0}em{color:var(--mute)}code{overflow-wrap:anywhere}
</style><main><div class="top"><h1>Design report</h1><a class="dl" href="/api/report" download>Download</a></div>{{.Body}}<p class="foot">{{.Usage}}</p></main></html>`))

var (
	reBold   = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	reCode   = regexp.MustCompile("`([^`\\n]+)`")
	reItalic = regexp.MustCompile(`(^|[\s(])_([^_\n]+)_`)
)

// markdownHTML turns the report's small subset of markdown (headings, bullets, paragraphs, bold, italic, code) into HTML.
// Everything is escaped first, so nothing in the report can become markup.
var reNumbered = regexp.MustCompile(`^\d+\. `)

func markdownHTML(md string) template.HTML {
	inline := func(t string) string {
		t = html.EscapeString(t)
		t = reBold.ReplaceAllString(t, "<b>$1</b>")
		t = reCode.ReplaceAllString(t, "<code>$1</code>")
		return reItalic.ReplaceAllString(t, "$1<em>$2</em>")
	}
	var b strings.Builder
	list := "" // "ul" or "ol" while a list is open
	closeList := func() {
		if list != "" {
			b.WriteString("</" + list + ">\n")
			list = ""
		}
	}
	item := func(kind, text string) {
		if list != kind {
			closeList()
			b.WriteString("<" + kind + ">")
			list = kind
		}
		b.WriteString("<li>" + inline(text) + "</li>")
	}
	for _, line := range strings.Split(md, "\n") {
		switch {
		case strings.HasPrefix(line, "- "):
			item("ul", strings.TrimPrefix(line, "- "))
		case reNumbered.MatchString(line):
			item("ol", reNumbered.ReplaceAllString(line, ""))
		case strings.HasPrefix(line, "### "):
			closeList()
			b.WriteString("<h3>" + inline(strings.TrimPrefix(line, "### ")) + "</h3>\n")
		case strings.HasPrefix(line, "## "):
			closeList()
			b.WriteString("<h2>" + inline(strings.TrimPrefix(line, "## ")) + "</h2>\n")
		case strings.HasPrefix(line, "# "): // the title is already the page's heading
			closeList()
		case strings.TrimSpace(line) == "":
			closeList()
		default:
			closeList()
			b.WriteString("<p>" + inline(line) + "</p>\n")
		}
	}
	closeList()
	return template.HTML(b.String())
}

// reFixed finds the lists of finished work; the text inside is escaped, so "</ul>" can only be the list's own end.
var reFixed = regexp.MustCompile(`(?s)(<h2>(Faults found and fixed|Redesigns done)(?: \(\d+\))?</h2>\n)(<ul>.*?</ul>\n)`)

// foldFixed puts each list of finished work behind one line with its count, so what follows is not buried.
func foldFixed(body template.HTML) template.HTML {
	return template.HTML(reFixed.ReplaceAllStringFunc(string(body), func(found string) string {
		m := reFixed.FindStringSubmatch(found)
		label := m[2]
		if label == "Faults found and fixed" {
			label = "Fixed faults"
		}
		return fmt.Sprintf("%s<details><summary>%s (%d)</summary>%s</details>\n", m[1], label, strings.Count(m[3], "<li>"), m[3])
	}))
}

// foldReference closes the two long descriptive parts, so what was decided stands out. The download keeps them open.
func foldReference(body template.HTML) template.HTML {
	parts := strings.Split(string(body), "<h2>")
	for i, p := range parts {
		if head, rest, ok := strings.Cut(p, "</h2>\n"); ok && (head == "What this app does" || strings.HasPrefix(head, "Captures kept")) {
			parts[i] = head + "</h2>\n<details><summary>Show</summary>" + rest + "</details>\n"
		}
	}
	return template.HTML(strings.Join(parts, "<h2>"))
}

// reportHTML is the design report as a page, with a button to download it.
func (s *Server) reportHTML(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = reportPage.Execute(w, struct {
		Body  template.HTML
		Usage string
	}{foldReference(foldFixed(markdownHTML(docs.Build(s.Project)))), s.usageLine()})
}

// usageRuns is every Claude call on this project: Aside's and the board's own jobs, oldest first.
func (s *Server) usageRuns() []queue.UsageRun {
	runs := jobs.Usage(s.Project)
	if s.AsideQueue != nil {
		runs = append(runs, s.AsideQueue.Usage()...)
	}
	slices.SortStableFunc(runs, func(a, b queue.UsageRun) int { return strings.Compare(a.At, b.At) })
	return runs
}

// usageLine is what Claude has used on this project, the same sum as the board's footer.
func (s *Server) usageLine() string {
	runs := s.usageRuns()
	if len(runs) == 0 {
		return "Usage: none yet"
	}
	var turns, tok, cached int
	var ms int64
	var cost float64
	for _, r := range runs {
		turns, tok, ms, cost = turns+r.Turns, tok+r.In+r.Out, ms+r.Ms, cost+r.Cost
		cached += r.CacheRead + r.CacheWrite
	}
	return fmt.Sprintf("Usage: %d calls, %d turns, %d min agent time, %dk new tokens and %dk cached, about $%.2f", len(runs), turns, ms/60000, tok/1000, cached/1000, cost)
}

// frameSrc is the CSP source that lets the board show the side panel, or "'none'" when there is none.
func (s *Server) frameSrc() string {
	if u, err := url.Parse(s.AsideURL); err == nil && u.Host != "" {
		return fmt.Sprintf("'self' %s://%s", u.Scheme, u.Host) // 'self' is the Looks previews
	}
	return "'self'"
}

// usage hands the page every Claude call (tokens, cost, time); the page adds it up.
func (s *Server) usage(w http.ResponseWriter, _ *http.Request) {
	runs := s.usageRuns()
	if runs == nil {
		runs = []queue.UsageRun{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
}
