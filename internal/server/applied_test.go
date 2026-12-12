package server

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/apply"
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
