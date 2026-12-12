package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/aside/queue"
	"github.com/gnxos/fittingroom/internal/claims"
)

func TestOpenFixesMoveToTheAsideQueueAndLeaveTheTodoList(t *testing.T) {
	s, cs := claimServer(t)
	fix, _ := cs.Add(claims.Claim{Kind: "fix", Text: "Buttons are under 44px", Evidence: "mobile", Status: "open"})
	done, _ := cs.Add(claims.Claim{Kind: "fix", Text: "Old fix", Status: "fixed"})
	if rec := post(t, s, "/api/fixes/queue", "{}", testToken); rec.Code != http.StatusConflict {
		t.Fatalf("no side panel running: %d, want 409", rec.Code)
	}
	m, err := queue.New(queue.Config{Root: s.Project, Dir: filepath.Join(t.TempDir(), "aside"), Allow: []string{"**/*.css"}, GuardCommand: "true"})
	if err != nil {
		t.Fatal(err)
	}
	s.AsideQueue = m
	if rec := post(t, s, "/api/fixes/queue", "{}", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("without the token: %d, want 403", rec.Code)
	}
	if rec := post(t, s, "/api/fixes/queue", `{"targets":{"`+fix.ID+`":"Tasks"}}`, testToken); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"queued":1`) {
		t.Fatalf("queue: %d %s", rec.Code, rec.Body)
	}
	items := m.List()
	if len(items) != 1 || items[0].Text != "Buttons are under 44px (mobile)" || items[0].Target != "Tasks" || items[0].Status != queue.Queued {
		t.Fatalf("aside queue: %+v", items)
	}
	for _, c := range cs.List() {
		if c.ID == fix.ID && c.Status != "queued" || c.ID == done.ID && c.Status != "fixed" {
			t.Errorf("claim %s is %s", c.ID, c.Status)
		}
	}
	if rec := post(t, s, "/api/fixes/queue", "{}", testToken); !strings.Contains(rec.Body.String(), `"queued":0`) || len(m.List()) != 1 {
		t.Fatalf("a second press must not queue the same fix again: %s", rec.Body)
	}
}

func TestReportPageRendersTheReportAndEscapesIt(t *testing.T) {
	md := "# Design record\n\n## Who uses the app\n\n- Two parents **share** the log _(2026-12-12)_\n- <script>x</script> and `code`\n"
	h := string(markdownHTML(md))
	for _, want := range []string{"<h2>Who uses the app</h2>", "<li>Two parents <b>share</b> the log <em>(2026-12-12)</em></li>", "&lt;script&gt;x&lt;/script&gt;", "<code>code</code>"} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q in:\n%s", want, h)
		}
	}
	if strings.Contains(h, "<script>") || strings.Contains(h, "Design record") {
		t.Errorf("markup must be escaped and the title left to the page:\n%s", h)
	}
	s, _ := claimServer(t)
	req := httptest.NewRequest(http.MethodGet, "/report", nil)
	req.Host = "127.0.0.1:8787"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `href="/api/report" download`) {
		t.Fatalf("report page (%d):\n%s", rec.Code, rec.Body)
	}
}
