package jobs

import (
	"slices"
	"strings"
	"testing"
)

func TestBoardCommandJobs(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		q     Request
		want  string
		edits bool
	}{
		{Request{Kind: "brief"}, "/fitting-room:brief.", false},
		{Request{Kind: "brief", Confirm: true}, "--force", false},
		{Request{Kind: "apply", Screen: "warm-paper", Confirm: true}, "/fitting-room:apply warm-paper", true},
	} {
		_, text, tools, err := prompt(dir, c.q)
		if err != nil || !strings.Contains(text, c.want) || slices.Contains(tools, "Edit") != c.edits {
			t.Fatal(c.q.Kind, text, tools, err)
		}
		if c.q.Kind == "brief" && !c.q.Confirm && strings.Contains(text, "--force") {
			t.Fatal("a first brief must not replace one")
		}
	}
}
