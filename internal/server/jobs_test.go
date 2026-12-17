package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gnxos/fittingroom/internal/jobs"
)

func fakeClaude(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "claude")
	script := `#!/bin/sh
if [ "$FAKE_MODE" = sleep ]; then sleep 30; fi
echo '{"type":"result","result":"Looks built.","total_cost_usd":0.05,"is_error":false}'
`
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func put(t *testing.T, s *Server, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, path, strings.NewReader(body))
	req.Host = "127.0.0.1:8787"
	if token != "" {
		req.Header.Set("X-FR-Token", token)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestJobsNeedTheTokenAndShowProgress(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	s.Jobs = &jobs.Runner{Project: s.Project, Claude: fakeClaude(t)}
	if rec := post(t, s, "/api/jobs", `{"kind":"recheck"}`, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("a job must need the token, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/jobs", `{"kind":"nonsense"}`, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("an unknown job must be refused, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/jobs", `{"kind":"apply"}`, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("an unconfirmed apply must be refused, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/jobs", `{"kind":"recheck"}`, testToken); rec.Code != 200 {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	for i := 0; i < 200; i++ {
		if strings.Contains(get(t, s, "/api/jobs").Body.String(), `"status":"done"`) {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	body := get(t, s, "/api/jobs").Body.String()
	for _, want := range []string{`"status":"done"`, `Looks built.`, `"costUsd":0.05`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
}

func TestASecondJobWaitsAndTheSameOneIsRefused(t *testing.T) {
	t.Setenv("FAKE_MODE", "sleep")
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	s.Jobs = &jobs.Runner{Project: s.Project, Claude: fakeClaude(t)}
	rec := post(t, s, "/api/jobs", `{"kind":"recheck"}`, testToken)
	if rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	if same := post(t, s, "/api/jobs", `{"kind":"recheck"}`, testToken); same.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d", same.Code)
	}
	if other := post(t, s, "/api/jobs", `{"kind":"read"}`, testToken); other.Code != 200 || !strings.Contains(get(t, s, "/api/jobs").Body.String(), `"status":"queued"`) {
		t.Fatalf("a different job waits: %d %s", other.Code, other.Body)
	}
	if c := post(t, s, "/api/jobs/"+s.Jobs.Waiting()[0].ID+"/cancel", `{}`, testToken); c.Code != 200 {
		t.Fatalf("remove from the line: %d %s", c.Code, c.Body)
	}
	id := s.Jobs.Current().ID
	if c := post(t, s, "/api/jobs/"+id+"/cancel", `{}`, testToken); c.Code != 200 {
		t.Fatalf("cancel: %d %s", c.Code, c.Body)
	}
}

func TestIntentIsSavedForClaudeToRead(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	if rec := put(t, s, "/api/intent", `{"text":"Make the schedule the main thing"}`, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("saving needs the token, got %d", rec.Code)
	}
	if rec := put(t, s, "/api/intent", `{"text":"Make the schedule the main thing"}`, testToken); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Project, ".fitting-room", "intent.md")); string(b) != "Make the schedule the main thing" {
		t.Fatalf("not saved where Claude reads it: %q", b)
	}
	if !strings.Contains(get(t, s, "/api/intent").Body.String(), "Make the schedule") {
		t.Error("not read back")
	}
	if rec := put(t, s, "/api/intent", `{"text":"`+strings.Repeat("a", 30000)+`"}`, testToken); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("an oversized intent must be refused, got %d", rec.Code)
	}
}

func TestStylesAreListedForTheBoard(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	body := get(t, s, "/api/styles").Body.String()
	for _, want := range []string{`"hallmark"`, `"taste-skill"`, `"installed":false`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
}

func TestOverviewAndReportAreServed(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	if body := get(t, s, "/api/overview").Body.String(); !strings.Contains(body, `"overview":null`) {
		t.Fatalf("no overview yet must be null: %s", body)
	}
	os.MkdirAll(filepath.Join(s.Project, ".fitting-room"), 0o755)
	os.WriteFile(filepath.Join(s.Project, ".fitting-room", "overview.json"), []byte(`{"purpose":"Plant care","screens":[{"name":"Home","purpose":"Start"}]}`), 0o644)
	if body := get(t, s, "/api/overview").Body.String(); !strings.Contains(body, "Plant care") {
		t.Fatalf("overview not served: %s", body)
	}
	rec := get(t, s, "/api/report")
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "design-report.md") || !strings.Contains(rec.Body.String(), "## What this app does") || !strings.Contains(rec.Body.String(), "Plant care") {
		t.Fatalf("report must be a download that includes the overview: %s", rec.Body)
	}
	os.WriteFile(filepath.Join(s.Project, ".fitting-room", "overview.json"), []byte(`{broken`), 0o644)
	if body := get(t, s, "/api/overview").Body.String(); !strings.Contains(body, "not valid JSON") {
		t.Fatalf("a broken file must be explained: %s", body)
	}
}
