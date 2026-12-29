package strom

import (
	"strings"
	"testing"
)

func TestEscapeText(t *testing.T) {
	cases := map[string]string{
		"<img src=x onerror=alert(1)>": "&lt;img src=x onerror=alert(1)&gt;",
		"a & b":                        "a &amp; b",
		"plain":                        "plain",
	}
	for src, want := range cases {
		if got := escapeText(src); got != want {
			t.Errorf("escapeText(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestEscapeAttr(t *testing.T) {
	cases := map[string]string{
		"x' onmouseover='alert(1)":  "x' onmouseover='alert(1)",
		`x" onmouseover="alert(1)"`: `x&quot; onmouseover=&quot;alert(1)&quot;`,
		"<b>":                       "&lt;b&gt;",
		"a & b":                     "a &amp; b",
	}
	for src, want := range cases {
		if got := escapeAttr(src); got != want {
			t.Errorf("escapeAttr(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestEscapeComment(t *testing.T) {
	escaped := escapeComment("safe --> <script>alert(1)</script>")
	if strings.Contains(escaped, "-->") {
		t.Errorf("comment escape left a terminator: %q", escaped)
	}
	if strings.Contains(escaped, "<script>") {
		t.Errorf("comment escape left markup: %q", escaped)
	}
}

func TestCommentRoundTrip(t *testing.T) {
	want := "<!--hello world-->"
	if got := toHTML(Comment("hello world")); got != want {
		t.Errorf("Comment = %q, want %q", got, want)
	}
}

func TestCheckURL(t *testing.T) {
	unsafe := []string{
		"javascript:alert(1)",
		"java\nscript:alert(1)",
		"vbscript:msgbox(1)",
		"data:text/html,<script>alert(1)</script>",
	}
	for _, u := range unsafe {
		err := CheckURL("href", u)
		if err == nil {
			t.Errorf("CheckURL(href, %q) = nil, want error", u)
			continue
		}
		if _, ok := err.(*UnsafeURLError); !ok {
			t.Errorf("CheckURL(href, %q) error type %T, want *UnsafeURLError", u, err)
		}
	}

	safe := []string{
		"https://example.com",
		"http://a.b/c",
		"mailto:x@y.z",
		"tel:+123",
		"ftp://x.y/z",
		"/x",
		"x/y",
		"#frag",
		"?q=1",
		"//host/p",
		"../up",
	}
	for _, u := range safe {
		if err := CheckURL("href", u); err != nil {
			t.Errorf("CheckURL(href, %q) = %v, want nil", u, err)
		}
	}

	// data: images are allowed
	if err := CheckURL("src", "data:image/png;base64,AAAA"); err != nil {
		t.Errorf("data image rejected: %v", err)
	}

	// non-URL attributes are not checked
	if err := CheckURL("title", "javascript:alert(1)"); err != nil {
		t.Errorf("title checked as URL: %v", err)
	}

	// form action is checked
	if err := CheckURL("formaction", "javascript:alert(1)"); err == nil {
		t.Errorf("formaction javascript not rejected")
	}
}
