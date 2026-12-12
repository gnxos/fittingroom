package datadir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureCreatesFolderThatIgnoresItself(t *testing.T) {
	proj := t.TempDir()
	dir, err := Ensure(proj)
	if err != nil || dir != filepath.Join(proj, Name) {
		t.Fatalf("Ensure = %q, %v", dir, err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, ".gitignore")); err != nil || string(b) != "*\n" {
		t.Fatalf("gitignore = %q, %v", b, err)
	}
}

func TestEnsureKeepsAnExistingGitignore(t *testing.T) {
	proj := t.TempDir()
	dir, _ := Ensure(proj)
	custom := filepath.Join(dir, ".gitignore")
	_ = os.WriteFile(custom, []byte("custom\n"), 0o644)
	if _, err := Ensure(proj); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(custom); string(b) != "custom\n" {
		t.Fatalf("existing .gitignore was overwritten: %q", b)
	}
}
