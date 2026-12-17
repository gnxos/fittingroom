package apply

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRevertKeptChange(t *testing.T) {
	d := repo(t)
	css := filepath.Join(d, "a.css")
	if _, err := Revert(d); err == nil {
		t.Fatal("nothing kept yet")
	}
	if _, err := Start(d, "warm-paper"); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(css, []byte("a{color:blue}\n"), 0o644)
	git(d, "commit", "-am", "blue")
	if _, err := Merge(d); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(css, []byte("mine\n"), 0o644)
	if _, err := Revert(d); err == nil {
		t.Fatal("uncommitted work must block a revert")
	}
	git(d, "checkout", "--", "a.css")
	if _, err := Revert(d); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(css); string(b) != "a{color:red}\n" {
		t.Fatalf("revert left %q", b)
	}
	if _, ok := LastKept(d); ok {
		t.Fatal("record not cleared")
	}
}
