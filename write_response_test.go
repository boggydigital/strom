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
	root, body := RootBody("t")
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

func TestScriptDigestInCSP(t *testing.T) {
	root, _ := RootBody("t")
	w := &fakeResponseWriter{}
	if err := WriteResponse(w, root, []byte("console.log(1);")); err != nil {
		t.Fatalf("WriteResponse: %v", err)
	}
	if !strings.Contains(w.body(), "<script async>console.log(1);</script>") {
		t.Errorf("script not attached: %q", w.body())
	}
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "'sha256-") {
		t.Errorf("CSP = %q", csp)
	}
}

func TestWriteResponseRequiresHTMLRoot(t *testing.T) {
	if err := WriteResponse(&fakeResponseWriter{}, Create("div")); err == nil {
		t.Errorf("non-html root accepted")
	}
	if err := StreamResponse(&fakeResponseWriter{}, Create("div")); err == nil {
		t.Errorf("non-html root accepted by StreamResponse")
	}
}

func TestRenderErrorSurfacesBeforeAnyWrite(t *testing.T) {
	// defect 8: a render error must not leave partial output + 200
	root, body := RootBody("t")
	body.Append(Create("div").SetAttribute("style", "x")) // reserved attr

	w := &fakeResponseWriter{}
	if err := WriteResponse(w, root); err == nil {
		t.Fatalf("expected error")
	}
	if w.body() != "" {
		t.Errorf("partial output written: %q", w.body())
	}
	if len(w.Header()) != 0 {
		t.Errorf("headers set despite render error: %v", w.Header())
	}
}

func TestWriteErrorPropagates(t *testing.T) {
	// defect 6: errors are not swallowed
	root, body := RootBody("t")
	body.Append(CreateText("p", "hello"))

	w := &failingWriter{failAfter: 0}
	if err := WriteResponse(w, root); err == nil {
		t.Errorf("write error swallowed")
	}
}

func TestStreamResponseStreams(t *testing.T) {
	root, body := RootBody("t")
	body.Append(CreateText("p", "hello"))

	w := &fakeResponseWriter{}
	if err := StreamResponse(w, root); err != nil {
		t.Fatalf("StreamResponse: %v", err)
	}
	if !strings.Contains(w.body(), "<p>hello</p>") {
		t.Errorf("body = %q", w.body())
	}
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'none'") {
		t.Errorf("CSP = %q", csp)
	}
}

func TestContentSecurityPolicyDirectives(t *testing.T) {
	csp, err := contentSecurityPolicy()
	if err != nil {
		t.Fatalf("contentSecurityPolicy: %v", err)
	}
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

	csp, err = contentSecurityPolicy([]byte("a"), []byte("b"))
	if err != nil {
		t.Fatalf("contentSecurityPolicy: %v", err)
	}
	if n := strings.Count(strings.Split(csp, ";")[0], "'sha256-"); n != 2 {
		t.Errorf("expected 2 digests, got %d in %q", n, csp)
	}
}

func TestFullResponseGolden(t *testing.T) {
	root := buildSamplePage()
	w := &fakeResponseWriter{}
	if err := WriteResponse(w, root, []byte("console.log('hi');")); err != nil {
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
