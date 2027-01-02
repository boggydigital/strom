package strom

import (
	"strings"
	"testing"
)

func TestAssetCSPDigest(t *testing.T) {
	js := NewScriptAsset([]byte("console.log(1);"))
	want := "'sha256-NcFG924SlHfGQGG8hFEeEJDz1NgFlxPmZj3Us1sfdkI='"
	if got := js.CspDigest(); got != want {
		t.Errorf("CSPDigest = %q, want %q", got, want)
	}
	// style assets also carry a digest (usable for style-src hashes)
	css := NewStyleAsset([]byte(".x { color: red; }"))
	if !strings.HasPrefix(css.CspDigest(), "'sha256-") {
		t.Errorf("style CSPDigest = %q", css.CspDigest())
	}
	// same content -> same digest, different content -> different
	a1 := NewStyleAsset([]byte("body { color: red; }"))
	a2 := NewStyleAsset([]byte("body { color: red; }"))
	a3 := NewStyleAsset([]byte("body { color: blue; }"))
	if a1.CspDigest() != a2.CspDigest() {
		t.Errorf("same content, different digest")
	}
	if a1.CspDigest() == a3.CspDigest() {
		t.Errorf("different content, same digest")
	}
}
