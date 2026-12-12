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
