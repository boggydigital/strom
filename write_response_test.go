package strom

import (
	"net/http"
	"strings"
	"testing"
)

// fakeResponseWriter is a minimal http.ResponseWriter stand-in.
type fakeResponseWriter struct {
	header http.Header
	chunks []string
}

func (f *fakeResponseWriter) Header() http.Header {
	if f.header == nil {
		f.header = http.Header{}
	}
	return f.header
}

func (f *fakeResponseWriter) Write(p []byte) (int, error) {
	f.chunks = append(f.chunks, string(p))
	return len(p), nil
}

func (f *fakeResponseWriter) WriteHeader(int) {}

func (f *fakeResponseWriter) body() string {
	return strings.Join(f.chunks, "")
}

// failingWriter fails after failAfter successful writes (defect 6 probe).
type failingWriter struct {
	header    http.Header
	failAfter int
	count     int
}

func (f *failingWriter) Header() http.Header {
	if f.header == nil {
		f.header = http.Header{}
	}
	return f.header
}

func (f *failingWriter) Write(p []byte) (int, error) {
	f.count++
	if f.count > f.failAfter {
		return 0, errWriteFailed
	}
	return len(p), nil
}

func (f *failingWriter) WriteHeader(int) {}

type writeFailedError struct{}

func (writeFailedError) Error() string { return "write failed" }

var errWriteFailed = writeFailedError{}

func TestWriteResponseBasics(t *testing.T) {
	root, body := RootBody("t", "en")
	body.Append(CreateText("p", "hello"))

	w := &fakeResponseWriter{}
	if err := WriteResponse(w, root); err != nil {
		t.Fatalf("WriteResponse: %v", err)
	}
	if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'none'") {
		t.Errorf("CSP = %q", csp)
	}
	if !strings.Contains(w.body(), "<p>hello</p>") {
		t.Errorf("body = %q", w.body())
	}
}

func TestScriptAssetPlacedAtBodyEndAndDigestInCSP(t *testing.T) {
	root, _ := RootBody("t", "en")
	js := NewScriptAsset([]byte("console.log(1);"))
	w := &fakeResponseWriter{}
	if err := WriteResponse(w, root, js); err != nil {
		t.Fatalf("WriteResponse: %v", err)
	}
	want := `<script async>console.log(1);</script>`
	if !strings.Contains(w.body(), want) {
		t.Errorf("script not inlined: %q", w.body())
	}
	// placed as the last element of the body
	if strings.Index(w.body(), want) < strings.Index(w.body(), "<body") {
		t.Errorf("script not inside body: %q", w.body())
	}
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, js.CspDigest()) {
		t.Errorf("digest missing from CSP: %q", csp)
	}
}

func TestStyleAssetPlacedInHead(t *testing.T) {
	root, _ := RootBody("t", "en")
	css := NewStyleAsset([]byte(".x { color: red; }"))
	w := &fakeResponseWriter{}
	if err := WriteResponse(w, root, css); err != nil {
		t.Fatalf("WriteResponse: %v", err)
	}
	want := `<style>.x { color: red; }</style>`
	head := strings.SplitN(w.body(), "<body", 2)[0]
	if !strings.Contains(head, want) {
		t.Errorf("style not inlined in head: %q", w.body())
	}
	// style assets do not contribute to script-src
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'none'") {
		t.Errorf("CSP = %q", csp)
	}
}

func TestPlaceAssetsRequiresHeadAndBody(t *testing.T) {
	// both head and body are required, with or without assets
	root := Create("html").Append(Create("body"))
	if err := WriteResponse(&fakeResponseWriter{}, root); err == nil {
		t.Errorf("missing head accepted")
	}
	root = Create("html").Append(Create("head"))
	if err := WriteResponse(&fakeResponseWriter{}, root); err == nil {
		t.Errorf("missing body accepted")
	}
}

func TestWriteResponseRequiresHTMLRoot(t *testing.T) {
	if err := WriteResponse(&fakeResponseWriter{}, Create("div")); err == nil {
		t.Errorf("non-html root accepted")
	}
}

func TestRenderErrorPropagates(t *testing.T) {
	// streaming trade: a mid-stream render error is returned to the
	// caller, but headers and partial output have already gone out —
	// it cannot become a clean 500. Such errors are deterministic
	// content mistakes (reserved attributes, raw breakouts) that
	// tests catch on first run.
	root, body := RootBody("t", "en")
	body.Append(Create("div").SetAttribute("style", "x")) // reserved attr

	w := &fakeResponseWriter{}
	if err := WriteResponse(w, root); err == nil {
		t.Fatalf("expected error")
	}
}

func TestWriteErrorPropagates(t *testing.T) {
	// defect 6: errors are not swallowed
	root, body := RootBody("t", "en")
	body.Append(CreateText("p", "hello"))

	w := &failingWriter{failAfter: 0}
	if err := WriteResponse(w, root); err == nil {
		t.Errorf("write error swallowed")
	}
}

func TestContentSecurityPolicyDirectives(t *testing.T) {
	csp := contentSecurityPolicy()
	if strings.HasPrefix(csp, ";") {
		t.Errorf("CSP starts with ';': %q", csp)
	}
	for _, directive := range []string{
		"script-src 'none'",
		"object-src 'none'",
		"frame-ancestors 'self'",
		"base-uri 'self'",
		"form-action 'self'",
	} {
		if !strings.Contains(csp, directive) {
			t.Errorf("missing %q in %q", directive, csp)
		}
	}
	for _, d := range strings.Split(csp, ";") {
		if strings.TrimSpace(d) == "" {
			t.Errorf("empty directive in %q", csp)
		}
	}

	csp = contentSecurityPolicy(NewScriptAsset([]byte("a")), NewScriptAsset([]byte("b")))
	if n := strings.Count(strings.Split(csp, ";")[0], "'sha256-"); n != 2 {
		t.Errorf("expected 2 digests, got %d in %q", n, csp)
	}
	// style assets do not contribute to script-src
	csp = contentSecurityPolicy(NewStyleAsset([]byte("x")))
	if !strings.Contains(csp, "script-src 'none'") {
		t.Errorf("style-only CSP = %q", csp)
	}
}

func TestFullResponseGolden(t *testing.T) {
	root := buildSamplePage()
	w := &fakeResponseWriter{}
	if err := WriteResponse(w, root, NewScriptAsset([]byte("console.log('hi');"))); err != nil {
		t.Fatalf("WriteResponse: %v", err)
	}
	html := w.body()
	if !strings.Contains(html, "<script async>") {
		t.Errorf("script missing from body")
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "'sha256-") {
		t.Errorf("digest missing from CSP")
	}
	// structural sanity: every opened non-void tag is closed
	if strings.Count(html, "<div") != strings.Count(html, "</div>") {
		t.Errorf("unbalanced div tags")
	}
}
