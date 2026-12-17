package design

import (
	"strings"
	"testing"
)

func TestSuggestions(t *testing.T) {
	d := t.TempDir()
	for _, bad := range []string{`{}`, `{"none":"no opinion given"}`, `{"view":"v","picks":[{"theme":"hallmark-nope","why":"x"}]}`, `{"view":"v","none":"n","custom":{"why":"w","tokens":{"bg":"url(x)"}}}`} {
		if SaveSuggestions(d, []byte(bad)) == nil {
			t.Fatal("accepted", bad)
		}
	}
	custom := `{"view":"v","none":"a developer tool","custom":{"why":"dense and plain","tokens":{"bg":"#111","surface":"#222","text":"#eee","muted":"#999","line":"#333","accent":"#4af","on-accent":"#000","font-display":"monospace","font-body":"monospace","radius":"0","border":"1px"}}}`
	if err := SaveSuggestions(d, []byte(custom)); err != nil {
		t.Fatal(err)
	}
	s, ok := LoadSuggestions(d)
	if !ok || s.Points != PointsStamp(d) || !strings.Contains(s.None, "developer") {
		t.Fatal(ok, s)
	}
	if sys, err := Find(d, CustomName); err != nil || sys.Tokens["accent"] != "#4af" {
		t.Fatal(sys, err)
	}
}
