package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/design"
	"github.com/gnxos/fittingroom/internal/docs"
)

const testToken = "tok-123"

func post(t *testing.T, s *Server, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Host = "127.0.0.1:8787"
	if token != "" {
		req.Header.Set("X-FR-Token", token)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func claimServer(t *testing.T) (*Server, *claims.Store) {
	t.Helper()
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	cs, err := s.claimStore()
	if err != nil {
		t.Fatal(err)
	}
	return s, cs
}

func TestChangesNeedTheToken(t *testing.T) {
	s, cs := claimServer(t)
	c, _ := cs.Add(claims.Claim{Kind: "users", Text: "x"})
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"add without token":    post(t, s, "/api/claims", `{"kind":"users","text":"y"}`, ""),
		"add with wrong token": post(t, s, "/api/claims", `{"kind":"users","text":"y"}`, "nope"),
		"update no token":      post(t, s, "/api/claims/"+c.ID, `{"status":"kept"}`, ""),
		"delete no token":      post(t, s, "/api/claims/"+c.ID, `{"delete":true}`, ""),
	} {
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: got %d, want 403", name, rec.Code)
		}
	}
	if l := cs.List(); len(l) != 1 || l[0].Status != "unreviewed" {
		t.Errorf("refused requests must change nothing: %+v", l)
	}
}

func TestAServerWithNoTokenRefusesEveryChange(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	if rec := post(t, s, "/api/claims", `{"kind":"users","text":"y"}`, ""); rec.Code != http.StatusForbidden {
		t.Errorf("got %d, want 403", rec.Code)
	}
}

func TestUserAddsKeepsEditsAndDeletes(t *testing.T) {
	s, cs := claimServer(t)
	rec := post(t, s, "/api/claims", `{"kind":"users","text":"Grandparents use it on Fridays"}`, testToken)
	var added claims.Claim
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &added) != nil || added.Status != "kept" || added.Confidence != "high" {
		t.Fatalf("a point the user adds is confirmed from the start: %d %s", rec.Code, rec.Body)
	}
	g, _ := cs.Add(claims.Claim{Kind: "design", Text: "Rounded corners"})
	if rec := post(t, s, "/api/claims/"+g.ID, `{"status":"kept"}`, testToken); rec.Code != 200 {
		t.Fatalf("keep: %d %s", rec.Code, rec.Body)
	}
	if rec := post(t, s, "/api/claims/"+g.ID, `{"text":"Square corners","status":"edited"}`, testToken); rec.Code != 200 {
		t.Fatalf("edit: %d %s", rec.Code, rec.Body)
	}
	for _, c := range cs.List() {
		if c.ID == g.ID && (c.Text != "Square corners" || c.Original != "Rounded corners" || !c.Confirmed()) {
			t.Errorf("edit not stored: %+v", c)
		}
	}
	if rec := post(t, s, "/api/claims/"+g.ID, `{"delete":true}`, testToken); rec.Code != 200 || len(cs.List()) != 1 {
		t.Errorf("delete: %d, %d left", rec.Code, len(cs.List()))
	}
}

func TestBadValuesAndUnknownIDsAreRefused(t *testing.T) {
	s, cs := claimServer(t)
	c, _ := cs.Add(claims.Claim{Kind: "users", Text: "x"})
	cases := map[string]*httptest.ResponseRecorder{
		"bad status":   post(t, s, "/api/claims/"+c.ID, `{"status":"approved"}`, testToken),
		"bad kind":     post(t, s, "/api/claims", `{"kind":"colour","text":"y"}`, testToken),
		"empty add":    post(t, s, "/api/claims", `{"kind":"users","text":""}`, testToken),
		"not json":     post(t, s, "/api/claims", `nope`, testToken),
		"unknown id":   post(t, s, "/api/claims/deadbeef", `{"status":"kept"}`, testToken),
		"unknown drop": post(t, s, "/api/claims/deadbeef", `{"delete":true}`, testToken),
	}
	for name, rec := range cases {
		if rec.Code < 400 || rec.Code >= 500 {
			t.Errorf("%s: got %d, want a 4xx", name, rec.Code)
		}
	}
	if l := cs.List(); len(l) != 1 || l[0].Status != "unreviewed" {
		t.Errorf("nothing may change: %+v", l)
	}
}

func TestForeignOriginCannotChangeClaims(t *testing.T) {
	s, cs := claimServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/claims", strings.NewReader(`{"kind":"users","text":"y"}`))
	req.Host = "127.0.0.1:8787"
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("X-FR-Token", testToken) // even a leaked token is useless from another origin
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || len(cs.List()) != 0 {
		t.Errorf("got %d with %d claims", rec.Code, len(cs.List()))
	}
}

func TestBoardPageCarriesTheToken(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	body := get(t, s, "/").Body.String()
	if !strings.Contains(body, testToken) || strings.Contains(body, "@@TOKEN@@") {
		t.Error("the served page must contain the run's token, not the placeholder")
	}
}

func TestRedesignMarksStartOpenAndShowInTheBrief(t *testing.T) {
	s, cs := claimServer(t)
	rec := post(t, s, "/api/claims", `{"kind":"redesign","text":"Make the month readable","evidence":"screen: month"}`, testToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("add redesign mark: %d %s", rec.Code, rec.Body.String())
	}
	var found claims.Claim
	for _, c := range cs.List() {
		if c.Kind == "redesign" {
			found = c
		}
	}
	if found.Status != "open" || found.Evidence != "screen: month" {
		t.Fatalf("a redesign mark starts open with its target: %+v", found)
	}
	if got := docs.ReadBrief(s.Project); !strings.Contains(got, "Make the month readable") {
		t.Errorf("the brief should list the mark: %s", got)
	}
}

func TestTheAcceptedChangeGoesWithTheNote(t *testing.T) {
	c := claims.Claim{Kind: "fix", Text: "The subtitle shows a web path", Evidence: "screen: a.png", Change: "Say it in words"}
	if got := noteText(c); got != "The subtitle shows a web path Change to make: Say it in words (screen: a.png)" {
		t.Errorf("note = %q", got)
	}
}

func TestTheDesignSystemCanBeMarkedCompleteAndReopened(t *testing.T) {
	s, _ := claimServer(t)
	if rec := post(t, s, "/api/design/done", `{"done":true}`, ""); rec.Code != http.StatusForbidden || design.Done(s.Project) {
		t.Fatalf("no token, no change: %d", rec.Code)
	}
	for _, want := range []bool{true, false} {
		rec := post(t, s, "/api/design/done", fmt.Sprintf(`{"done":%v}`, want), testToken)
		if rec.Code != 200 || design.Done(s.Project) != want {
			t.Fatalf("done=%v: %d %s", want, rec.Code, rec.Body)
		}
	}
}
