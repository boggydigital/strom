package strui

import (
	"strings"
	"testing"
)

func TestTokenValues(t *testing.T) {
	// spacing matches styles/units.css
	if SzNormal.Value != "1rem" {
		t.Errorf("SzNormal.Value = %q, want %q", SzNormal.Value, "1rem")
	}
	if SzSmall.Value != "calc(var(--s-n) / 2)" {
		t.Errorf("SzSmall.Value = %q", SzSmall.Value)
	}
	if SzXXXLarge.Value != "calc(2 * var(--s-xxl))" {
		t.Errorf("SzXXXLarge.Value = %q", SzXXXLarge.Value)
	}
	// type scale
	if FsNormal.Value != "12pt" || FsXXXLarge.Value != "22pt" {
		t.Errorf("font scale: %q %q", FsNormal.Value, FsXXXLarge.Value)
	}
	// weights + durations
	if FwNormal.Value != "450" || FwBold.Value != "600" {
		t.Errorf("weights: %q %q", FwNormal.Value, FwBold.Value)
	}
	if DuNormal.Value != "1024ms" || DuFast.Value != "256ms" {
		t.Errorf("durations: %q %q", DuNormal.Value, DuFast.Value)
	}
	// colors carry a light and a dark value
	if ClRed.Light != "rgb(233,21,45)" || ClRed.Dark != "rgb(255,97,101)" {
		t.Errorf("ClRed: %q %q", ClRed.Light, ClRed.Dark)
	}
	if ClBackground.Light != "white" || ClBackground.Dark != "black" {
		t.Errorf("ClBackground: %q %q", ClBackground.Light, ClBackground.Dark)
	}
	// static colors set Light and Dark to the same value
	if ClWhite.Light != "white" || ClWhite.Dark != "white" {
		t.Errorf("ClWhite: %q %q", ClWhite.Light, ClWhite.Dark)
	}
	if ClBlack.Light != "black" || ClBlack.Dark != "black" {
		t.Errorf("ClBlack: %q %q", ClBlack.Light, ClBlack.Dark)
	}
}

func TestVar(t *testing.T) {
	if got := SzNormal.Var(); got != "var(--s-n)" {
		t.Errorf("SzNormal.Var() = %q", got)
	}
	if got := ClRed.Var(); got != "var(--c-red)" {
		t.Errorf("ClRed.Var() = %q", got)
	}
	if got := FsXSmall.Var(); got != "var(--fs-xs)" {
		t.Errorf("FsXSmall.Var() = %q", got)
	}
}

func TestStylesheet(t *testing.T) {
	css, err := Stylesheet()
	if err != nil {
		t.Fatalf("Stylesheet() returned error: %v", err)
	}

	// compact single string: no layout whitespace
	if strings.Contains(css, "\n") {
		t.Errorf("stylesheet should be a compact single string (no newlines)")
	}

	// base :root carries the non-color tokens
	if !strings.HasPrefix(css, ":root{") {
		t.Errorf("stylesheet does not start with :root{")
	}
	for _, s := range []string{
		"--s-n:1rem;",
		"--s-s:calc(var(--s-n) / 2);",
		"--fs-n:12pt;",
		"--fw-n:450;",
		"--du-n:1024ms;",
		"color-scheme:light dark;",
	} {
		if !strings.Contains(css, s) {
			t.Errorf("stylesheet missing %q", s)
		}
	}
	// colors live only in the media blocks, never the base :root
	if strings.Contains(css[:strings.Index(css, "@media")], "--c-") {
		t.Errorf("a color leaked into the base :root")
	}

	// light and dark media blocks carry every color
	if !strings.Contains(css, "@media(prefers-color-scheme:light){:root{") {
		t.Errorf("missing light media block")
	}
	if !strings.Contains(css, "@media(prefers-color-scheme:dark){:root{") {
		t.Errorf("missing dark media block")
	}
	for _, s := range []string{
		"--c-red:rgb(233,21,45);",
		"--c-red:rgb(255,97,101);",
		"--c-white:white;", // static color, duplicated under both MQs
		"--c-background:white;",
		"--c-background:black;",
	} {
		if !strings.Contains(css, s) {
			t.Errorf("stylesheet missing %q", s)
		}
	}

	// deterministic: identical input yields identical bytes
	css2, err := Stylesheet()
	if err != nil {
		t.Fatalf("Stylesheet() returned error: %v", err)
	}
	if css2 != css {
		t.Errorf("stylesheet is not deterministic")
	}

	// 24 token declarations + color-scheme = 25 semicolons in base;
	// 20 colors per media block
	base := css[:strings.Index(css, "@media")]
	if n := strings.Count(base, ";"); n != 25 {
		t.Errorf("base :root has %d declarations, want 25 (24 tokens + color-scheme)", n)
	}
	light := css[strings.Index(css, "prefers-color-scheme:light"):]
	light = light[:strings.Index(light, "prefers-color-scheme:dark")]
	if n := strings.Count(light, "--c-"); n != 20 {
		t.Errorf("light media has %d colors, want 20", n)
	}
}
