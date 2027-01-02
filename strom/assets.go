package strom

import (
	"crypto/sha256"
	"encoding/base64"
)

// assetKind distinguishes stylesheets from scripts.
type assetKind string

const (
	styleAsset  assetKind = "css"
	scriptAsset assetKind = "js"
)

// InlineAsset is immutable content collected during page construction (Page
// collectors or the app's own bookkeeping) and passed to
// WriteResponse, which inlines it: styles as <style> in the head,
// scripts as <script> at the end of the body, folding script digests
// into the CSP. strom is self-contained — build a tree, write the
// response, done: no handler registration, no external files. There
// is no process-global state.
type InlineAsset struct {
	Content []byte
	kind    assetKind
	// sum is the single source of truth: CspDigest is a pure
	// derivation of it, so it can never disagree with Content.
	sum [sha256.Size]byte
}

// NewStyleAsset creates a stylesheet asset, inlined as <style> in
// the head.
func NewStyleAsset(content []byte) *InlineAsset {
	return newAsset(styleAsset, content)
}

// NewScriptAsset creates a script asset, inlined as <script> at the
// end of the body, with its digest folded into script-src.
func NewScriptAsset(content []byte) *InlineAsset {
	return newAsset(scriptAsset, content)
}

func newAsset(kind assetKind, content []byte) *InlineAsset {
	return &InlineAsset{
		kind:    kind,
		Content: content,
		sum:     sha256.Sum256(content),
	}
}

// CspDigest returns the 'sha256-<base64>' source entry for this
// asset's content. For script assets it goes into script-src,
// authorizing the inlined script.
func (a *InlineAsset) CspDigest() string {
	return "'sha256-" + base64.StdEncoding.EncodeToString(a.sum[:]) + "'"
}
