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

func buildTestPage() (*Page, *InlineAsset) {
	page := NewPage("Golden page", "en")
	page.Body.AddClass("page")
	css := NewStyleAsset([]byte(".x { color: red; }"))
	page.Body.Append(
		Create("div").
			Append(
				CreateText("h1", "Hello <world>"),
			))
	page.AddStyle(css)
	page.AddScript(NewScriptAsset([]byte("console.log('hi');")))
	return page, css
}

func TestPageResponseStructure(t *testing.T) {
	page, css := buildTestPage()
	w := &fakeResponseWriter{}
	if err := page.WriteResponse(w); err != nil {
		t.Fatalf("WriteResponse: %v", err)
	}
	s := w.body()
	if !strings.HasPrefix(s, "<!doctype html>") {
		t.Errorf("missing doctype")
	}
	for _, want := range []string{
		`<html id="_top" lang="en">`,
		"<title>Golden page</title>",
		`<meta name="color-scheme" content="light dark">`,
		`<body class="page">`,
		"<h1>Hello &lt;world&gt;</h1>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	// declared style asset inlined as <style> in the head, exactly once
	styleTag := "<style>" + string(css.Content) + "</style>"
	if n := strings.Count(s, styleTag); n != 1 {
		t.Errorf("style count = %d, want 1", n)
	}
	if !strings.Contains(strings.Split(s, "<body")[0], styleTag) {
		t.Errorf("style not inlined in head")
	}
	// script asset inlined as <script> at the end of the body
	scriptTag := "<script async>" + string(page.assets[1].Content) + "</script>"
	if !strings.Contains(s, scriptTag) {
		t.Errorf("missing %q", scriptTag)
	}
	if strings.Index(s, scriptTag) < strings.Index(s, "<body") {
		t.Errorf("script not inside body")
	}
	if !strings.HasSuffix(s, "</html>") {
		t.Errorf("missing closing html")
	}
}

func TestPageDeterministic(t *testing.T) {
	page, _ := buildTestPage()
	w := &fakeResponseWriter{}
	if err := page.WriteResponse(w); err != nil {
		t.Fatalf("WriteResponse: %v", err)
	}
	first := w.body()
	for range 20 {
		w := &fakeResponseWriter{}
		fresh, _ := buildTestPage()
		if err := fresh.WriteResponse(w); err != nil {
			t.Fatalf("WriteResponse: %v", err)
		}
		if w.body() != first {
			t.Fatalf("non-deterministic page render")
		}
	}
}

func TestPageWriteResponseHeaders(t *testing.T) {
	page, _ := buildTestPage()
	w := &fakeResponseWriter{}
	if err := page.WriteResponse(w); err != nil {
		t.Fatalf("WriteResponse: %v", err)
	}
	if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "'sha256-") {
		t.Errorf("CSP = %q", csp)
	}
	if !strings.Contains(w.body(), "<title>Golden page</title>") {
		t.Errorf("body missing title")
	}
}
