package strom

import (
	_ "embed"
	"iter"
	"net/http"

	"github.com/boggydigital/strom/vars/atoms"
)

//go:embed "styles/colors.css"
var colorStylesheet []byte

//go:embed "styles/units.css"
var unitsStylesheet []byte

//go:embed "styles/page.css"
var pageStylesheet []byte

//go:embed "styles/atoms.css"
var atomicsStylesheet []byte

// RootBody creates the doctype/html/head/body scaffold with lang "en".
func RootBody(title, lang string, bodyAtoms ...atoms.Atom) (root Element, body Element) {
	root = DoctypeHtml().
		SetAttribute("id", "_top").
		SetAttribute("lang", lang)

	head := Create("head")
	head.Append(CreateText("title", title))
	head.Append(OnDemand(getHeadChildren))
	root.Append(head)

	body = Create("body", bodyAtoms...)
	root.Append(body)

	return root, body
}

func getHeadChildren() iter.Seq[Element] {
	return func(yield func(element Element) bool) {
		if !yield(Create("meta").
			SetAttribute("charset", "utf-8")) {
			return
		}
		if !yield(Create("meta").
			SetAttribute("name", "viewport").
			SetAttribute("content", "width=device-width,initial-scale=1.0")) {
			return
		}
		// name + content: the old bare <meta color-scheme='light dark'>
		// was malformed and ignored by browsers
		if !yield(Create("meta").
			SetAttribute("name", "color-scheme").
			SetAttribute("content", "light dark")) {
			return
		}
		if !yield(Create("meta").
			SetAttribute("name", "format-detection").
			SetAttribute("content", "telephone=no")) {
			return
		}

		if !yield(Stylesheet(colorStylesheet)) {
			return
		}
		if !yield(Stylesheet(unitsStylesheet)) {
			return
		}
		if !yield(Stylesheet(pageStylesheet)) {
			return
		}
		if !yield(Stylesheet(atomicsStylesheet)) {
			return
		}
	}
}

// Page owns the head (title, meta, links), the configurable lang and
// the collected assets. WriteResponse delegates to the top-level
// function with the page root and collected assets: styles are
// inlined as <style> in the head, scripts as <script> at the end of
// the body, and script assets contribute digests to script-src.
//
// Collectors (AddStyle, AddScript) let a page gather assets as it is
// built. Placement mutates the root: render a page once.
type Page struct {
	Title  string
	Lang   string
	Root   Element
	Body   Element
	head   Element
	assets []*InlineAsset
}

func NewPage(title, lang string) *Page {
	root := DoctypeHtml().
		SetAttribute("id", "_top").
		SetAttribute("lang", lang)

	head := Create("head")
	head.Append(CreateText("title", title))
	// charset has a different shape (no name/content pair), so it
	// stays inline; the named metas go through AddMeta
	head.Append(Create("meta").
		SetAttribute("charset", "utf-8"))

	body := Create("body")

	root.Append(head)
	root.Append(body)

	p := &Page{
		Title: title,
		Lang:  lang,
		Root:  root,
		Body:  body,
		head:  head,
	}

	return p.
		AddMeta("viewport", "width=device-width,initial-scale=1.0").
		AddMeta("color-scheme", "light dark").
		AddMeta("format-detection", "telephone=no")
}

// AddStyle collects a stylesheet asset. It is inlined as <style> in
// the head by WriteResponse.
func (p *Page) AddStyle(asset *InlineAsset) *Page {
	p.assets = append(p.assets, asset)
	return p
}

// AddScript collects a script asset. It is inlined as <script> at
// the end of the body by WriteResponse, and its digest goes into
// script-src.
func (p *Page) AddScript(asset *InlineAsset) *Page {
	p.assets = append(p.assets, asset)
	return p
}

// AddMeta appends a <meta name="..." content="..."> to the head.
func (p *Page) AddMeta(name, content string) *Page {
	p.head.Append(Create("meta").
		SetAttribute("name", name).
		SetAttribute("content", content))
	return p
}

// WriteResponse renders the page fully, then sets headers and writes
// once, so a render error becomes a proper 500.
func (p *Page) WriteResponse(w http.ResponseWriter) error {
	return WriteResponse(w, p.Root, p.assets...)
}
