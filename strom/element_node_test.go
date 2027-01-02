package strom

import (
	"bytes"
	"iter"
	"strings"
	"testing"
)

// toHTML renders an element to a string. Test and golden-file helper.
func toHTML(el Element) string {
	var buf bytes.Buffer
	if err := el.Write(&buf); err != nil {
		return "ERROR: " + err.Error()
	}
	return buf.String()
}

// testAtom is a minimal Atom implementation for exercising strom's atom
// plumbing (AddAtom/Create/CreateText) without depending on any real
// atom vocabulary — strui's atoms are the real implementations.
type testAtom struct{ class string }

func (a testAtom) Class() string { return a.class }

// flexColNormal / flexRowSmall reproduce the class output of the old
// FlexCol/FlexRow helpers so the golden strings stay byte-identical
// across the decoupling.
func flexColNormal() []Atom {
	return []Atom{testAtom{"d-f"}, testAtom{"ff-cnw"}, testAtom{"rg-n"}, testAtom{"cg-n"}}
}

func flexRowSmall() []Atom {
	return []Atom{testAtom{"d-f"}, testAtom{"ff-rnw"}, testAtom{"rg-s"}, testAtom{"cg-s"}}
}

func TestXSSProbes(t *testing.T) {
	// probe string from the review: yet renders YouTube titles
	el := CreateText("title", "<img src=x onerror=alert(1)>")
	want := "<title>&lt;img src=x onerror=alert(1)&gt;</title>"
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// probe string: x' onmouseover='alert(1) creates a real attribute
	el = Create("div").SetAttribute("title", "x' onmouseover='alert(1)")
	want = `<div title="x&#39; onmouseover=&#39;alert(1)"></div>`
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// probe string: double-quote breakout
	el = Create("div").SetAttribute("title", `x" onmouseover="alert(1)`)
	want = `<div title="x&#34; onmouseover=&#34;alert(1)"></div>`
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCommentSanitization(t *testing.T) {
	html := toHTML(Comment("safe --> <script>alert(1)</script>"))
	if strings.Contains(html[:len(html)-3], "-->") {
		t.Errorf("comment sanitization left a terminator: %q", html)
	}
	if strings.Contains(html, "<script>") {
		t.Errorf("comment sanitization left markup: %q", html)
	}
}

func TestCommentRoundTrip(t *testing.T) {
	want := "<!--hello world-->"
	if got := toHTML(Comment("hello world")); got != want {
		t.Errorf("Comment = %q, want %q", got, want)
	}
}

func TestDeterminism(t *testing.T) {
	// probe from the review: 10 distinct strings from 50 renders
	build := func() Element {
		root := Create("div")
		root.AddClass("b", "a", "c")
		root.SetAttribute("z", "1").SetAttribute("a", "2").SetAttribute("m", "3")
		root.SetStyle("color:red", "height:1rem")
		for i := range 20 {
			child := CreateText("span", "node "+strings.Repeat("x", i))
			child.AddClass("z-class", "a-class")
			child.SetAttribute("id", string(rune('a'+i)))
			root.Append(child)
		}
		return root
	}

	first := toHTML(build())
	for range 49 {
		if got := toHTML(build()); got != first {
			t.Fatalf("non-deterministic render:\n%s\nvs\n%s", got, first)
		}
	}
}

func TestAttributeOrderIsInsertionOrder(t *testing.T) {
	el := Create("div").SetAttribute("z", "1").SetAttribute("a", "2")
	want := `<div z="1" a="2"></div>`
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestClassOrderIsInsertionOrderAndDeduped(t *testing.T) {
	el := Create("div").AddClass("b").AddClass("a").AddClass("b")
	want := `<div class="b a"></div>`
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSetAttributeReplacesInPlace(t *testing.T) {
	el := Create("div").SetAttribute("a", "1").SetAttribute("a", "2")
	want := `<div a="2"></div>`
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestVoidElements(t *testing.T) {
	voids := []string{
		"area", "base", "br", "col", "embed", "hr", "img",
		"input", "link", "meta", "param", "source", "track", "wbr",
	}
	for _, tag := range voids {
		want := "<" + tag + ">"
		if got := toHTML(Create(tag)); got != want {
			t.Errorf("void tag %s: got %q, want %q", tag, got, want)
		}
	}

	if got := toHTML(Create("img").SetAttribute("src", "/a.png")); got != `<img src="/a.png">` {
		t.Errorf("img: got %q", got)
	}
	if got := toHTML(CreateText("div", "x")); got != "<div>x</div>" {
		t.Errorf("non-void must close: got %q", got)
	}
}

func TestReservedAttributes(t *testing.T) {
	// probe from the review: duplicate style only detected when classes exist
	cases := []Element{
		Create("div").SetStyle("color:red").SetAttribute("style", "x"),
		Create("div").SetAttribute("class", "x"),
		Create("div").AddClass("a").SetAttribute("style", "x"),
	}
	for i, el := range cases {
		if err := el.Write(&bytes.Buffer{}); err == nil {
			t.Errorf("case %d: reserved attribute not rejected", i)
		}
	}
}

func TestSetStyleJoinsWithSemicolons(t *testing.T) {
	el := Create("div").SetStyle("color:red", "height:1rem")
	want := `<div style="color:red; height:1rem"></div>`
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTransparentContainer(t *testing.T) {
	el := Create("").SetAttribute("id", "x")
	if err := el.Write(&bytes.Buffer{}); err == nil {
		t.Errorf("transparent container with attribute not rejected")
	}

	el = Create("").Append(CreateText("span", "x"))
	if got := toHTML(el); got != "<span>x</span>" {
		t.Errorf("got %q", got)
	}
}

func TestRawTextGuard(t *testing.T) {
	el := Script([]byte("evil</script><script>alert(1)</script>"))
	if err := el.Write(&bytes.Buffer{}); err == nil {
		t.Errorf("script breakout not rejected")
	}

	el = Stylesheet([]byte("</style><script>alert(1)</script>"))
	if err := el.Write(&bytes.Buffer{}); err == nil {
		t.Errorf("style breakout not rejected")
	}

	// raw content passes through
	if got := toHTML(Script([]byte("console.log(1);"))); got != `<script>console.log(1);</script>` {
		t.Errorf("got %q", got)
	}
	if got := toHTML(Stylesheet([]byte("body { color: red; }"))); got != "<style>body { color: red; }</style>" {
		t.Errorf("got %q", got)
	}
}

func TestBooleanAttribute(t *testing.T) {
	el := Create("input").SetAttribute("disabled")
	want := "<input disabled>"
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRawTextContentIsInternalOnly(t *testing.T) {
	// raw content is reserved for the internal Stylesheet/Script
	// constructors; there is no public raw setter (XSS footgun)
	if got := toHTML(Stylesheet([]byte(".x { color: red; }"))); got != "<style>.x { color: red; }</style>" {
		t.Errorf("Stylesheet = %q", got)
	}
	if got := toHTML(Script([]byte("console.log(1);"))); got != `<script>console.log(1);</script>` {
		t.Errorf("Script = %q", got)
	}
	// ordinary text content is always escaped
	el := Create("p").SetTextContent("<b>untrusted</b>")
	want := "<p>&lt;b&gt;untrusted&lt;/b&gt;</p>"
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDoctypeHtmlAlias(t *testing.T) {
	if got := toHTML(DoctypeHml()); got != toHTML(DoctypeHtml()) {
		t.Errorf("DoctypeHml and DoctypeHtml differ")
	}
	if got := toHTML(DoctypeHtml()); !strings.HasPrefix(got, "<!doctype html>") {
		t.Errorf("got %q", got)
	}
}

func TestDOMQueries(t *testing.T) {
	root := Create("div").
		AddClass("outer").
		Append(
			CreateText("span", "a").SetAttribute("id", "s1"),
			Create("section").
				AddClass("inner").
				Append(CreateText("p", "b").SetAttribute("id", "s2")),
		)

	if el := root.GetElementById("s2"); el == nil || el.GetTagName() != "p" {
		t.Errorf("GetElementById(s2) = %v", el)
	}
	if el := root.GetElementById("nope"); el != nil {
		t.Errorf("GetElementById(nope) = %v, want nil", el)
	}

	tags := 0
	for range root.GetElementsByTagName("p") {
		tags++
	}
	if tags != 1 {
		t.Errorf("GetElementsByTagName(p) yielded %d, want 1", tags)
	}

	classes := 0
	for range root.GetElementsByClassName("inner") {
		classes++
	}
	if classes != 1 {
		t.Errorf("GetElementsByClassName(inner) yielded %d, want 1", classes)
	}
}

// buildSamplePage builds a page exercising escaping, void elements,
// comments, atoms and OnDemand children. Shared by the golden tests
// here and TestFullResponseGolden in write_response_test.go.
func buildSamplePage() Element {
	root, body := RootBody("Golden test", "en")
	body.Append(
		Create("div", flexColNormal()...).
			AddClass("page").
			SetAttribute("id", "main").
			Append(
				CreateText("h1", "Hello <world> & friends"),
				Create("a").SetAttribute("href", "/x?a=1&b=2").
					Append(CreateText("span", "link")),
				Create("img").SetAttribute("src", "/a.png").
					SetAttribute("alt", "an image"),
				Create("br"),
				Comment("note -- with tricky text"),
				OnDemand(func() iter.Seq[Element] {
					return func(yield func(Element) bool) {
						for i := range 3 {
							if !yield(CreateText("li", "item "+string(rune('0'+i))).
								SetAttribute("id", string(rune('0'+i)))) {
								return
							}
						}
					}
				}),
			))
	return root
}

func TestGoldenString(t *testing.T) {
	el := Create("div", flexRowSmall()...).
		AddClass("c1").
		SetAttribute("id", "x").
		SetStyle("color:red").
		Append(
			CreateText("span", "a<b"),
			Create("br"),
			Create("img").SetAttribute("src", "/i.png"),
		)
	want := `<div class="d-f ff-rnw rg-s cg-s c1" style="color:red" id="x">` +
		`<span>a&lt;b</span><br><img src="/i.png"></div>`
	if got := toHTML(el); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestGoldenStability(t *testing.T) {
	first := toHTML(buildSamplePage())
	for range 20 {
		if got := toHTML(buildSamplePage()); got != first {
			t.Fatalf("non-deterministic golden render")
		}
	}
}

func TestGoldenNoRawXSS(t *testing.T) {
	html := toHTML(buildSamplePage())
	if strings.Contains(html, "<world>") {
		t.Errorf("unescaped markup in output")
	}
	if !strings.Contains(html, "&lt;world&gt;") {
		t.Errorf("escaped markup missing")
	}
}

func TestTextNodesBesideElements(t *testing.T) {
	el := Create("div").
		Append(
			Create("span").SetTextContent("a"),
			Text("b"),
			Create("span").SetTextContent("c"),
		)
	want := "<div><span>a</span>b<span>c</span></div>"
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTextNodesEscaped(t *testing.T) {
	el := Create("div").Append(Text("a<b"))
	want := "<div>a&lt;b</div>"
	if got := toHTML(el); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDOMQueriesSkipTextNodes(t *testing.T) {
	el := Create("div").
		Append(
			Text("loose text"),
			CreateText("span", "x").SetAttribute("id", "s1"),
		)
	if found := el.GetElementById("s1"); found == nil {
		t.Errorf("GetElementById failed with text node sibling")
	}
	n := 0
	for range el.GetElementsByTagName("span") {
		n++
	}
	if n != 1 {
		t.Errorf("span count = %d, want 1", n)
	}
}
