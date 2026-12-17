package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gnxos/fittingroom/internal/claims"
)

func TestBriefUsesOnlyWhatWasConfirmed(t *testing.T) {
	p := t.TempDir()
	cs, _ := claims.Open(p)
	add := func(c claims.Claim) {
		if _, err := cs.Add(c); err != nil {
			t.Fatal(err)
		}
	}
	add(claims.Claim{Kind: "users", Text: "Two parents share the log", Confidence: "high", Status: "kept"})
	add(claims.Claim{Kind: "users", Text: "Maybe a nanny logs too", Confidence: "low"})
	add(claims.Claim{Kind: "design", Text: "Warm and calm", Confidence: "high", Status: "edited"})
	add(claims.Claim{Kind: "design", Text: "Too busy", Confidence: "low", Status: "struck"})
	add(claims.Claim{Kind: "redesign", Text: "Make the month view readable", Evidence: "screen: month"})
	add(claims.Claim{Kind: "redesign", Text: "Already redone", Status: "done"})
	add(claims.Claim{Kind: "fix", Text: "A button is too small"})
	b := Brief(p)
	for section, want := range map[string]string{"Who it is for": "Two parents share the log", "How it should feel": "Warm and calm", "What to change": "Make the month view readable (screen: month)", "Faults to fix first": "A button is too small", "Still assumptions": "Maybe a nanny logs too", "Struck off": "Too busy"} {
		i := strings.Index(b, "## "+section)
		if i < 0 || !strings.Contains(b[i:], want) {
			t.Errorf("%q should list %q:\n%s", section, want, b)
		}
	}
	if strings.Contains(b, "Already redone") {
		t.Error("a redesign that is done is not something to change")
	}
}

func TestWriteKeepsAnEditedBriefUnlessForced(t *testing.T) {
	p := t.TempDir()
	path, err := WriteBrief(p, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("my own words"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _ = WriteBrief(p, false)
	if got, _ := os.ReadFile(path); string(got) != "my own words" {
		t.Fatalf("an edited brief was overwritten: %q", got)
	}
	_, _ = WriteBrief(p, true)
	if got, _ := os.ReadFile(path); !strings.Contains(string(got), "# Design brief") {
		t.Fatal("force should write a fresh draft")
	}
	if got := ReadBrief(p); !strings.Contains(got, "# Design brief") {
		t.Fatal("Read should return the saved brief")
	}
}

func TestWriteRedraftsWhenPointsChange(t *testing.T) {
	dir := t.TempDir()
	p, err := WriteBrief(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(p, []byte("my lines"), 0o644)
	points := filepath.Join(filepath.Dir(p), "claims.json")
	os.WriteFile(points, []byte("[]"), 0o644)
	later := time.Now().Add(time.Hour)
	os.Chtimes(points, later, later)
	if _, err := WriteBrief(dir, false); err != nil {
		t.Fatal(err)
	}
	if got := ReadBrief(dir); got == "my lines" {
		t.Fatal("changed points must redraft the brief")
	}
	if old, _ := os.ReadFile(filepath.Join(filepath.Dir(p), "brief.old.md")); string(old) != "my lines" {
		t.Fatalf("the old brief must be kept: %q", old)
	}
}
