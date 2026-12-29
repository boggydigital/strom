package strom

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"iter"
	"net/http"
	"strings"
)

// WriteResponse renders root fully into a buffer BEFORE writing
// anything, then sets headers and writes once. A render error
// therefore surfaces before any byte reaches the client, so the
// caller can still send a proper 500.
//
// Use StreamResponse when buffering the whole page is unacceptable.
func WriteResponse(w http.ResponseWriter, root Element, scripts ...[]byte) error {

	if root.GetTagName() != htmlTagName {
		return errors.New("writing response requires html element")
	}

	if len(scripts) > 0 {
		if body := getBody(root); body != nil {
			body.Append(OnDemand(func() iter.Seq[Element] {
				return getScripts(scripts...)
			}))
		}
	}

	var buf bytes.Buffer
	if err := root.Write(&buf); err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	csp, err := contentSecurityPolicy(scripts...)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Security-Policy", csp)

	if _, err := w.Write(buf.Bytes()); err != nil {
		return err
	}

	return nil
}

// StreamResponse is the explicit streaming mode: headers are set and
// the body is streamed as it is rendered. The caller accepts that
// headers are already sent when a render error occurs mid-stream.
func StreamResponse(w http.ResponseWriter, root Element, scripts ...[]byte) error {

	if root.GetTagName() != htmlTagName {
		return errors.New("writing response requires html element")
	}

	if len(scripts) > 0 {
		if body := getBody(root); body != nil {
			body.Append(OnDemand(func() iter.Seq[Element] {
				return getScripts(scripts...)
			}))
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	csp, err := contentSecurityPolicy(scripts...)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Security-Policy", csp)

	return root.Write(w)
}

func getBody(root Element) Element {
	var body Element
	for body = range root.GetElementsByTagName(bodyTagName) {
		break
	}
	return body
}

func getScripts(scripts ...[]byte) iter.Seq[Element] {
	return func(yield func(Element) bool) {
		for _, script := range scripts {
			if !yield(Script(script)) {
				return
			}
		}
	}
}

// contentSecurityPolicy always emits script-src — 'none' when the page
// has no scripts — and joins directives without an empty leading
// slot, so the header never starts with ';'.
func contentSecurityPolicy(scripts ...[]byte) (string, error) {

	var scriptCsp string

	if len(scripts) > 0 {
		scriptDigests := make([]string, 0, len(scripts))

		for _, script := range scripts {

			sh, err := computeSha256(bytes.NewReader(script))
			if err != nil {
				return "", err
			}

			scriptDigests = append(scriptDigests, "'sha256-"+sh+"'")
		}

		scriptCsp = "script-src " + strings.Join(scriptDigests, " ")
	} else {
		scriptCsp = "script-src 'none'"
	}

	return strings.Join([]string{
		scriptCsp,
		"object-src 'none'",
		"frame-ancestors 'self'",
		"base-uri 'self'",
		"form-action 'self'",
	}, "; "), nil
}

func computeSha256(reader io.Reader) (string, error) {
	h := sha256.New()
	var err error
	if _, err = io.Copy(h, reader); err == nil {
		hs := h.Sum(nil)
		return base64.StdEncoding.EncodeToString(hs), nil
	}
	return "", err
}
