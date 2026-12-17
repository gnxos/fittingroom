package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/claims"
)

func reviewServer(t *testing.T) *Server {
	t.Helper()
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	d := filepath.Join(s.Project, ".fitting-room")
	os.MkdirAll(filepath.Join(d, "screens"), 0o755)
	os.MkdirAll(filepath.Join(d, "mockups"), 0o755)
	os.WriteFile(filepath.Join(d, "flow.json"), []byte(`{"screens":[{"name":"Day view","path":"/","actions":[]},{"name":"Tasks panel","path":"/","actions":["click:#tasks"]}]}`), 0o644)
	for _, f := range []string{"flow-01-day-view-desktop-light.png", "flow-01-day-view-mobile-light-1.png", "flow-02-tasks-panel-desktop-light.png", "home-desktop-light.png"} {
		os.WriteFile(filepath.Join(d, "screens", f), []byte("png"), 0o644)
	}
	os.WriteFile(filepath.Join(d, "mockups", "day-view--taste-skill.html"), []byte("<p>x</p>"), 0o644)
	os.WriteFile(filepath.Join(d, "overview.json"), []byte(`{"purpose":"x","screens":[{"name":"Day view","purpose":"Today at a glance","actions":["Log"]}]}`), 0o644)
	cs, err := s.claimStore()
	if err != nil {
		t.Fatal(err)
	}
	cs.Add(claims.Claim{Kind: "fix", Text: "The Day view has buttons under 44px", Evidence: "audit", Confidence: "high", Status: "open"})
	cs.Add(claims.Claim{Kind: "fix", Text: "Other thing", Evidence: "screen:Tasks panel:mobile", Confidence: "high", Status: "open"})
	cs.Add(claims.Claim{Kind: "fix", Text: "Already repaired Day view fault", Evidence: "audit", Confidence: "high", Status: "fixed"})
	return s
}

type reviewReply struct {
	Units []ReviewUnit `json:"units"`
	Done  int          `json:"done"`
	Total int          `json:"total"`
}

func TestReviewListsScreensWithTheirPicturesIssuesAndLooks(t *testing.T) {
	s := reviewServer(t)
	var r reviewReply
	if err := json.Unmarshal(get(t, s, "/api/review").Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Total != 2 || r.Units[0].Key != "flow-01-day-view" || r.Units[1].Key != "flow-02-tasks-panel" {
		t.Fatalf("flow screens in order, and the home page not listed again beside the first screen at /: %+v", r.Units)
	}
	day := r.Units[0]
	if day.Desktop != "flow-01-day-view-desktop-light.png" || day.Phone != "flow-01-day-view-mobile-light-1.png" {
		t.Errorf("pictures not matched: %+v", day)
	}
	if day.Purpose != "Today at a glance" || len(day.Actions) != 1 {
		t.Errorf("the overview must say what the screen is for: %+v", day)
	}
	if len(day.Issues) != 1 || !strings.Contains(day.Issues[0].Text, "44px") {
		t.Errorf("only the open fault that names this screen belongs here (not the repaired one): %+v", day.Issues)
	}
	if len(r.Units[1].Issues) != 1 || r.Units[1].Issues[0].Text != "Other thing" {
		t.Errorf("a fault named by its check belongs to that screen: %+v", r.Units[1].Issues)
	}
	if len(day.Mockups) != 1 || day.Mockups[0] != "day-view--taste-skill" {
		t.Errorf("looks built for this screen must be listed: %+v", day.Mockups)
	}
}

func TestAQuotedFileNameDoesNotMoveAFault(t *testing.T) {
	s := reviewServer(t)
	cs, err := s.claimStore()
	if err != nil {
		t.Fatal(err)
	}
	cs.Add(claims.Claim{Kind: "fix", Text: "Raw file names are listed", Evidence: "screen: flow-02-tasks-panel-desktop-light.png; 'flow-01-day-view-desktop-light.png'", Confidence: "high", Status: "open"})
	u := s.reviewUnits()
	if len(u[0].Issues) != 1 || len(u[1].Issues) != 2 {
		t.Errorf("the fault belongs only to the screen its evidence names: %+v", u)
	}
}

func TestReviewProgressAndNotesAreSaved(t *testing.T) {
	s := reviewServer(t)
	body := `{"key":"flow-01-day-view","status":"done","note":"Make the log button the main thing"}`
	if rec := post(t, s, "/api/review", body, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("saving needs the token, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/review", `{"key":"../../x","status":"done"}`, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("an unknown screen must be refused, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/review", `{"key":"flow-01-day-view","status":"maybe"}`, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("a bad status must be refused, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/review", body, testToken); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	var r reviewReply
	json.Unmarshal(get(t, s, "/api/review").Body.Bytes(), &r)
	if r.Done != 1 || r.Units[0].Status != "done" || r.Units[0].Note != "Make the log button the main thing" {
		t.Fatalf("progress and note must persist: %+v", r)
	}
}

func TestReviewShowsWhatClaudeUnderstood(t *testing.T) {
	s := reviewServer(t)
	os.MkdirAll(filepath.Join(s.Project, ".fitting-room", "understanding"), 0o755)
	os.WriteFile(filepath.Join(s.Project, ".fitting-room", "understanding", "day-view.md"), []byte("**What I understood you want**: the log button first."), 0o644)
	var r reviewReply
	json.Unmarshal(get(t, s, "/api/review").Body.Bytes(), &r)
	if !strings.Contains(r.Units[0].Understood, "the log button first") || r.Units[1].Understood != "" {
		t.Fatalf("each screen must show only its own understanding: %+v", r.Units)
	}
}

func TestAReviewedScreenComesBackOnlyForANewSuggestion(t *testing.T) {
	s := reviewServer(t)
	post(t, s, "/api/review", `{"key":"flow-01-day-view","status":"done","note":""}`, testToken)
	os.WriteFile(filepath.Join(s.Project, ".fitting-room", "screens", "flow-01-day-view-desktop-light.png"), []byte("a new capture of the screen"), 0o644)
	if u := s.reviewUnits()[0]; u.Status != "done" {
		t.Fatalf("a new picture alone must not reopen it: %+v", u)
	}
	cs, _ := s.claimStore()
	cs.Add(claims.Claim{Kind: "fix", Text: "The Day view button is too small"})
	for _, u := range s.reviewUnits() {
		if u.Key == "flow-01-day-view" && (u.Status != "todo" || len(u.Issues) == 0) {
			t.Fatalf("a new fault must reopen it: %+v", u)
		}
	}
}

func TestACompletedScreenComesBackOnlyForANewFault(t *testing.T) {
	s := reviewServer(t)
	post(t, s, "/api/review", `{"key":"flow-01-day-view","status":"done","complete":true}`, testToken)
	cs, _ := s.claimStore()
	cs.Add(claims.Claim{Kind: "redesign", Text: "Suggestion: the Day view could be calmer", Evidence: "screen: flow-01-day-view-desktop-light.png"})
	if u := s.reviewUnits()[0]; u.Key != "flow-01-day-view" || !u.Complete || u.Status != "done" {
		t.Fatalf("a new suggestion reopens neither: a completed screen stays reviewed: %+v", u)
	}
	// saving the review alone keeps the completion
	post(t, s, "/api/review", `{"key":"flow-01-day-view","status":"done"}`, testToken)
	if u := s.reviewUnits()[0]; !u.Complete {
		t.Fatalf("completion lost: %+v", u)
	}
	cs.Add(claims.Claim{Kind: "fix", Text: "The Day view button is too small"})
	if u := s.reviewUnits()[0]; u.Complete {
		t.Fatalf("a new fault must reopen it: %+v", u)
	}
}

func TestFreshnessIsServed(t *testing.T) {
	s := reviewServer(t)
	if body := get(t, s, "/api/fresh").Body.String(); !strings.Contains(body, `"changed"`) {
		t.Fatalf("freshness not served: %s", body)
	}
}

func TestASuggestionAboutNoScreenShowsUnderAppWide(t *testing.T) {
	s := reviewServer(t)
	cs, _ := s.claimStore()
	cs.Add(claims.Claim{Kind: "redesign", Text: "Redesign: the whole feel is too plain", Evidence: "point: abc123"})
	var r reviewReply
	if err := json.Unmarshal(get(t, s, "/api/review").Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	first := r.Units[0]
	if first.Key != "app-wide" || len(first.Issues) != 1 || !strings.Contains(first.Issues[0].Text, "too plain") {
		t.Fatalf("a suggestion that names no screen must show first, not vanish: %+v", first)
	}
	if rec := post(t, s, "/api/review", `{"key":"app-wide","status":"done"}`, testToken); rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	if u := s.reviewUnits()[0]; u.Status != "done" {
		t.Fatalf("Mark reviewed on App-wide must stick: %+v", u)
	}
	more, _ := s.claimStore()
	more.Add(claims.Claim{Kind: "redesign", Text: "Another thing about everything"})
	if u := s.reviewUnits()[0]; u.Status != "todo" {
		t.Fatalf("a new suggestion must reopen App-wide: %+v", u)
	}
}

func TestAnAddedScreenKeepsThePicturesAndMarksOfTheOthers(t *testing.T) {
	s := reviewServer(t)
	post(t, s, "/api/review", `{"key":"flow-01-day-view","status":"done","complete":true}`, testToken)
	// a screen is added in front, and nothing is captured yet
	path := filepath.Join(s.Project, ".fitting-room", "flow.json")
	b, _ := os.ReadFile(path)
	os.WriteFile(path, []byte(strings.Replace(string(b), "[", `[{"name":"New one","path":"/"},`, 1)), 0o644)
	n := 0
	for _, u := range s.reviewUnits() {
		if u.Name == "Day view" || u.Name == "flow-01-day-view" {
			n++
			if !u.Complete || u.Status != "done" || u.Desktop == "" {
				t.Fatalf("pictures and marks must follow the name: %+v", u)
			}
		}
	}
	if n != 1 {
		t.Fatalf("listed %d times", n)
	}
}

func TestOnlyWordingSuggestionsReopenACompletedScreen(t *testing.T) {
	for text, want := range map[string]bool{"Suggestion: sidebar. Group it": false, "Suggestion: wording. Unclear button": true} {
		issues := []ReviewIssue{{ID: "a", Kind: "redesign", Text: text, Status: "open"}}
		if reopened("", issues, true) != want {
			t.Errorf("%q: want reopened %v", text, want)
		}
	}
}
