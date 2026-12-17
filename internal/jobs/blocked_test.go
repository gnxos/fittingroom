package jobs

import (
	"strings"
	"testing"
)

func TestCapturingPersonalDataNeedsAYes(t *testing.T) {
	if _, _, _, err := prompt(t.TempDir(), Request{Kind: "capture-data"}); err == nil {
		t.Fatal("must be refused without a yes")
	}
	_, text, _, err := prompt(t.TempDir(), Request{Kind: "capture-data", Confirm: true})
	if err != nil || !strings.Contains(text, "--allow-user-data") {
		t.Fatal(text, err)
	}
}
