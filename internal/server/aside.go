package server

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
	"github.com/gnxos/fittingroom/internal/docs"
)

// The side panel is the aside program running next to the board: the board only links to it (in a frame) and
// hands it the fixes. AsideURL and AsideQueue stay empty when it could not start, and the board works without it.

func (s *Server) asideAPI(w http.ResponseWriter, _ *http.Request) {
	// shots is where screenshots are, as a path from the project, which is how Aside is told about a picture.
	shots, _ := filepath.Rel(s.Project, filepath.Join(datadir.Path(s.Project), "screens"))
	writeJSON(w, http.StatusOK, map[string]string{"url": s.AsideURL, "shots": shots})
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

// queueFixes puts every open fix into the aside queue (not sent yet) and marks it queued here, so it leaves the to-do list.
func (s *Server) queueFixes(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	if s.AsideQueue == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "the side panel is not running"})
		return
	}
	cs, err := s.claimStore()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var body struct {
		Targets map[string]string `json:"targets"` // claim id -> the page it is about
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body)
	n := 0
	for _, c := range cs.List() {
		if c.Kind != "fix" || c.Status != "open" {
			continue
		}
		if _, err := s.AsideQueue.Add(c.Text+" ("+c.Evidence+")", body.Targets[c.ID], false); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "queued": n})
			return
		}
		queued := "queued"
		if _, err := cs.Update(c.ID, claims.Patch{Status: &queued}); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		n++
	}
	writeJSON(w, http.StatusOK, map[string]int{"queued": n})
}

var reportPage = template.Must(template.New("report").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Design report</title>
<style>
:root{color-scheme:light dark;--bg:#fafaf5;--ink:#1a1a1a;--mute:#62625f;--accent:#3553ff}
@media (prefers-color-scheme:dark){:root{--bg:#0a0d1a;--ink:#e8e6dc;--mute:#9a9894;--accent:#6b8eff}}
body{margin:0;background:var(--bg);color:var(--ink);font:17px/1.6 Literata,"Iowan Old Style",Georgia,serif}
main{max-width:46rem;margin:0 auto;padding:32px 16px 64px}
h1,h2{font-family:"VT323",ui-monospace,"SF Mono",Menlo,monospace;text-transform:uppercase;letter-spacing:.03em;font-weight:400}h1{font-size:40px;margin:0}h2{font-size:26px;margin-top:32px}
@font-face{font-family:"VT323";font-weight:400;font-display:swap;src:url(/fonts/vt323-400.woff2) format("woff2")}
.top{display:flex;justify-content:space-between;align-items:center;gap:16px;flex-wrap:wrap}
.dl{font:inherit;padding:6px 14px;color:var(--ink);background:var(--bg);border:2px solid var(--ink);box-shadow:2px 2px 0 0 var(--ink);text-decoration:none}
li{margin:10px 0}em{color:var(--mute)}code{overflow-wrap:anywhere}
</style><main><div class="top"><h1>Design report</h1><a class="dl" href="/api/report" download>Download</a></div>{{.}}</main></html>`))

var (
	reBold   = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	reCode   = regexp.MustCompile("`([^`\\n]+)`")
	reItalic = regexp.MustCompile(`(^|[\s(])_([^_\n]+)_`)
)

// markdownHTML turns the report's small subset of markdown (headings, bullets, paragraphs, bold, italic, code) into HTML.
// Everything is escaped first, so nothing in the report can become markup.
func markdownHTML(md string) template.HTML {
	inline := func(t string) string {
		t = html.EscapeString(t)
		t = reBold.ReplaceAllString(t, "<b>$1</b>")
		t = reCode.ReplaceAllString(t, "<code>$1</code>")
		return reItalic.ReplaceAllString(t, "$1<em>$2</em>")
	}
	var b strings.Builder
	inList := false
	closeList := func() {
		if inList {
			b.WriteString("</ul>\n")
			inList = false
		}
	}
	for _, line := range strings.Split(md, "\n") {
		switch {
		case strings.HasPrefix(line, "- "):
			if !inList {
				b.WriteString("<ul>")
				inList = true
			}
			b.WriteString("<li>" + inline(strings.TrimPrefix(line, "- ")) + "</li>")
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

// reportHTML is the design report as a page, with a button to download it.
func (s *Server) reportHTML(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = reportPage.Execute(w, markdownHTML(docs.Build(s.Project)))
}

// frameSrc is the CSP source that lets the board show the side panel, or "'none'" when there is none.
func (s *Server) frameSrc() string {
	if u, err := url.Parse(s.AsideURL); err == nil && u.Host != "" {
		return fmt.Sprintf("'self' %s://%s", u.Scheme, u.Host) // 'self' is the Looks previews
	}
	return "'self'"
}
