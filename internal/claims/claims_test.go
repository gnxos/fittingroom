package claims

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/datadir"
	"os"
	"path/filepath"
)

func str(s string) *string { return &s }

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAddAppliesDefaultsAndRejectsBadInput(t *testing.T) {
	s := newStore(t)
	c, err := s.Add(Claim{Kind: "users", Text: "Two parents share one log", Evidence: "tags Sou and Teja"})
	if err != nil || c.ID == "" || c.Status != "unreviewed" || c.Confidence != "medium" || c.At == 0 {
		t.Fatalf("got %+v, %v", c, err)
	}
	bad := map[string]Claim{
		"kind":          {Kind: "color", Text: "x"},
		"confidence":    {Kind: "users", Text: "x", Confidence: "certain"},
		"status":        {Kind: "users", Text: "x", Status: "approved"},
		"empty":         {Kind: "users"},
		"too long":      {Kind: "users", Text: strings.Repeat("a", 601)},
		"long question": {Kind: "users", Question: strings.Repeat("a", 401)},
	}
	for name, b := range bad {
		if _, err := s.Add(b); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if len(s.List()) != 1 {
		t.Errorf("rejected claims must not be stored, have %d", len(s.List()))
	}
}

func TestListGroupsUsersBeforeDesign(t *testing.T) {
	s := newStore(t)
	_, _ = s.Add(Claim{Kind: "design", Text: "d1"})
	_, _ = s.Add(Claim{Kind: "users", Text: "u1"})
	_, _ = s.Add(Claim{Kind: "design", Text: "d2"})
	var got []string
	for _, c := range s.List() {
		got = append(got, c.Text)
	}
	if strings.Join(got, ",") != "u1,d1,d2" {
		t.Errorf("order = %v", got)
	}
}

func TestEditingKeepsTheOriginalWordingOnce(t *testing.T) {
	s := newStore(t)
	c, _ := s.Add(Claim{Kind: "users", Text: "Claude's guess"})
	c, err := s.Update(c.ID, Patch{Text: str("User's correction"), Status: str("edited")})
	if err != nil || c.Text != "User's correction" || c.Original != "Claude's guess" || !c.Confirmed() {
		t.Fatalf("got %+v, %v", c, err)
	}
	c, _ = s.Update(c.ID, Patch{Text: str("Second edit")})
	if c.Original != "Claude's guess" {
		t.Errorf("the original must stay Claude's first wording, got %q", c.Original)
	}
}

func TestAnsweringAQuestion(t *testing.T) {
	s := newStore(t)
	q, _ := s.Add(Claim{Kind: "users", Question: "Who else uses it?", Confidence: "low"})
	q, err := s.Update(q.ID, Patch{Answer: str("A grandmother on Fridays")})
	if err != nil || q.Text != "A grandmother on Fridays" || q.Status != "kept" || q.Confidence != "high" {
		t.Fatalf("an answer to an open question becomes a kept claim: %+v, %v", q, err)
	}
	g, _ := s.Add(Claim{Kind: "users", Text: "Only the two parents", Question: "Anyone else?"})
	g, _ = s.Update(g.ID, Patch{Answer: str("A grandmother too")})
	if g.Status != "unsure" || g.Text != "Only the two parents" {
		t.Errorf("an answer that contradicts a guess leaves it unsure for rework: %+v", g)
	}
}

func TestUpdateValidatesAndReportsUnknownIDs(t *testing.T) {
	s := newStore(t)
	c, _ := s.Add(Claim{Kind: "users", Text: "x"})
	if _, err := s.Update(c.ID, Patch{Status: str("approved")}); err == nil {
		t.Error("a bad status must be rejected")
	}
	if got := s.List()[0]; got.Status != "unreviewed" {
		t.Errorf("a rejected update must not change the claim: %+v", got)
	}
	if _, err := s.Update("nope", Patch{Status: str("kept")}); err == nil {
		t.Error("an unknown id must be an error")
	}
}

func TestRemoveAndPersistence(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	a, _ := s.Add(Claim{Kind: "users", Text: "a"})
	_, _ = s.Add(Claim{Kind: "users", Text: "b"})
	if err := s.Remove(a.ID); err != nil {
		t.Fatal(err)
	}
	again, _ := Open(dir)
	if l := again.List(); len(l) != 1 || l[0].Text != "b" {
		t.Errorf("a new store must read what was saved: %+v", l)
	}
	if err := again.Remove(a.ID); err == nil {
		t.Error("removing twice must be an error")
	}
}

func TestConfirmedClaimRemembersTheCommit(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("commit", "-q", "--allow-empty", "-m", "one")
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := st.Add(Claim{Kind: "users", Text: "Two parents", Confidence: "high"})
	if c.Commit != "" {
		t.Fatalf("an unchecked claim has no commit, got %q", c.Commit)
	}
	kept := "kept"
	c, _ = st.Update(c.ID, Patch{Status: &kept})
	first := c.Commit
	if first == "" || first != Head(dir) {
		t.Fatalf("kept claim should carry HEAD %q, got %q", Head(dir), first)
	}
	git("commit", "-q", "--allow-empty", "-m", "two")
	if c, _ = st.Update(c.ID, Patch{Status: &kept}); c.Commit == first {
		t.Fatal("confirming again should move the claim to the new commit")
	}
	wrong := "wrong"
	if c, _ = st.Update(c.ID, Patch{Status: &wrong}); c.Commit != "" {
		t.Fatalf("a rejected claim has no commit, got %q", c.Commit)
	}
}

func TestFixStatusesAndStrikeOff(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f, err := st.Add(Claim{Kind: "fix", Text: "A button is too small"})
	if err != nil || f.Status != "open" {
		t.Fatalf("a new fix starts open: %+v %v", f, err)
	}
	for _, s := range []string{"queued", "fixed", "open"} {
		s := s
		if _, err := st.Update(f.ID, Patch{Status: &s}); err != nil {
			t.Errorf("status %s should be allowed: %v", s, err)
		}
	}
	u, _ := st.Add(Claim{Kind: "users", Text: "Only the two parents log", Confidence: "low"})
	struck := "struck"
	got, err := st.Update(u.ID, Patch{Status: &struck})
	if err != nil || got.Status != "struck" || got.Confirmed() {
		t.Fatalf("a struck point stays on record but is not a fact: %+v %v", got, err)
	}
	if len(st.List()) != 2 {
		t.Fatal("striking off must not delete the point")
	}
}

func TestHeadIsTheLatestCaptureOnceThereIsOne(t *testing.T) {
	p := t.TempDir()
	dir, _ := datadir.Ensure(p)
	for _, n := range []string{"20261215-100000-abc", "20261215-120000-def"} {
		os.MkdirAll(filepath.Join(dir, "snapshots", n), 0o755)
	}
	if got := Head(p); got != "20261215-120000-def" {
		t.Fatalf("a point is checked against the latest capture, not the git commit: %q", got)
	}
}

func TestTheSameOpenSuggestionIsNotAddedTwice(t *testing.T) {
	s := newStore(t)
	a, _ := s.Add(Claim{Kind: "redesign", Text: "Redesign: x", Evidence: "point: 1"})
	b, _ := s.Add(Claim{Kind: "redesign", Text: "Redesign: x", Evidence: "point: 1"})
	if a.ID != b.ID || len(s.List()) != 1 {
		t.Fatalf("a repeat should return the first: %v %v", a.ID, b.ID)
	}
}

func TestARejectedFaultStaysRejected(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fix := Claim{Kind: "fix", Text: "More than three font families are in use.", Evidence: "measured", Check: "audit:fontFamilies:desktop"}
	a, err := s.Add(fix)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(a.ID); err != nil {
		t.Fatal(err)
	}
	b, err := s.Add(fix)
	if err != nil || b.ID != a.ID || b.Status != "struck" || len(s.List()) != 1 {
		t.Fatalf("it came back: %+v %v", s.List(), err)
	}
}
