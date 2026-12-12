package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

func project(t *testing.T, screens int) (string, *claims.Store) {
	t.Helper()
	p := t.TempDir()
	dir, err := datadir.Ensure(p)
	if err != nil {
		t.Fatal(err)
	}
	if screens > 0 {
		_ = os.MkdirAll(filepath.Join(dir, "screens"), 0o755)
		for i := 0; i < screens; i++ {
			_ = os.WriteFile(filepath.Join(dir, "screens", "home-desktop-light.png"+string(rune('a'+i))+".png"), []byte("x"), 0o644)
		}
	}
	cs, _ := claims.Open(p)
	return p, cs
}

func add(t *testing.T, cs *claims.Store, c claims.Claim) claims.Claim {
	t.Helper()
	c.Kind = "users"
	got, err := cs.Add(c)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func st(s string) *string { return &s }

func TestAnEmptyProjectStartsWithCapture(t *testing.T) {
	r := Compute(t.TempDir())
	if r.Stage != Capture || !r.ClaudeNext || r.Screens != 0 {
		t.Errorf("%+v", r)
	}
}

func TestScreenshotsButNoReadingMeansRead(t *testing.T) {
	p, _ := project(t, 3)
	if r := Compute(p); r.Stage != Read || !r.ClaudeNext || r.Screens != 3 {
		t.Errorf("%+v", r)
	}
}

func TestUncheckedPointsWaitForTheUser(t *testing.T) {
	p, cs := project(t, 1)
	add(t, cs, claims.Claim{Text: "a"})
	add(t, cs, claims.Claim{Question: "Who else?"})
	r := Compute(p)
	if r.Stage != Review || r.ClaudeNext || r.Unreviewed != 2 || r.OpenQuestions != 1 || !strings.Contains(r.Next, "2 points") {
		t.Errorf("%+v", r)
	}
}

func TestWrongOrUnsureMeansRework(t *testing.T) {
	p, cs := project(t, 1)
	a := add(t, cs, claims.Claim{Text: "a"})
	b := add(t, cs, claims.Claim{Text: "b"})
	add(t, cs, claims.Claim{Text: "c"})
	_, _ = cs.Update(a.ID, claims.Patch{Status: st("wrong")})
	_, _ = cs.Update(b.ID, claims.Patch{Status: st("unsure")})
	r := Compute(p)
	if r.Stage != Rework || !r.ClaudeNext || r.Wrong != 1 || r.Unsure != 1 || !strings.Contains(r.Next, "2 points") {
		t.Errorf("%+v", r)
	}
}

func TestReworkWinsOverReviewSoTheUserIsNotAskedTwice(t *testing.T) {
	p, cs := project(t, 1)
	a := add(t, cs, claims.Claim{Text: "a"})
	add(t, cs, claims.Claim{Text: "unchecked"})
	_, _ = cs.Update(a.ID, claims.Patch{Status: st("unsure")})
	if r := Compute(p); r.Stage != Rework {
		t.Errorf("stage = %s, want rework first", r.Stage)
	}
}

func TestEverythingConfirmedIsDoneForNow(t *testing.T) {
	p, cs := project(t, 1)
	a := add(t, cs, claims.Claim{Text: "a"})
	b := add(t, cs, claims.Claim{Text: "b"})
	_, _ = cs.Update(a.ID, claims.Patch{Status: st("kept")})
	_, _ = cs.Update(b.ID, claims.Patch{Text: st("b edited"), Status: st("edited")})
	r := Compute(p)
	if r.Stage != Confirmed || r.ClaudeNext || r.Confirmed != 2 || !strings.Contains(r.Next, "/fitting-room:apply") {
		t.Errorf("%+v", r)
	}
}

func TestAnAnsweredQuestionIsNoLongerOpen(t *testing.T) {
	p, cs := project(t, 1)
	q := add(t, cs, claims.Claim{Question: "Who else?"})
	_, _ = cs.Update(q.ID, claims.Patch{Answer: st("A grandmother")})
	r := Compute(p)
	if r.OpenQuestions != 0 || r.Confirmed != 1 || r.Stage != Confirmed {
		t.Errorf("%+v", r)
	}
}

func TestSkippedScreensAreCounted(t *testing.T) {
	p, _ := project(t, 1)
	_ = os.WriteFile(filepath.Join(datadir.Path(p), "flows.json"),
		[]byte(`{"screens":[{"name":"a","ok":true},{"name":"b","ok":false},{"name":"c","ok":false}]}`), 0o644)
	if r := Compute(p); r.Skipped != 2 {
		t.Errorf("skipped = %d, want 2", r.Skipped)
	}
}

func TestSingularWording(t *testing.T) {
	p, cs := project(t, 1)
	add(t, cs, claims.Claim{Text: "only one"})
	if r := Compute(p); !strings.Contains(r.Next, "1 point in") {
		t.Errorf("next = %q", r.Next)
	}
}

func TestQueuedFixesAreClaudesNextStep(t *testing.T) {
	p, cs := project(t, 1)
	add(t, cs, claims.Claim{Text: "Two parents", Confidence: "high", Status: "kept"})
	f, err := cs.Add(claims.Claim{Kind: "fix", Text: "A button is too small", Confidence: "high"})
	if err != nil {
		t.Fatal(err)
	}
	if r := Compute(p); r.Stage == Fix || r.OpenFixes != 1 {
		t.Fatalf("an open fix is not queued yet: %+v", r)
	}
	_, _ = cs.Update(f.ID, claims.Patch{Status: st("queued")})
	r := Compute(p)
	if r.Stage != Fix || !r.ClaudeNext || r.QueuedFixes != 1 {
		t.Fatalf("a queued fix should be Claude's step: %+v", r)
	}
}

func TestOpenBranchWaitsForTheUser(t *testing.T) {
	d := t.TempDir()
	if _, err := datadir.Ensure(d); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(datadir.Path(d), "apply.json"), []byte(`{"branch":"fitting-room/warm-paper","base":"main"}`), 0o644)
	r := Compute(d)
	if r.Stage != Applied || r.ClaudeNext || !strings.Contains(r.Next, "fitting-room/warm-paper") {
		t.Fatalf("got %+v", r)
	}
}
