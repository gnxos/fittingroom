package design

import (
	"strings"
	"testing"
)

func goodLook() Look {
	s, _ := Get("quiet-ink")
	return Look{Name: "look-mine", Tokens: map[string]string{"bg": s.Tokens["bg"], "surface": s.Tokens["surface"], "text": s.Tokens["text"], "muted": s.Tokens["muted"], "line": s.Tokens["line"],
		"accent": s.Tokens["accent"], "on-accent": s.Tokens["on-accent"], "radius": "8px", "border": "1px", "font-display": "Georgia, serif", "font-body": "system-ui, sans-serif"}, Dark: s.Dark}
}

func TestLookIsSavedFoundAndListed(t *testing.T) {
	p := t.TempDir()
	if _, err := SaveLook(p, goodLook()); err != nil {
		t.Fatal(err)
	}
	if sys, err := Find(p, "look-mine"); err != nil || sys.Dark["bg"] == "" {
		t.Fatalf("a saved look must be found with its dark colours: %v %+v", err, sys)
	}
	if len(Looks(p)) != 1 {
		t.Fatal("the look must be listed")
	}
	if err := DeleteLook(p, "look-mine"); err != nil || len(Looks(p)) != 0 {
		t.Fatalf("delete failed: %v", err)
	}
}

func TestLookRefusesValuesThatAreNotPlain(t *testing.T) {
	for name, edit := range map[string]func(*Look){
		"css":  func(l *Look) { l.Tokens["bg"] = "red;} body{display:none" },
		"font": func(l *Look) { l.Tokens["font-body"] = "x;} *{" },
		"dark": func(l *Look) { l.Dark = map[string]string{"bg": "#000"} },
		"name": func(l *Look) { l.Name = "../x" },
	} {
		l := goodLook()
		edit(&l)
		if _, err := SaveLook(t.TempDir(), l); err == nil {
			t.Errorf("%s: should be refused", name)
		}
	}
	if _, err := SaveLook(t.TempDir(), Look{Name: "look-a", Tokens: map[string]string{}}); err == nil || !strings.Contains(err.Error(), "plain") {
		t.Errorf("missing colours must be refused, got %v", err)
	}
}

func TestOptionalPartsAreKeptWhenPlainAndRefusedWhenNot(t *testing.T) {
	p := t.TempDir()
	l := goodLook()
	l.Tokens["success"], l.Tokens["shadow"], l.Tokens["space"], l.Tokens["text-size"] = "#1a7f37", "0 2px 6px rgba(0,0,0,.2)", "4px", "16px"
	l.Dark["success"] = "#3fb950"
	if _, err := SaveLook(p, l); err != nil {
		t.Fatalf("plain optional parts must save: %v", err)
	}
	if got := Looks(p); len(got) != 1 || got[0].Tokens["shadow"] != "0 2px 6px rgba(0,0,0,.2)" {
		t.Fatalf("optional parts must come back: %+v", got)
	}
	for k, v := range map[string]string{"shadow": "0 0 0 red; } body{", "danger": "url(x)", "space": "calc(1px)", "text-size": "1;2"} {
		b := goodLook()
		b.Tokens[k] = v
		if _, err := SaveLook(t.TempDir(), b); err == nil {
			t.Errorf("%s=%q must be refused", k, v)
		}
	}
}
