package strom

import (
	"strings"
	"testing"
)

func TestColorSchemeMetaIsWellFormed(t *testing.T) {
	// probe from the review: <meta color-scheme='light dark'> is ignored
	root, _ := RootBody("t")
	html := toHTML(root)
	want := `<meta name="color-scheme" content="light dark">`
	if !strings.Contains(html, want) {
		t.Errorf("missing %q in:\n%s", want, html)
	}
	if strings.Contains(strings.ReplaceAll(html, `name="color-scheme"`, ""), " color-scheme=") {
		t.Errorf("bare color-scheme attribute still present")
	}
}

func TestLangDefaultAndCustom(t *testing.T) {
	root, _ := RootBody("t")
	if !strings.Contains(toHTML(root), `lang="en"`) {
		t.Errorf("default lang missing")
	}

	root, _ = RootBodyLang("t", "ru")
	if !strings.Contains(toHTML(root), `<html id="_top" lang="ru">`) {
		t.Errorf("custom lang missing")
	}
}

func TestHeadStructure(t *testing.T) {
	root, body := RootBody("hello")
	html := toHTML(root)

	if !strings.HasPrefix(html, "<!doctype html>") {
		t.Errorf("missing doctype: %q", html[:40])
	}
	for _, want := range []string{
		"<title>hello</title>",
		`<meta charset="utf-8">`,
		`<meta name="viewport" content="width=device-width,initial-scale=1.0">`,
		"<style>",
		"<body></body>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
	if body.GetTagName() != "body" {
		t.Errorf("body tag = %q", body.GetTagName())
	}
}
