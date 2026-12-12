package server

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/apply"
	"github.com/gnxos/fittingroom/internal/jobs"
)

func TestAppliedShowsTheBranchAndItsDiff(t *testing.T) {
	d := t.TempDir()
	run := func(args ...string) {
		if out, err := exec.Command("git", append([]string{"-C", d, "-c", "user.email=t@t.test", "-c", "user.name=t"}, args...)...).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	}
	run("init", "-b", "main")
	os.WriteFile(filepath.Join(d, "a.css"), []byte("a{}\n"), 0o644)
	run("add", ".")
	run("commit", "-m", "first")
	s := &Server{Project: d, Version: "test", port: 8787}
	if body := get(t, s, "/api/applied").Body.String(); !strings.Contains(body, `"open":false`) {
		t.Fatalf("want closed, got %s", body)
	}
	if _, err := apply.Start(d, "warm-paper"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(d, "a.css"), []byte("a{color:blue}\n"), 0o644)
	run("commit", "-am", "blue")
	body := get(t, s, "/api/applied").Body.String()
	for _, want := range []string{`"open":true`, `fitting-room/warm-paper`, `+a{color:blue}`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
}

func gitRepoOnBranch(t *testing.T) (*Server, string) {
	t.Helper()
	d := t.TempDir()
	run := func(args ...string) {
		if out, err := exec.Command("git", append([]string{"-C", d, "-c", "user.email=t@t.test", "-c", "user.name=t"}, args...)...).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	}
	run("init", "-b", "main")
	os.WriteFile(filepath.Join(d, "a.css"), []byte("a{}\n"), 0o644)
	run("add", ".")
	run("commit", "-m", "first")
	if _, err := apply.Start(d, "look"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(d, "a.css"), []byte("a{color:blue}\n"), 0o644)
	run("commit", "-am", "blue")
	return &Server{Project: d, Version: "test", port: 8787, token: testToken}, d
}

func TestMergeAndUndoNeedTheTokenAndWork(t *testing.T) {
	s, d := gitRepoOnBranch(t)
	if rec := post(t, s, "/api/applied/merge", `{}`, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("merge needs the token, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/applied/merge", `{}`, testToken); rec.Code != 200 {
		t.Fatalf("merge: %d %s", rec.Code, rec.Body)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "a.css")); string(b) != "a{color:blue}\n" {
		t.Fatalf("main must have the change: %q", b)
	}
	if body := get(t, s, "/api/applied").Body.String(); !strings.Contains(body, `"open":false`) {
		t.Fatalf("the change must be closed: %s", body)
	}
	if rec := post(t, s, "/api/applied/undo", `{}`, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("undo with nothing open must say so, got %d", rec.Code)
	}
}

func TestUndoRestoresTheProject(t *testing.T) {
	s, d := gitRepoOnBranch(t)
	if rec := post(t, s, "/api/applied/undo", `{}`, testToken); rec.Code != 200 {
		t.Fatalf("undo: %d %s", rec.Code, rec.Body)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "a.css")); string(b) != "a{}\n" {
		t.Fatalf("the project must be as it was: %q", b)
	}
}

func TestMergeIsRefusedWhileClaudeWorks(t *testing.T) {
	t.Setenv("FAKE_MODE", "sleep")
	s, _ := gitRepoOnBranch(t)
	s.Jobs = &jobs.Runner{Project: s.Project, Claude: fakeClaude(t)}
	if rec := post(t, s, "/api/jobs", `{"kind":"recheck"}`, testToken); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	if rec := post(t, s, "/api/applied/merge", `{}`, testToken); rec.Code != http.StatusConflict {
		t.Fatalf("merge while a job runs must be refused, got %d", rec.Code)
	}
	s.Jobs.Cancel(s.Jobs.Current().ID)
}
