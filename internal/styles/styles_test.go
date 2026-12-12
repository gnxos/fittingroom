package styles

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestShelfIsPinned(t *testing.T) {
	all, err := Registry()
	if err != nil || len(all) < 4 {
		t.Fatalf("registry: %v %d", err, len(all))
	}
	starters := 0
	for _, s := range all {
		if !nameRe.MatchString(s.Name) || !shaRe.MatchString(s.SHA) || !strings.HasPrefix(s.Repo, "https://github.com/") || s.Subpath == "" || s.Feel == "" {
			t.Errorf("bad entry %+v", s)
		}
		if s.Starter {
			starters++
		}
	}
	if starters == 0 {
		t.Error("no starter styles")
	}
	if ok, _ := regexp.MatchString(`^[0-9a-f]{40}$`, all[0].SHA); !ok {
		t.Error("sha must be a full commit")
	}
}

func fakeRepo(t *testing.T) (string, string) {
	t.Helper()
	d := t.TempDir()
	run := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", d, "-c", "user.email=t@t.test", "-c", "user.name=t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatal(string(out))
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q", "-b", "main")
	os.MkdirAll(filepath.Join(d, "skills", "pretty"), 0o755)
	os.WriteFile(filepath.Join(d, "skills", "pretty", "SKILL.md"), []byte("---\nname: pretty\n---\nBe pretty.\n"), 0o644)
	os.WriteFile(filepath.Join(d, "skills", "pretty", "notes.md"), []byte("more"), 0o644)
	os.Symlink("/etc/passwd", filepath.Join(d, "skills", "pretty", "link"))
	os.WriteFile(filepath.Join(d, "outside.txt"), []byte("not in the style"), 0o644)
	run("add", ".")
	run("commit", "-qm", "x")
	return d, run("rev-parse", "HEAD")
}

func TestAddInstallsOnlyThePinnedSubpathAndSkipsSymlinks(t *testing.T) {
	repo, sha := fakeRepo(t)
	project := t.TempDir()
	s := Style{Name: "pretty", Repo: repo, SHA: sha, Subpath: "skills/pretty", Feel: "x"}
	if err := AddFrom(project, s); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"SKILL.md", "notes.md"} {
		if _, err := os.Stat(filepath.Join(Dir(project, "pretty"), want)); err != nil {
			t.Errorf("missing %s: %v", want, err)
		}
	}
	for _, not := range []string{"link", "outside.txt"} {
		if _, err := os.Lstat(filepath.Join(Dir(project, "pretty"), not)); err == nil {
			t.Errorf("%s must not be copied", not)
		}
	}
	if err := Remove(project, "pretty"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(Dir(project, "pretty")); err == nil {
		t.Error("style not removed")
	}
}

func TestAddRefusesUnsafeAndUnknown(t *testing.T) {
	project := t.TempDir()
	for _, s := range []Style{
		{Name: "../evil", SHA: strings.Repeat("a", 40), Subpath: "x"},
		{Name: "ok", SHA: "main", Subpath: "x"},
		{Name: "ok", SHA: strings.Repeat("a", 40), Subpath: "../x"},
		{Name: "ok", SHA: strings.Repeat("a", 40), Subpath: "/etc"},
	} {
		if err := AddFrom(project, s); err == nil || !strings.Contains(err.Error(), "unsafe") {
			t.Errorf("%+v must be refused as unsafe, got %v", s, err)
		}
	}
	if err := Add(project, "no-such-style"); err == nil {
		t.Error("an unknown style must be refused")
	}
	if err := Remove(project, "../x"); err == nil {
		t.Error("a path must not be removable")
	}
}
