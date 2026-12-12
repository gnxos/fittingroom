package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/design"
)

func TestDesignInfoListsSystemsPreviewsAndChoice(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	dir := filepath.Join(design.PreviewDir(s.Project, "quiet-ink"), "screens")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "home-desktop-light.png"), []byte("png"), 0o644)
	if _, err := design.Choose(s.Project, "quiet-ink"); err != nil {
		t.Fatal(err)
	}
	body := get(t, s, "/api/design").Body.String()
	for _, want := range []string{`"warm-paper"`, `"bold-blocks"`, `"chosen":"quiet-ink"`, `"quiet-ink":["home-desktop-light.png"]`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
	if rec := get(t, s, "/previews/quiet-ink/home-desktop-light.png"); rec.Code != 200 || rec.Body.String() != "png" {
		t.Errorf("preview image not served: %d", rec.Code)
	}
	for _, bad := range []string{"/previews/..%2Fclaims/home-desktop-light.png", "/previews/neon/home-desktop-light.png", "/previews/quiet-ink/audit.json"} {
		if rec := get(t, s, bad); rec.Code == 200 {
			t.Errorf("%s must not be served", bad)
		}
	}
}
