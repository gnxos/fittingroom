package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAFlowReviewOlderThanTheCaptureIsMarkedOld(t *testing.T) {
	s := &Server{Project: t.TempDir()}
	d := filepath.Join(s.Project, ".fitting-room")
	os.MkdirAll(filepath.Join(d, "features"), 0o755)
	old, now := time.Now().Add(-2*time.Hour), time.Now().Add(-time.Hour)
	for name, at := range map[string]time.Time{"features/a.md": old, "audit.json": now, "features/b.md": time.Now()} {
		p := filepath.Join(d, filepath.FromSlash(name))
		os.WriteFile(p, []byte("# x"), 0o644)
		os.Chtimes(p, at, at)
	}
	f := s.listFeatures()
	if len(f) != 2 || !f[0].Old || f[1].Old || f[0].Date == "" {
		t.Fatalf("%+v", f)
	}
}
