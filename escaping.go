package strom

import "strings"

// Raw marks content that must be written verbatim (stylesheets, scripts,
// trusted markup). Wrapping is explicit: nothing is raw by default.
//
// Go note: element text content is escaped unless the node was created
// with Stylesheet/Script or SetRawTextContent was used.
type Raw string

// escapeText escapes text content. Only & < > are special in text
// content; quotes are left alone deliberately so output matches the
// Python prototype's golden strings.
func escapeText(value string) string {
	value = strings.ReplaceAll(value, "&", "&amp;")
	value = strings.ReplaceAll(value, "<", "&lt;")
	value = strings.ReplaceAll(value, ">", "&gt;")
	return value
}

// escapeAttr escapes an attribute value. Attribute values are ALWAYS
// written inside double quotes, so a quote in the value can never
// break out of the attribute.
func escapeAttr(value string) string {
	value = strings.ReplaceAll(value, "&", "&amp;")
	value = strings.ReplaceAll(value, `"`, "&quot;")
	value = strings.ReplaceAll(value, "<", "&lt;")
	value = strings.ReplaceAll(value, ">", "&gt;")
	return value
}

// escapeComment neutralizes comment terminators. Entities are not
// decoded inside comments, so the only safe fix is to remove the
// sequences that can end a comment: '--' and '>'. Removing all '>'
// guarantees no '-->' can form even if a '--' pair survives.
func escapeComment(value string) string {
	value = strings.ReplaceAll(value, "--", "-")
	value = strings.ReplaceAll(value, ">", "")
	return value
}

// urlAttributes are the attributes whose values are URLs.
var urlAttributes = map[string]struct{}{
	"href":       {},
	"src":        {},
	"action":     {},
	"formaction": {},
	"cite":       {},
	"background": {},
	"xlink:href": {},
}

// allowedURLSchemes are the schemes allowed in URL attributes.
// Anything with a scheme outside this set is rejected. Values without
// a scheme are relative URLs and are fine.
var allowedURLSchemes = map[string]struct{}{
	"http":   {},
	"https":  {},
	"mailto": {},
	"tel":    {},
	"ftp":    {},
	"ftps":   {},
}

// dataImageTypes are the data: types allowed (images only).
var dataImageTypes = map[string]struct{}{
	"image/png":     {},
	"image/jpeg":    {},
	"image/gif":     {},
	"image/webp":    {},
	"image/svg+xml": {},
	"image/avif":    {},
}

// UnsafeURLError reports a disallowed scheme in a URL-bearing attribute.
type UnsafeURLError struct {
	Name   string
	Scheme string
}

func (e *UnsafeURLError) Error() string {
	return "unsafe URL scheme " + e.Scheme + " in attribute " + e.Name
}

// CheckURL validates a URL-bearing attribute value. It is called from
// the attribute write path so SetAttribute stays fluent.
//
// Browsers strip ASCII tab/newline/control characters from URLs before
// parsing the scheme, so "java\nscript:alert(1)" is javascript:. We do
// the same before checking.
func CheckURL(name, value string) error {
	if _, ok := urlAttributes[name]; !ok {
		return nil
	}

	// strip control and whitespace characters, like browsers do
	cleaned := make([]byte, 0, len(value))
	for i := 0; i < len(value); i++ {
		if value[i] > 0x20 {
			cleaned = append(cleaned, value[i])
		}
	}
	s := string(cleaned)

	colon := strings.IndexByte(s, ':')
	if colon < 1 {
		return nil // no scheme: relative URL, fragment, query
	}
	if !isScheme(s[:colon]) {
		return nil // colon not part of a scheme (e.g. "x/y:z")
	}
	scheme := strings.ToLower(s[:colon])

	if _, ok := allowedURLSchemes[scheme]; ok {
		return nil
	}
	if scheme == "data" {
		rest := s[colon+1:]
		if c := strings.IndexAny(rest, ",;"); c >= 0 {
			rest = rest[:c]
		}
		if _, ok := dataImageTypes[strings.ToLower(strings.TrimSpace(rest))]; ok {
			return nil
		}
	}
	return &UnsafeURLError{Name: name, Scheme: scheme}
}

// isScheme reports whether s is a valid URL scheme prefix: an ASCII
// letter followed by letters, digits, '+', '-' or '.'.
func isScheme(s string) bool {
	if len(s) == 0 || !isASCIILetter(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !isASCIILetter(c) && !isASCIIDigit(c) && c != '+' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isASCIIDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
