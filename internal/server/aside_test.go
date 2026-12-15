package server

import (
	"github.com/gnxos/aside"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/aside/queue"
	"github.com/gnxos/fittingroom/internal/claims"
)

func TestMakeThisChangeQueuesItAndKeepingItInAsideFinishesIt(t *testing.T) {
	s, cs := claimServer(t)
	m, err := queue.New(queue.Config{Root: s.Project, Dir: filepath.Join(t.TempDir(), "aside"), Allow: []string{"**/*.css"}, GuardCommand: "true"})
	if err != nil {
		t.Fatal(err)
	}
	s.AsideQueue = m
	c, _ := cs.Add(claims.Claim{Kind: "redesign", Text: "Number the points", Evidence: "screen: home-desktop-light.png", Files: "web/app.css, web/home.html"})
	if rec := post(t, s, "/api/claims/"+c.ID+"/make", `{"target":"home"}`, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("without the token: %d", rec.Code)
	}
	if rec := post(t, s, "/api/claims/"+c.ID+"/make", `{"target":"home"}`, testToken); rec.Code != 200 || len(m.List()) != 1 {
		t.Fatalf("make: %d %s", rec.Code, rec.Body)
	}
	if got := m.List()[0].Only; len(got) != 2 || got[0] != "web/app.css" || got[1] != "web/home.html" {
		t.Fatalf("the files the claim names must reach the note: %q", got)
	}
	if got := s.syncNotes(cs)[c.ID]; got != queue.Queued {
		t.Fatalf("state: %q", got)
	}
	// taking it back removes the note, so it is not carried out anyway
	if rec := post(t, s, "/api/claims/"+c.ID, `{"status":"open"}`, testToken); rec.Code != 200 || len(m.List()) != 0 {
		t.Fatalf("take back: %d %s, %d notes", rec.Code, rec.Body, len(m.List()))
	}
}

func TestReportPageRendersTheReportAndEscapesIt(t *testing.T) {
	md := "# Design record\n\n## Who uses the app\n\n- Two parents **share** the log _(2026-12-12)_\n- <script>x</script> and `code`\n\n### Flows\n\n1. home: reads\n2. home: copies\n"
	h := string(markdownHTML(md))
	for _, want := range []string{"<h2>Who uses the app</h2>", "<li>Two parents <b>share</b> the log <em>(2026-12-12)</em></li>", "&lt;script&gt;x&lt;/script&gt;", "<h3>Flows</h3>", "<ol><li>home: reads</li><li>home: copies</li></ol>", "<code>code</code>"} {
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

func TestUsageListsWhatAsideRecorded(t *testing.T) {
	s, _ := claimServer(t)
	m, err := queue.New(queue.Config{Root: s.Project, Dir: filepath.Join(t.TempDir(), "aside"), Allow: []string{"**/*.css"}, GuardCommand: "true"})
	if err != nil {
		t.Fatal(err)
	}
	s.AsideQueue = m
	m.RecordUsage("change", 2, aside.Usage{Cost: 0.3, In: 5}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/usage", nil)
	req.Host = "127.0.0.1:8787"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"cost":0.3`) || !strings.Contains(rec.Body.String(), `"notes":2`) {
		t.Fatalf("usage: %d %s", rec.Code, rec.Body)
	}
}

func TestReportEndsWithTheUsageLine(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	rec := httptest.NewRecorder()
	s.reportHTML(rec, httptest.NewRequest("GET", "/report", nil))
	if !strings.Contains(rec.Body.String(), "Usage: none yet") {
		t.Fatal(rec.Body.String())
	}
}

func TestAChosenMockupIsNamedInTheNote(t *testing.T) {
	got := noteText(claims.Claim{Text: "Chosen: usage-footer (c-big-figures style)", Evidence: "mockup: usage-footer--c-big-figures"})
	if !strings.Contains(got, ".fitting-room/mockups/usage-footer--c-big-figures.html") || !strings.Contains(got, "match the mock-up") {
		t.Fatal(got)
	}
	if noteText(claims.Claim{Text: "x", Evidence: "mockup: ../../etc/passwd"}) != "x (mockup: ../../etc/passwd)" {
		t.Fatal("a path that is not a plain mock-up name must not be used")
	}
}
