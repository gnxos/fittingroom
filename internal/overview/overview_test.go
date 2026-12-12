package overview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, body string) string {
	t.Helper()
	d := t.TempDir()
	if err := os.MkdirAll(filepath.Join(d, ".fitting-room"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path(d), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLoadReadsWhatClaudeWrote(t *testing.T) {
	d := write(t, `{"purpose":"Parents log care for one child.","users":["two parents"],"features":[{"name":"Log an entry","what":"Record what happened","screens":["Day view"]}],"flows":[{"name":"Log","goal":"Record a feeding","steps":[{"screen":"Day view","action":"Open the log box"}]}],"screens":[{"name":"Day view","purpose":"Today at a glance","actions":["Log what happened"]}],"unknown":["Who the admin is"]}`)
	o, err := Load(d)
	if err != nil || o == nil {
		t.Fatalf("load: %v", err)
	}
	if o.Screen("day VIEW") == nil || o.Screen("nope") != nil {
		t.Error("screen lookup must ignore case and miss unknown names")
	}
	md := o.Markdown()
	for _, want := range []string{"## What this app does", "Parents log care", "**Log an entry**", "1. Day view: Open the log box", "Who the admin is"} {
		if !strings.Contains(md, want) {
			t.Errorf("report missing %q:\n%s", want, md)
		}
	}
}

func TestMissingEmptyAndBrokenFilesAreTold(t *testing.T) {
	if o, err := Load(t.TempDir()); o != nil || err != nil {
		t.Errorf("no file must mean no overview and no error: %v %v", o, err)
	}
	if _, err := Load(write(t, `{not json`)); err == nil || !strings.Contains(err.Error(), "not valid JSON") {
		t.Errorf("broken JSON must be reported: %v", err)
	}
	if _, err := Load(write(t, `{}`)); err == nil {
		t.Error("an empty overview must be reported")
	}
}
