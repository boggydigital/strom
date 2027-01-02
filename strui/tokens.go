// Package strui is strom's UI layer: design tokens, atoms, molecules,
// and the predefined stylesheet they emit. strom is the object model;
// strui is the UI. strui depends on strom, never the reverse — strom
// stays a pure object model with no knowledge of CSS vocabulary.
//
// Token values live in Go, not CSS: Stylesheet writes them as :root
// custom properties (and prefers-color-scheme media blocks for
// colors), so every page's <style> is self-contained and
// deterministic. Because strom renders lazily (OnDemand children are
// generated at write time), the head can only carry predefined CSS —
// this token catalog and, later, the fixed atom vocabulary — while
// per-element dynamic styles ride inline on the elements themselves.
//
// Values are the current ones from styles/units.css and
// styles/colors.css, used as-is. Token variable names carry a
// two-letter kind prefix (Sz, Cl, Fs, Fw, Du) so kinds stay distinct
// at a glance in the flat package.
package strui

// Token kinds are distinct defined types over the same shape, so kinds
// stay apart at the call site — a Color where a Size is expected is a
// compile error. This mirrors the css value grammar's philosophy.

// Size is a spacing token. Value is a literal or a calc()/var()
// expression: the scale references itself, so overriding --s-n
// re-scales everything downstream.
type Size struct{ Name, Value string }

// Color is a color token. Light and Dark are emitted into
// prefers-color-scheme media blocks; static colors (White, Black, ...)
// set both to the same value, so every color follows the same path
// through the emitter.
type Color struct {
	Name        string
	Light, Dark string
}

// FontSize is a type-scale token.
type FontSize struct{ Name, Value string }

// FontWeight is a weight token (not theme-aware).
type FontWeight struct{ Name, Value string }

// Duration is a timing token (not theme-aware).
type Duration struct{ Name, Value string }

// Var is the custom-property reference used inside declarations:
// "var(--s-n)". This is the reference, not the value, so it is not
// redundant with string(v).
func (s Size) Var() string       { return "var(" + s.Name + ")" }
func (c Color) Var() string      { return "var(" + c.Name + ")" }
func (f FontSize) Var() string   { return "var(" + f.Name + ")" }
func (w FontWeight) Var() string { return "var(" + w.Name + ")" }
func (d Duration) Var() string   { return "var(" + d.Name + ")" }
