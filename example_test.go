package strom

import (
	"fmt"
	"iter"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
)

// formatHTML pretty-prints HTML for readable Example output. It is a
// test-only helper: strom itself always renders compact HTML.
//
// Rules:
//   - one tag or text run per line, indented by nesting depth
//   - void elements, doctype and comments do not change depth
//   - an element whose content contains no markup stays on one line
//     (<li>0</li>); otherwise it is broken across lines
func formatHTML(html string) string {
	var lines []string
	depth := 0
	emit := func(s string) {
		lines = append(lines, strings.Repeat("  ", depth)+s)
	}

	i := 0
	for i < len(html) {
		if html[i] == '<' {
			if strings.HasPrefix(html[i:], "<!--") {
				k := strings.Index(html[i:], "-->") + 3
				emit(html[i : i+k])
				i += k
				continue
			}
			k := strings.IndexByte(html[i:], '>')
			if k < 0 {
				emit(html[i:])
				break
			}
			tag := html[i : i+k+1]
			if strings.HasPrefix(tag, "</") {
				depth--
				emit(tag)
				i += k + 1
				continue
			}
			name := htmlTagNameOf(tag)
			if name == "" || name[0] == '!' {
				emit(tag) // doctype
				i += k + 1
				continue
			}
			if slices.Contains(voidTags, name) {
				emit(tag)
				i += k + 1
				continue
			}
			closeTag := "</" + name + ">"
			ci := strings.Index(html[i+k+1:], closeTag)
			if ci >= 0 {
				content := html[i+k+1 : i+k+1+ci]
				if !strings.Contains(content, "<") {
					emit(tag + content + closeTag)
					i += k + 1 + ci + len(closeTag)
					continue
				}
			}
			emit(tag)
			depth++
			i += k + 1
			continue
		}
		j := strings.IndexByte(html[i:], '<')
		if j < 0 {
			j = len(html)
		}
		text := strings.TrimSpace(html[i : i+j])
		if text != "" {
			emit(text)
		}
		i += j
	}
	return strings.Join(lines, "\n")
}

// htmlTagNameOf extracts the tag name from a tag token.
func htmlTagNameOf(tag string) string {
	t := tag[1:]
	if strings.HasPrefix(t, "/") {
		t = t[1:]
	}
	for i := 0; i < len(t); i++ {
		c := t[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '>' || c == '/' {
			return t[:i]
		}
	}
	return t
}

// Example shows how strom comes together end to end: Page owns the
// head, lang and collected assets; the fluent API builds the body;
// WriteResponse streams the page, inlining collected styles in the
// head and scripts at the end of the body and setting headers
// including the CSP script digests.
func Example() {
	page := NewPage("Hello", "en")
	page.AddScript(NewScriptAsset([]byte("console.log('hi');")))
	page.Body.Append(
		Create("div").AddClass("greeting").SetTextContent("Hello <world>"),
	)

	rec := httptest.NewRecorder()
	if err := page.WriteResponse(rec); err != nil {
		panic(err)
	}
	fmt.Println(formatHTML(rec.Body.String()))
	// Output:
	// <!doctype html>
	// <html id="_top" lang="en">
	//   <head>
	//     <title>Hello</title>
	//     <meta charset="utf-8">
	//     <meta name="viewport" content="width=device-width,initial-scale=1.0">
	//     <meta name="color-scheme" content="light dark">
	//     <meta name="format-detection" content="telephone=no">
	//   </head>
	//   <body>
	//     <div class="greeting">Hello &lt;world&gt;</div>
	//     <script async>console.log('hi');</script>
	//   </body>
	// </html>
}

// ExampleCreate shows the basic fluent element API.
func ExampleCreate() {
	el := Create("img").
		AddClass("photo").
		SetAttribute("src", "/a.png").
		SetAttribute("alt", "a photo")
	fmt.Println(formatHTML(toHTML(el)))
	// Output: <img class="photo" src="/a.png" alt="a photo">
}

// ExampleCreateText shows that text content is escaped on write:
// untrusted strings (page titles, user names, feed entries) can never
// break out of their element.
func ExampleCreateText() {
	el := CreateText("title", "<img src=x onerror=alert(1)>")
	fmt.Println(formatHTML(toHTML(el)))
	// Output: <title>&lt;img src=x onerror=alert(1)&gt;</title>
}

// ExampleComment shows comment creation: the text is neutralized so
// it cannot break out of the comment.
func ExampleComment() {
	el := Comment("note -- with tricky text")
	fmt.Println(formatHTML(toHTML(el)))
	// Output: <!--note - with tricky text-->
}

// ExampleOnDemand shows lazy children: the delegate runs at write
// time, so long lists stream without being prebuilt.
func ExampleOnDemand() {
	el := Create("ul").Append(OnDemand(func() iter.Seq[Element] {
		return func(yield func(Element) bool) {
			for i := range 3 {
				if !yield(CreateText("li", strconv.Itoa(i))) {
					return
				}
			}
		}
	}))
	fmt.Println(formatHTML(toHTML(el)))
	// Output:
	// <ul>
	//   <li>0</li>
	//   <li>1</li>
	//   <li>2</li>
	// </ul>
}

// ExampleInlineAsset shows asset collection: the page gathers assets as it
// is built (AddStyle/AddScript), and WriteResponse inlines them —
// style assets as <style> in the head, script assets as <script> at
// the end of the body — and folds script digests into the CSP.
func ExampleInlineAsset() {
	css := NewStyleAsset([]byte(".card{color:red}"))

	page := NewPage("Cards", "en")
	page.AddStyle(css)
	page.Body.Append(Create("div").AddClass("card").SetTextContent("Hello <world>"))

	rec := httptest.NewRecorder()
	if err := page.WriteResponse(rec); err != nil {
		panic(err)
	}
	fmt.Println(formatHTML(rec.Body.String()))
	// Output:
	// <!doctype html>
	// <html id="_top" lang="en">
	//   <head>
	//     <title>Cards</title>
	//     <meta charset="utf-8">
	//     <meta name="viewport" content="width=device-width,initial-scale=1.0">
	//     <meta name="color-scheme" content="light dark">
	//     <meta name="format-detection" content="telephone=no">
	//     <style>.card{color:red}</style>
	//   </head>
	//   <body>
	//     <div class="card">Hello &lt;world&gt;</div>
	//   </body>
	// </html>
}

// ExampleWriteResponse shows the CSP header: script-src always
// carries a 'sha256-...' digest per collected script asset (which
// authorizes the inlined script), or 'none' when there are none.
func ExampleWriteResponse() {
	root, body := RootBody("demo", "en")
	body.Append(CreateText("p", "hello"))

	rec := httptest.NewRecorder()
	if err := WriteResponse(rec, root, NewScriptAsset([]byte("console.log(1);"))); err != nil {
		panic(err)
	}
	fmt.Println(rec.Header().Get("Content-Security-Policy"))
	// Output: script-src 'sha256-NcFG924SlHfGQGG8hFEeEJDz1NgFlxPmZj3Us1sfdkI='; object-src 'none'; frame-ancestors 'self'; base-uri 'self'; form-action 'self'
}
