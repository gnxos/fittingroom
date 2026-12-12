package design

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/datadir"
)

func TestEverySystemHasAllTokens(t *testing.T) {
	want := []string{"bg", "surface", "text", "muted", "line", "accent", "on-accent", "radius", "border", "font-display", "font-body"}
	for _, s := range Systems {
		for _, k := range want {
			if s.Tokens[k] == "" {
				t.Errorf("%s has no %s", s.Name, k)
			}
		}
	}
	if len(Systems) != 3 {
		t.Errorf("expected 3 systems, got %d", len(Systems))
	}
}

func TestRootUsesTheAppsOwnVariablesAndSkipsUnmapped(t *testing.T) {
	s, _ := Get("quiet-ink")
	css := Root(s, Map{"bg": "--background", "accent": "--brand"})
	if !strings.Contains(css, "--background: #ffffff;") || !strings.Contains(css, "--brand: #1f4fd8;") {
		t.Fatalf("mapped tokens missing:\n%s", css)
	}
	if strings.Contains(css, "radius") || strings.Contains(css, "#16181d") {
		t.Fatalf("unmapped tokens must be left out:\n%s", css)
	}
}

func TestPreviewWorksWithoutAMap(t *testing.T) {
	s, _ := Get("warm-paper")
	if css := Preview(s, nil); !strings.Contains(css, "background:#faf5ec") || !strings.Contains(css, "Fraunces") {
		t.Fatalf("a preview with no map should still set the page's look:\n%s", css)
	}
}

func TestUnknownSystemListsTheChoices(t *testing.T) {
	if _, err := Get("neon"); err == nil || !strings.Contains(err.Error(), "bold-blocks") {
		t.Fatalf("want a helpful error, got %v", err)
	}
}

func TestChooseRecordsAndReadsBack(t *testing.T) {
	p := t.TempDir()
	if _, ok := Chosen(p); ok {
		t.Fatal("nothing chosen yet")
	}
	if _, err := Choose(p, "neon"); err == nil {
		t.Fatal("an unknown system must not be recorded")
	}
	if _, err := Choose(p, "bold-blocks"); err != nil {
		t.Fatal(err)
	}
	if c, ok := Chosen(p); !ok || c.System != "bold-blocks" {
		t.Fatalf("got %+v %v", c, ok)
	}
}

func TestLoadMapMissingBadAndGood(t *testing.T) {
	p := t.TempDir()
	if m, err := LoadMap(p); m != nil || err != nil {
		t.Fatalf("missing map should be nil, nil: %v %v", m, err)
	}
	dir, _ := datadir.Ensure(p)
	f := filepath.Join(dir, "tokenmap.json")
	os.WriteFile(f, []byte("{nope"), 0o644)
	if _, err := LoadMap(p); err == nil {
		t.Fatal("bad JSON should be an error")
	}
	os.WriteFile(f, []byte(`{"bg":"--bg"}`), 0o644)
	if m, _ := LoadMap(p); m["bg"] != "--bg" {
		t.Fatalf("got %v", m)
	}
}
