package jobs

import (
	"strings"
	"testing"
)

func TestPreviewJob(t *testing.T) {
	title, text, tools, err := prompt(t.TempDir(), Request{Kind: "preview", System: "warm-paper"})
	if err != nil || title != "Preview warm-paper" || !strings.Contains(text, "do not apply") {
		t.Fatal(title, text, err)
	}
	for _, tool := range tools {
		if tool == "Write" || tool == "Edit" {
			t.Fatal("a preview must not edit the project")
		}
	}
	if _, _, _, err := prompt(t.TempDir(), Request{Kind: "preview", System: "../x"}); err == nil {
		t.Fatal("unknown system accepted")
	}
}
