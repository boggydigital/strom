package strom

// Atom is a single styling unit that contributes one class to an element
// via AddAtom. strom defines this minimal interface; the UI layer
// (strui) implements it structurally — any type with a Class() string
// method satisfies it — so strom never imports strui and stays a pure
// object model with no knowledge of CSS vocabulary.
type Atom interface {
	Class() string
}
