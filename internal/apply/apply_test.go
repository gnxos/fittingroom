package apply

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repo(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	for _, a := range [][]string{{"init", "-b", "main"}, {"config", "user.email", "t@t.test"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", d}, a...)...).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	}
	_ = os.WriteFile(filepath.Join(d, "a.css"), []byte("a{color:red}\n"), 0o644)
	git(d, "add", ".")
	if out, err := git(d, "commit", "-m", "first"); err != nil {
		t.Fatal(out)
	}
	return d
}

func TestStartDiffUndo(t *testing.T) {
	d := repo(t)
	r, err := Start(d, "Warm Paper!")
	if err != nil || r.Branch != "fitting-room/warm-paper" || r.Base != "main" {
		t.Fatalf("start: %v %+v", err, r)
	}
	if _, err := Start(d, "again"); err == nil {
		t.Fatal("a second open change must be refused")
	}
	_ = os.WriteFile(filepath.Join(d, "a.css"), []byte("a{color:blue}\n"), 0o644)
	git(d, "commit", "-am", "blue")
	diff, err := Diff(d)
	if err != nil || !strings.Contains(diff, "+a{color:blue}") {
		t.Fatalf("diff: %v %q", err, diff)
	}
	if _, err := Undo(d); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "a.css")); string(b) != "a{color:red}\n" {
		t.Fatalf("undo left %q", b)
	}
	if out, _ := git(d, "branch", "--list", "fitting-room/*"); out != "" {
		t.Fatalf("branch not deleted: %q", out)
	}
	if _, ok := Load(d); ok {
		t.Fatal("record not cleared")
	}
}

func TestStartRefusesDirtyTree(t *testing.T) {
	d := repo(t)
	_ = os.WriteFile(filepath.Join(d, "a.css"), []byte("changed\n"), 0o644)
	if _, err := Start(d, "x"); err == nil || !strings.Contains(err.Error(), "uncommitted") {
		t.Fatalf("want refusal, got %v", err)
	}
}

func TestUndoRefusesForeignBranch(t *testing.T) {
	d := repo(t)
	_ = os.MkdirAll(filepath.Dir(file(d)), 0o755)
	_ = os.WriteFile(file(d), []byte(`{"branch":"main","base":"main"}`), 0o644)
	if _, err := Undo(d); err == nil || !strings.Contains(err.Error(), "not a Fitting Room branch") {
		t.Fatalf("want refusal, got %v", err)
	}
}

func TestContinueStaysOnTheOpenBranch(t *testing.T) {
	d := repo(t)
	if _, err := Continue(d); err == nil {
		t.Fatal("continue with nothing open must say so")
	}
	r, _ := Start(d, "look")
	git(d, "switch", "main")
	got, err := Continue(d)
	if err != nil || got.Branch != r.Branch {
		t.Fatalf("continue: %v %+v", err, got)
	}
	if cur, _ := git(d, "rev-parse", "--abbrev-ref", "HEAD"); cur != r.Branch {
		t.Fatalf("must be back on %s, on %s", r.Branch, cur)
	}
}

func TestMergeKeepsTheChangesAndClosesIt(t *testing.T) {
	d := repo(t)
	Start(d, "look")
	os.WriteFile(filepath.Join(d, "a.css"), []byte("a{color:green}\n"), 0o644)
	git(d, "commit", "-am", "green")
	if _, err := Merge(d); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "a.css")); string(b) != "a{color:green}\n" {
		t.Fatalf("main must have the change: %q", b)
	}
	if cur, _ := git(d, "rev-parse", "--abbrev-ref", "HEAD"); cur != "main" {
		t.Fatalf("must end on main, on %s", cur)
	}
	if _, ok := Load(d); ok {
		t.Error("the change must be closed")
	}
	if out, _ := git(d, "branch", "--list", "fitting-room/*"); out != "" {
		t.Errorf("a merged branch must be deleted: %q", out)
	}
}

func TestMergeConflictChangesNothing(t *testing.T) {
	d := repo(t)
	Start(d, "look")
	os.WriteFile(filepath.Join(d, "a.css"), []byte("a{color:green}\n"), 0o644)
	git(d, "commit", "-am", "green on the branch")
	git(d, "switch", "main")
	os.WriteFile(filepath.Join(d, "a.css"), []byte("a{color:purple}\n"), 0o644)
	git(d, "commit", "-am", "purple on main")
	git(d, "switch", "fitting-room/look")
	if _, err := Merge(d); err == nil || !strings.Contains(err.Error(), "conflict") {
		t.Fatalf("a conflict must be reported, got %v", err)
	}
	if _, ok := Load(d); !ok {
		t.Error("a failed merge must leave the change open")
	}
	if cur, _ := git(d, "rev-parse", "--abbrev-ref", "HEAD"); cur != "fitting-room/look" {
		t.Errorf("must stay on the change branch, on %s", cur)
	}
	if out, _ := git(d, "status", "--porcelain"); strings.Contains(out, "UU") {
		t.Errorf("the merge must be aborted: %s", out)
	}
}

func TestMergeRefusesDirtyTree(t *testing.T) {
	d := repo(t)
	Start(d, "look")
	os.WriteFile(filepath.Join(d, "a.css"), []byte("dirty\n"), 0o644)
	if _, err := Merge(d); err == nil || !strings.Contains(err.Error(), "uncommitted") {
		t.Fatalf("want a refusal, got %v", err)
	}
}
