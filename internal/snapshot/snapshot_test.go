package snapshot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gnxos/fittingroom/internal/datadir"
)

func shots(t *testing.T, p string, files map[string]string) {
	t.Helper()
	dir, _ := datadir.Ensure(p)
	s := filepath.Join(dir, "screens")
	os.RemoveAll(s)
	os.MkdirAll(s, 0o755)
	for n, c := range files {
		if err := os.WriteFile(filepath.Join(s, n), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNoScreensMeansNoSnapshot(t *testing.T) {
	p := t.TempDir()
	if n, err := Take(p); n != "" || err != nil {
		t.Fatalf("got %q %v", n, err)
	}
	if d := Changed(p); d.Snapshot != "" || !d.Same() {
		t.Fatalf("nothing to compare: %+v", d)
	}
}

func TestChangedFindsChangedNewAndRemovedScreens(t *testing.T) {
	p := t.TempDir()
	shots(t, p, map[string]string{"a.png": "1", "b.png": "1", "c.png": "1"})
	name, err := Take(p)
	if err != nil || name == "" {
		t.Fatalf("first snapshot: %q %v", name, err)
	}
	if again, _ := Take(p); again != "" {
		t.Fatal("an unchanged capture must not make a second snapshot")
	}
	shots(t, p, map[string]string{"a.png": "1", "b.png": "2", "d.png": "1"})
	d := Changed(p)
	if len(d.Changed) != 1 || d.Changed[0] != "b.png" || len(d.New) != 1 || d.New[0] != "d.png" || len(d.Removed) != 1 || d.Removed[0] != "c.png" {
		t.Fatalf("wrong diff: %+v", d)
	}
}

func TestOnlyTheLastFiveAreKept(t *testing.T) {
	defer func(k int) { Keep = k }(Keep)
	Keep = 5
	p := t.TempDir()
	for i := 0; i < 7; i++ {
		shots(t, p, map[string]string{"a.png": string(rune('a' + i))})
		if _, err := Take(p); err != nil {
			t.Fatal(err)
		}
		time.Sleep(1100 * time.Millisecond) // names are per second
	}
	if got := List(p); len(got) != Keep {
		t.Fatalf("kept %d, want %d: %v", len(got), Keep, got)
	}
}

func TestLabelReadsLikeWords(t *testing.T) {
	if got := Label("20261212-140301-abc123"); got != "2026-12-12 14:03, commit abc123" {
		t.Fatal(got)
	}
	if got := Label("20261212-140301"); got != "2026-12-12 14:03" {
		t.Fatal(got)
	}
}

func TestHistoryHasOneEntryPerRealChangeAndEndsWithNow(t *testing.T) {
	p := t.TempDir()
	shots(t, p, map[string]string{"a.png": "v1", "b.png": "same"})
	Take(p)
	time.Sleep(1100 * time.Millisecond)
	shots(t, p, map[string]string{"a.png": "v1", "b.png": "same2"}) // a is unchanged, b changed
	Take(p)
	time.Sleep(1100 * time.Millisecond)
	shots(t, p, map[string]string{"a.png": "v2", "b.png": "same2"})
	if got := History(p, "a.png"); len(got) != 2 || got[0].Snapshot == "" || !got[1].Now || got[0].Now {
		t.Fatalf("a: %+v", got)
	}
	if got := History(p, "b.png"); len(got) != 2 || !got[1].Now || got[1].Snapshot == "" {
		t.Fatalf("b changed once; its latest look is the current one: %+v", got)
	}
}

func TestAScreenThatMovedInTheListIsTheSameScreen(t *testing.T) {
	p := t.TempDir()
	shots(t, p, map[string]string{"flow-05-aside-tab-desktop-light.png": "v1", "flow-06-notes-desktop-light.png": "n1"})
	Take(p)
	time.Sleep(1100 * time.Millisecond)
	// two screens before it were removed, so every number moved up; only the notes screen really changed
	shots(t, p, map[string]string{"flow-03-aside-tab-desktop-light.png": "v1", "flow-04-notes-desktop-light.png": "n2"})
	d := Changed(p)
	if len(d.New) != 0 || len(d.Removed) != 0 || len(d.Changed) != 1 || d.Changed[0] != "flow-04-notes-desktop-light.png" {
		t.Fatalf("renumbering must not count as new and gone: %+v", d)
	}
	h := History(p, "flow-03-aside-tab-desktop-light.png")
	if len(h) != 1 || !h[0].Now {
		t.Fatalf("an unchanged, renumbered screen has one look: %+v", h)
	}
	h = History(p, "flow-04-notes-desktop-light.png")
	if len(h) != 2 || h[0].File != "flow-06-notes-desktop-light.png" || h[1].File != "flow-04-notes-desktop-light.png" {
		t.Fatalf("history follows the screen across renumbering: %+v", h)
	}
}
