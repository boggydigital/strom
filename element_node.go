package strom

import (
	"bytes"
	"errors"
	"io"
	"iter"
	"slices"
	"strings"

	"github.com/boggydigital/strom/vars/atoms"
)

const (
	openingAngleBracket = "<"
	closingAngleBracket = ">"
	forwardSlash        = "/"
	equalSign           = "="
	colon               = ":"
	semicolon           = ";"
	singleSpace         = " "

	commentPrefix     = "<!--"
	commentSuffix     = "-->"
	docTypeHtmlPrefix = "<!doctype html>"

	classAttributeName = "class"
	styleAttributeName = "style"
	idAttributeName    = "id"

	htmlTagName   = "html"
	bodyTagName   = "body"
	styleTagName  = "style"
	scriptTagName = "script"
)

// voidTags never get closing tags.
var voidTags = map[string]struct{}{
	"area":   {},
	"base":   {},
	"br":     {},
	"col":    {},
	"embed":  {},
	"hr":     {},
	"img":    {},
	"input":  {},
	"link":   {},
	"meta":   {},
	"param":  {},
	"source": {},
	"track":  {},
	"wbr":    {},
}

// attribute is one name/value pair. Attributes are stored in an
// insertion-ordered slice, never a map, so rendering is deterministic.
type attribute struct {
	name  string
	value string
}

// elementNode is the concrete Element.
//
// Threading: element trees are built and rendered by a single goroutine
// per request. There are no mutexes; concurrent renders of separate
// trees are safe, concurrent mutation of one tree is not.
type elementNode struct {
	tagName             string
	textContent         []byte
	rawTextContent      bool
	classes             []string // insertion-ordered, deduplicated
	attributes          []attribute
	styles              []string // insertion-ordered
	prefix              []byte
	suffix              []byte
	children            []Element
	getChildrenDelegate func() iter.Seq[Element]
}

type Element interface {
	SetTextContent(textContent string) Element
	SetRawTextContent(textContent string) Element
	AddAtom(atoms ...atoms.Atom) Element
	AddClass(classes ...string) Element
	HasClass(classes ...string) bool
	GetTagName() string
	GetAttribute(name string) string
	SetAttribute(attrs ...string) Element
	SetStyle(styles ...string) Element
	Append(nodes ...Element) Element
	GetElementById(id string) Element
	GetElementsByTagName(tagName string) iter.Seq[Element]
	GetElementsByClassName(classes ...string) iter.Seq[Element]
	Write(w io.Writer) error
}

func (en *elementNode) SetTextContent(textContent string) Element {
	en.textContent = []byte(textContent)
	en.rawTextContent = false
	return en
}

// SetRawTextContent sets text content that is written verbatim, for
// trusted markup only. Untrusted content must go through
// SetTextContent, which escapes on write.
func (en *elementNode) SetRawTextContent(textContent string) Element {
	en.textContent = []byte(textContent)
	en.rawTextContent = true
	return en
}

func (en *elementNode) AddAtom(atoms ...atoms.Atom) Element {
	for _, at := range atoms {
		en.AddClass(at.Class())
	}
	return en
}

func (en *elementNode) AddClass(classes ...string) Element {
	for _, class := range classes {
		if !slices.Contains(en.classes, class) {
			en.classes = append(en.classes, class)
		}
	}
	return en
}

func (en *elementNode) HasClass(classes ...string) bool {
	for _, class := range classes {
		if !slices.Contains(en.classes, class) {
			return false
		}
	}
	return true
}

func (en *elementNode) GetTagName() string {
	return en.tagName
}

func (en *elementNode) SetStyle(styles ...string) Element {
	en.styles = append(en.styles, styles...)
	return en
}

func (en *elementNode) GetAttribute(name string) string {
	for _, attr := range en.attributes {
		if attr.name == name {
			return attr.value
		}
	}
	return ""
}

// SetAttribute keeps the original variadic semantics:
// 0 args: no-op; 1 arg: empty (boolean) attribute;
// 2+: all but the last are names, the last is the value.
func (en *elementNode) SetAttribute(attrs ...string) Element {
	if len(attrs) == 0 {
		return en
	}

	value := ""
	names := attrs
	if len(attrs) > 1 {
		value = attrs[len(attrs)-1]
		names = attrs[:len(attrs)-1]
	}

	for _, name := range names {
		en.setAttribute(name, value)
	}
	return en
}

// setAttribute replaces an existing attribute in place (insertion
// order is preserved) or appends a new one.
func (en *elementNode) setAttribute(name, value string) {
	for i := range en.attributes {
		if en.attributes[i].name == name {
			en.attributes[i] = attribute{name: name, value: value}
			return
		}
	}
	en.attributes = append(en.attributes, attribute{name: name, value: value})
}

func (en *elementNode) Append(nodes ...Element) Element {
	en.children = append(en.children, nodes...)
	return en
}

func (en *elementNode) GetElementById(id string) Element {
	for child := range en.iterChildren() {
		if cid := child.GetAttribute(idAttributeName); cid == id {
			return child
		}
		if el := child.GetElementById(id); el != nil {
			return el
		}
	}
	return nil
}

func (en *elementNode) GetElementsByTagName(tagName string) iter.Seq[Element] {
	return func(yield func(Element) bool) {
		for child := range en.iterChildren() {
			if child.GetTagName() == tagName {
				if !yield(child) {
					return
				}
			}
			for match := range child.GetElementsByTagName(tagName) {
				if !yield(match) {
					return
				}
			}
		}
	}
}

func (en *elementNode) GetElementsByClassName(classes ...string) iter.Seq[Element] {
	return func(yield func(element Element) bool) {
		for child := range en.iterChildren() {
			if child.HasClass(classes...) {
				if !yield(child) {
					return
				}
			}
			for match := range child.GetElementsByClassName(classes...) {
				if !yield(match) {
					return
				}
			}
		}
	}
}

func (en *elementNode) iterChildren() iter.Seq[Element] {
	if en.getChildrenDelegate != nil {
		return en.getChildrenDelegate()
	}
	return slices.Values(en.children)
}

func writeAttribute(w io.Writer, name, value string) error {
	_, err := w.Write([]byte(singleSpace + name + equalSign + `"` + escapeAttr(value) + `"`))
	return err
}

// writeRawText writes the content of script/style elements. Content is
// raw, but it must not contain the element's own closing tag.
func writeRawText(w io.Writer, tagName string, content []byte) error {
	needle := "</" + strings.ToLower(tagName)
	if bytes.Contains(bytes.ToLower(content), []byte(needle)) {
		return errors.New("raw text content contains " + needle + " closing sequence")
	}
	_, err := w.Write(content)
	return err
}

// Write renders this node. All write errors propagate.
//
// Writing an element node is a sequence of:
//  1. prefix (e.g. `<!--` for comments)
//  2. `<tagName`
//  3. classes (` class="class1 class2"`, insertion order)
//  4. inline styles (` style="color:purple; height:1rem"`)
//  5. attributes (` attr="value"`, insertion order, double-quoted,
//     escaped; reserved class/style rejected in ALL cases)
//  6. `>`
//  7. text content (escaped, unless raw)
//  8. children or deferred children
//  9. `</tagName>` (never for void elements)
//  10. suffix (e.g. `-->` for comments)
func (en *elementNode) Write(w io.Writer) error {

	// 1
	if en.prefix != nil {
		if _, err := w.Write(en.prefix); err != nil {
			return err
		}
	}

	switch en.tagName {
	case "":
		if len(en.classes) > 0 || len(en.styles) > 0 || len(en.attributes) > 0 || len(en.textContent) > 0 {
			return errors.New("transparent container doesn't support classes, styles, attributes of textContent")
		}
		// do nothing
	default:
		// 2
		if _, err := w.Write([]byte(openingAngleBracket + en.tagName)); err != nil {
			return err
		}

		// 3
		if len(en.classes) > 0 {
			if err := writeAttribute(w, classAttributeName, strings.Join(en.classes, singleSpace)); err != nil {
				return err
			}
		}

		// 4
		if len(en.styles) > 0 {
			if err := writeAttribute(w, styleAttributeName, strings.Join(en.styles, semicolon+singleSpace)); err != nil {
				return err
			}
		}

		// 5 — the reserved-attribute check runs in ALL cases, not only
		// when classes exist
		for _, attr := range en.attributes {
			if attr.name == classAttributeName || attr.name == styleAttributeName {
				return errors.New("reserved attribute " + attr.name)
			}
			if err := CheckURL(attr.name, attr.value); err != nil {
				return err
			}
			if attr.value == "" {
				// boolean attribute
				if _, err := w.Write([]byte(singleSpace + attr.name)); err != nil {
					return err
				}
				continue
			}
			if err := writeAttribute(w, attr.name, attr.value); err != nil {
				return err
			}
		}

		// 6
		if _, err := w.Write([]byte(closingAngleBracket)); err != nil {
			return err
		}

		// 7
		if len(en.textContent) > 0 {
			if en.rawTextContent {
				if err := writeRawText(w, en.tagName, en.textContent); err != nil {
					return err
				}
			} else if _, err := w.Write([]byte(escapeText(string(en.textContent)))); err != nil {
				return err
			}
		}
	}

	// 8
	for child := range en.iterChildren() {
		if err := child.Write(w); err != nil {
			return err
		}
	}

	// 9 — never for void elements
	if en.tagName != "" {
		if _, ok := voidTags[en.tagName]; !ok {
			if _, err := w.Write([]byte(openingAngleBracket + forwardSlash + en.tagName + closingAngleBracket)); err != nil {
				return err
			}
		}
	}

	// 10
	if en.suffix != nil {
		if _, err := w.Write(en.suffix); err != nil {
			return err
		}
	}

	return nil
}

func Create(tagName string, atoms ...atoms.Atom) Element {
	en := &elementNode{
		tagName: tagName,
	}

	return en.AddAtom(atoms...)
}

func CreateText(tagName, textContent string, atoms ...atoms.Atom) Element {
	en := &elementNode{
		tagName:     tagName,
		textContent: []byte(textContent),
	}

	return en.AddAtom(atoms...)
}

// Comment creates an HTML comment. It takes the comment TEXT (the old
// API took a tag name and produced broken output like
// `<!--span-->text-->`). The text is neutralized for '--' and '>' so
// it cannot break out of the comment.
func Comment(text string) Element {
	return &elementNode{
		prefix: []byte(commentPrefix + escapeComment(text)),
		suffix: []byte(commentSuffix),
	}
}

func OnDemand(getChildrenDelegate func() iter.Seq[Element]) Element {
	return &elementNode{
		getChildrenDelegate: getChildrenDelegate,
	}
}

func DoctypeHtml() Element {
	return &elementNode{
		tagName: htmlTagName,
		prefix:  []byte(docTypeHtmlPrefix),
	}
}

// DoctypeHml is a deprecated misspelling of DoctypeHtml, kept for
// compatibility.
func DoctypeHml() Element {
	return DoctypeHtml()
}

func Stylesheet(content []byte) Element {
	return &elementNode{
		tagName:        styleTagName,
		textContent:    content,
		rawTextContent: true,
	}
}

func Script(content []byte) Element {
	scriptNode := &elementNode{
		tagName:        scriptTagName,
		textContent:    content,
		rawTextContent: true,
	}

	scriptNode.SetAttribute("async")

	return scriptNode
}
