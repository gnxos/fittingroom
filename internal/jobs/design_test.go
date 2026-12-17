package jobs

import (
	"strings"
	"testing"
)

func TestTheDesignFormReachesClaude(t *testing.T) {
	ask := func(q Request) string {
		q.Kind = "redesign"
		_, text, _, err := prompt(t.TempDir(), q)
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	if s := ask(Request{Screen: "home", Words: "make the list bigger", Area: "0,10,50,40"}); !strings.Contains(s, "Change only this part") || !strings.Contains(s, "0,10,50,40") || !strings.Contains(s, "make the list bigger") {
		t.Error(s)
	}
	if s := ask(Request{Screen: "home", Fresh: true, Area: "0,10,50,40"}); !strings.Contains(s, "blank page") || strings.Contains(s, "Change only") {
		t.Error(s)
	}
	for _, q := range []Request{{Area: "everything"}, {Words: strings.Repeat("a", 601)}} {
		q.Kind = "redesign"
		if _, _, _, err := prompt(t.TempDir(), q); err == nil {
			t.Errorf("must be refused: %.20v", q)
		}
	}
}
