package design

import (
	"strings"
	"testing"
)

func TestParseTheme(t *testing.T) {
	good := "---\nname: Almanac\ngenre: editorial\nkeywords: data, tables\n---\n:root {\n --color-paper: oklch(84% 0.012 245); --color-paper-2: #eee; --color-ink: #111;\n --color-muted: #555; --color-rule: #999; --color-accent: #a06; --color-accent-ink: #fff;\n --font-display: \"Hanken Grotesk\", sans-serif; --font-body: Georgia, serif; --radius-card: 0; }\n"
	th, ok := parseTheme("almanac", good)
	if !ok || th.Name != "hallmark-almanac" || th.Title != "Almanac" || th.Tokens["border"] != "1px" || th.Tokens["bg"] != "oklch(84% 0.012 245)" {
		t.Fatal(ok, th)
	}
	same, ok := parseTheme("x", strings.Replace(good, "Georgia, serif", "var(--font-display)", 1))
	if !ok || same.Tokens["font-body"] != same.Tokens["font-display"] {
		t.Fatal("a font that points at another was not followed", ok, same.Tokens)
	}
	for _, bad := range []string{"url(https://x.example/a)", "red} body{display:none", "var(--x)"} {
		if _, ok := parseTheme("x", strings.Replace(good, "oklch(84% 0.012 245)", bad, 1)); ok {
			t.Fatal("accepted", bad)
		}
	}
}
