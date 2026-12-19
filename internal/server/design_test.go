package server

import (
	"net/http"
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

func TestTunedLookIsSavedAndListedAndBadValuesRefused(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	good := `{"name":"look-mine","tokens":{"bg":"#ffffff","surface":"#f7f7f8","text":"#111111","muted":"#555555","line":"#dddddd","accent":"#1f4fd8","on-accent":"#ffffff","radius":"6px","border":"1px","font-display":"Georgia, serif","font-body":"system-ui, sans-serif"}}`
	if rec := post(t, s, "/api/design/look", good, "nope"); rec.Code != http.StatusForbidden {
		t.Fatalf("saving needs the token, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/design/look", good, testToken); rec.Code != http.StatusOK {
		t.Fatalf("a plain look must save, got %d %s", rec.Code, rec.Body)
	}
	if b := get(t, s, "/api/design").Body.String(); !strings.Contains(b, `"look-mine"`) {
		t.Fatalf("the look must be listed:\n%s", b)
	}
	bad := strings.Replace(good, "#ffffff\",\"surface", "red;}body{display:none\",\"surface", 1)
	if rec := post(t, s, "/api/design/look", bad, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("CSS smuggled into a colour must be refused, got %d", rec.Code)
	}
}

func TestDesignInfoHasAnEmptyLooksListNotNull(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	if b := get(t, s, "/api/design").Body.String(); !strings.Contains(b, `"looks":[]`) {
		t.Fatalf("the page counts the looks, so an empty list must not be null:\n%s", b)
	}
}
