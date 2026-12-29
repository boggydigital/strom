package strom

import (
	_ "embed"
	"iter"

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
func RootBody(title string, bodyAtoms ...atoms.Atom) (root Element, body Element) {
	return RootBodyLang(title, "en", bodyAtoms...)
}

// RootBodyLang is RootBody with a configurable document language.
func RootBodyLang(title, lang string, bodyAtoms ...atoms.Atom) (root Element, body Element) {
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
