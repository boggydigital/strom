package strom

import (
	"errors"
	"iter"
	"net/http"
	"strings"
)

// WriteResponse streams the page: root-tag and asset-placement
// checks run first (so those errors surface before anything is
// written), then headers are set and the body is streamed as it is
// rendered — no buffering, so OnDemand children stream lazily and
// large pages do not need to fit in memory.
//
// Assets are inlined automatically: style assets become <style> in
// the head, script assets become <script> at the end of the body.
// Script assets contribute 'sha256-...' digests to script-src,
// authorizing the inlined scripts. strom is self-contained: build a
// tree, write the response, done — no handler registration, no
// external files.
//
// A render error mid-stream is returned to the caller, but headers
// and any already-rendered output have gone out: the trade for
// streaming is that such errors cannot become a clean 500. They are
// deterministic content mistakes (reserved attributes, raw-content
// breakouts) that tests catch on first run.
func WriteResponse(w http.ResponseWriter, root Element, assets ...*InlineAsset) error {

	if root.GetTagName() != htmlTagName {
		return errors.New("writing response requires html element")
	}

	if err := placeAssets(root, assets...); err != nil {
		return err
	}

	setResponseHeaders(w, assets...)

	return root.Write(w)
}

// placeAssets appends lazy OnDemand children to the head and body
// elements: styles as <style> in the head, scripts as <script> at
// the end of the body. The asset elements are generated at write
// time, so the tree stays lean until the response streams. It
// mutates root: render a page once.
func placeAssets(root Element, assets ...*InlineAsset) error {

	var head, body Element

	for head = range root.GetElementsByTagName(headTagName) {
		break
	}

	for body = range root.GetElementsByTagName(bodyTagName) {
		break
	}

	if head == nil || body == nil {
		return errors.New("writing response requires head and body elements")
	}

	var styles, scripts []*InlineAsset
	for _, asset := range assets {
		switch asset.kind {
		case styleAsset:
			styles = append(styles, asset)
		case scriptAsset:
			scripts = append(scripts, asset)
		default:
			// do nothings
		}
	}

	if len(styles) > 0 {
		head.Append(OnDemand(func() iter.Seq[Element] {
			return func(yield func(Element) bool) {
				for _, asset := range styles {
					if !yield(Stylesheet(asset.Content)) {
						return
					}
				}
			}
		}))
	}

	if len(scripts) > 0 {
		body.Append(OnDemand(func() iter.Seq[Element] {
			return func(yield func(Element) bool) {
				for _, asset := range scripts {
					if !yield(Script(asset.Content)) {
						return
					}
				}
			}
		}))
	}

	return nil
}

func setResponseHeaders(w http.ResponseWriter, assets ...*InlineAsset) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", contentSecurityPolicy(assets...))
}

// contentSecurityPolicy always emits script-src — 'none' when there
// are no script assets. A 'sha256-...' digest authorizes the inline
// script whose content hashes to it, so each collected script asset
// is authorized by its own digest.
func contentSecurityPolicy(assets ...*InlineAsset) string {
	var digests []string
	for _, asset := range assets {
		if asset.kind == scriptAsset {
			digests = append(digests, asset.CspDigest())
		}
	}

	var scriptCsp string
	if len(digests) > 0 {
		scriptCsp = "script-src " + strings.Join(digests, " ")
	} else {
		scriptCsp = "script-src 'none'"
	}

	return strings.Join([]string{
		scriptCsp,
		"object-src 'none'",
		"frame-ancestors 'self'",
		"base-uri 'self'",
		"form-action 'self'",
	}, "; ")
}
