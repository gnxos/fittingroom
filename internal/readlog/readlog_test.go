package readlog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gnxos/fittingroom/internal/datadir"
)

func TestOnlyNewOrChangedScreensArePending(t *testing.T) {
	p := t.TempDir()
	dir, _ := datadir.Ensure(p)
	s := filepath.Join(dir, "screens")
	os.MkdirAll(s, 0o755)
	os.WriteFile(filepath.Join(s, "a-desktop-light.png"), []byte("1"), 0o644)
	os.WriteFile(filepath.Join(s, "b-desktop-light.png"), []byte("1"), 0o644)
	if got := Pending(p); len(got) != 2 {
		t.Fatalf("nothing read yet: %v", got)
	}
	if err := Add(p, "a-desktop-light.png", "week grid, sidebar on the left"); err != nil {
		t.Fatal(err)
	}
	if err := Add(p, "../../etc/passwd", "x"); err == nil {
		t.Fatal("a screen that is not in the capture must be refused")
	}
	if got := Pending(p); len(got) != 1 || got[0] != "b-desktop-light.png" {
		t.Fatalf("only b should be pending: %v", got)
	}
	os.WriteFile(filepath.Join(s, "a-desktop-light.png"), []byte("2"), 0o644)
	if got := Pending(p); len(got) != 2 {
		t.Fatalf("a changed, so it is pending again: %v", got)
	}
	_ = Add(p, "a-desktop-light.png", "now with a new header")
	if l := List(p); len(l) != 1 || l[0].Note != "now with a new header" {
		t.Fatalf("a note replaces the earlier one: %v", l)
	}
}

func TestEmptyListsAreNotNull(t *testing.T) {
	d := t.TempDir()
	if List(d) == nil || Pending(d) == nil {
		t.Fatal("empty results must be empty slices so the board gets [] and not null")
	}
}
