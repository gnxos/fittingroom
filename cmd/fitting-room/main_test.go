package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gnxos/fittingroom/internal/datadir"
)

func TestAsideFilesFlagBeatsTheProjectFileBeatsTheBuiltIn(t *testing.T) {
	p := t.TempDir()
	if a, k := asideFiles(p, "", ""); a != defaultAllow || k != defaultAsk {
		t.Fatalf("no settings: built-in lists, got %q %q", a, k)
	}
	d := datadir.Path(p)
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "aside.json"), []byte(`{"allow":["**/*.go","**/*.md"],"ask":[]}`), 0o644)
	if a, k := asideFiles(p, "", ""); a != "**/*.go,**/*.md" || k != "" {
		t.Fatalf("a backend tool's file: %q %q", a, k)
	}
	if a, _ := asideFiles(p, "**/*.css", ""); a != "**/*.css" {
		t.Fatalf("the flag wins: %q", a)
	}
}

func TestReviewIsOnUnlessTheProjectTurnsItOff(t *testing.T) {
	p := t.TempDir()
	if r := readAsideSettings(p); r.Review != nil {
		t.Fatal("unset means the default, which is on")
	}
	d := datadir.Path(p)
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "aside.json"), []byte(`{"review":false,"check":"go test ./...","skills":["x.md"]}`), 0o644)
	if r := readAsideSettings(p); r.Review == nil || *r.Review || r.Check != "go test ./..." || len(r.Skills) != 1 {
		t.Fatalf("%+v", r)
	}
}
