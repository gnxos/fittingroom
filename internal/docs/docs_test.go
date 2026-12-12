package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/claims"
)

func TestBuildStatesOnlyConfirmedPointsAsFact(t *testing.T) {
	p := t.TempDir()
	cs, _ := claims.Open(p)
	add := func(c claims.Claim) {
		if _, err := cs.Add(c); err != nil {
			t.Fatal(err)
		}
	}
	add(claims.Claim{Kind: "users", Text: "Two parents", Confidence: "high", Status: "kept"})
	add(claims.Claim{Kind: "users", Text: "Maybe a nanny", Confidence: "low"})
	add(claims.Claim{Kind: "fix", Text: "Buttons too small", Status: "fixed"})
	add(claims.Claim{Kind: "design", Text: "Too busy", Confidence: "low", Status: "struck"})
	out := Build(p)
	at := func(h string) string { i := strings.Index(out, "## "+h); return out[i:] }
	if !strings.Contains(at("Who uses the app"), "Two parents") || strings.Contains(out, "Maybe a nanny") {
		t.Errorf("only confirmed users belong:\n%s", out)
	}
	if !strings.Contains(at("Faults found and fixed"), "Buttons too small") || !strings.Contains(at("Struck off"), "Too busy") {
		t.Errorf("fixed and struck points are missing:\n%s", out)
	}
}

func TestWriteDefaultsInsideTheDataFolderAndProtectsUserFiles(t *testing.T) {
	p := t.TempDir()
	path, err := Write(p, "", false)
	if err != nil || !strings.HasSuffix(path, filepath.Join(".fitting-room", "DESIGN.md")) {
		t.Fatalf("%q %v", path, err)
	}
	if _, err := Write(p, "../elsewhere.md", false); err == nil {
		t.Fatal("a path outside the project must be refused")
	}
	mine := filepath.Join(p, "docs", "DESIGN.md")
	os.MkdirAll(filepath.Dir(mine), 0o755)
	os.WriteFile(mine, []byte("my own"), 0o644)
	if _, err := Write(p, "docs/DESIGN.md", false); err == nil {
		t.Fatal("must not overwrite the user's file")
	}
	if got, _ := os.ReadFile(mine); string(got) != "my own" {
		t.Fatalf("file changed: %s", got)
	}
	if _, err := Write(p, "docs/DESIGN.md", true); err != nil {
		t.Fatal(err)
	}
	if _, err := Write(p, "docs/NEW.md", false); err != nil {
		t.Fatal(err)
	}
}
