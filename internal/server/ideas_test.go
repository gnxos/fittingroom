package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/datadir"
	"github.com/gnxos/fittingroom/internal/snapshot"
)

func TestFeaturesAndMockupsAreListedAndServedSafely(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	dir, _ := datadir.Ensure(s.Project)
	os.MkdirAll(filepath.Join(dir, "features"), 0o755)
	os.MkdirAll(filepath.Join(dir, "mockups"), 0o755)
	os.WriteFile(filepath.Join(dir, "features", "swap-shifts.md"), []byte("# Swapping a shift\n\nToday: five taps."), 0o644)
	os.WriteFile(filepath.Join(dir, "features", "Bad Name.md"), []byte("# no"), 0o644)
	os.WriteFile(filepath.Join(dir, "mockups", "week-a.html"), []byte("<h1>Week</h1>"), 0o644)
	os.WriteFile(filepath.Join(dir, "claims.json"), []byte("secret"), 0o644)

	if b := get(t, s, "/api/features").Body.String(); !strings.Contains(b, `"title":"Swapping a shift"`) || strings.Contains(b, "Bad Name") {
		t.Errorf("features: %s", b)
	}
	if b := get(t, s, "/api/mockups").Body.String(); !strings.Contains(b, `"week-a"`) {
		t.Errorf("mockups: %s", b)
	}
	rec := get(t, s, "/mockups/week-a.html")
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Errorf("a mock-up must be served with a locked-down policy: %d %v", rec.Code, rec.Header())
	}
	for _, bad := range []string{"/mockups/..%2Fclaims.json", "/mockups/claims.json", "/mockups/week-a", "/mockups/Week-A.html"} {
		if rec := get(t, s, bad); rec.Code == 200 {
			t.Errorf("%s must not be served", bad)
		}
	}
}

func TestChangedShowsWhatDiffersFromTheLastSnapshot(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	dir, _ := datadir.Ensure(s.Project)
	os.MkdirAll(filepath.Join(dir, "screens"), 0o755)
	shot := filepath.Join(dir, "screens", "home-desktop-light.png")
	os.WriteFile(shot, []byte("v1"), 0o644)
	if _, err := snapshot.Take(s.Project); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(shot, []byte("v2"), 0o644)
	body := get(t, s, "/api/changed").Body.String()
	if !strings.Contains(body, `"changed":["home-desktop-light.png"]`) {
		t.Fatalf("got %s", body)
	}
	snap := snapshot.List(s.Project)[0]
	if rec := get(t, s, "/snapshots/"+snap+"/home-desktop-light.png"); rec.Code != 200 || rec.Body.String() != "v1" {
		t.Errorf("the earlier screenshot should be served: %d", rec.Code)
	}
	for _, bad := range []string{"/snapshots/nope/home-desktop-light.png", "/snapshots/" + snap + "/audit.json"} {
		if rec := get(t, s, bad); rec.Code == 200 {
			t.Errorf("%s must not be served", bad)
		}
	}
}
