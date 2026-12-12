package fresh

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func put(t *testing.T, p, body string, at time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}
}

func TestNoCaptureMeansNothingToCompare(t *testing.T) {
	if r := Check(t.TempDir()); r.Changed || r.CapturedAt != 0 {
		t.Fatalf("no capture yet: %+v", r)
	}
}

func TestEditsAfterTheCaptureAreSeenAndGeneratedFoldersAreNot(t *testing.T) {
	d := t.TempDir()
	base := time.Now().Add(-time.Hour)
	put(t, filepath.Join(d, ".fitting-room", "audit.json"), "{}", base)
	put(t, filepath.Join(d, "web", "app.css"), "old", base.Add(-time.Hour))
	if r := Check(d); r.Changed {
		t.Fatalf("an old file is not a change: %+v", r)
	}
	put(t, filepath.Join(d, "web", "app.css"), "edited", base.Add(10*time.Minute))
	put(t, filepath.Join(d, "web", "index.html"), "edited", base.Add(20*time.Minute))
	put(t, filepath.Join(d, "node_modules", "lib", "x.js"), "x", base.Add(30*time.Minute))
	put(t, filepath.Join(d, "dist", "bundle.js"), "x", base.Add(30*time.Minute))
	put(t, filepath.Join(d, ".git", "index"), "x", base.Add(30*time.Minute))
	r := Check(d)
	if !r.Changed || r.Total != 2 || len(r.Files) != 2 || r.Files[0] != filepath.Join("web", "index.html") {
		t.Fatalf("two app files changed, newest first; generated folders ignored: %+v", r)
	}
}

func TestChangesRightAfterTheCaptureAreIgnored(t *testing.T) {
	d := t.TempDir()
	base := time.Now().Add(-time.Hour)
	put(t, filepath.Join(d, ".fitting-room", "audit.json"), "{}", base)
	put(t, filepath.Join(d, "a.css"), "x", base.Add(time.Second))
	if r := Check(d); r.Changed {
		t.Fatalf("the capture's own moment is not a change: %+v", r)
	}
}
