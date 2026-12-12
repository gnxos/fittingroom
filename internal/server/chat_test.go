package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAskNeedsTokenAndKeepsHistory(t *testing.T) {
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\necho 'The menu is easy to find.'\n"), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	if rec := post(t, s, "/api/chat", `{"question":"Is the menu clear?"}`, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("asking must need the token, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/chat", `{"question":"  "}`, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("an empty question must be refused, got %d", rec.Code)
	}
	rec := post(t, s, "/api/chat", `{"question":"Is the menu clear?","page":"Home"}`, testToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "easy to find") {
		t.Fatalf("answer: %d %s", rec.Code, rec.Body)
	}
	h := get(t, s, "/api/chat")
	if !strings.Contains(h.Body.String(), "Is the menu clear?") || !strings.Contains(h.Body.String(), `"page":"Home"`) {
		t.Fatalf("history should keep the turn: %s", h.Body)
	}
}
