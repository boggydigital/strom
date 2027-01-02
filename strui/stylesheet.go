package strui

import (
	"strings"
	"sync"
)

var (
	stylesheetOnce sync.Once
	stylesheetCSS  string
	stylesheetErr  error
)

// Stylesheet returns the predefined CSS for a page's <style>: the token
// catalog as :root custom properties, colors as prefers-color-scheme
// media blocks, and color-scheme. This is the OnDemand-safe head
// content — predefined and known at build time, not dependent on any
// particular page's tree. Wrap the returned string for inlining with
// strom.NewStyleAsset([]byte(css)).
//
// The output is a single compact string with no layout whitespace: it
// is generated, so the browser formats it in DevTools and intermediate
// output can be prettified on demand. Tokens are emitted in catalog
// order, so identical input yields identical bytes (golden-testable).
// Because the catalog is fixed, the string is built once and memoized
// — later calls return the cached result.
func Stylesheet() (string, error) {
	stylesheetOnce.Do(func() {
		stylesheetCSS, stylesheetErr = buildStylesheet()
	})
	return stylesheetCSS, stylesheetErr
}

func buildStylesheet() (string, error) {
	var b strings.Builder

	if _, err := b.WriteString(":root{"); err != nil {
		return "", err
	}
	for _, s := range sizeTokens {
		if _, err := b.WriteString(s.Name + ":" + s.Value + ";"); err != nil {
			return "", err
		}
	}
	for _, f := range fontSizeTokens {
		if _, err := b.WriteString(f.Name + ":" + f.Value + ";"); err != nil {
			return "", err
		}
	}
	for _, w := range fontWeightTokens {
		if _, err := b.WriteString(w.Name + ":" + w.Value + ";"); err != nil {
			return "", err
		}
	}
	for _, d := range durationTokens {
		if _, err := b.WriteString(d.Name + ":" + d.Value + ";"); err != nil {
			return "", err
		}
	}
	if _, err := b.WriteString("color-scheme:light dark;}"); err != nil {
		return "", err
	}

	if err := colorScheme(&b, "light", func(c Color) string { return c.Light }); err != nil {
		return "", err
	}
	if err := colorScheme(&b, "dark", func(c Color) string { return c.Dark }); err != nil {
		return "", err
	}

	if err := writeAtomLayer(&b); err != nil {
		return "", err
	}

	return b.String(), nil
}

func colorScheme(b *strings.Builder, scheme string, pick func(Color) string) error {
	if _, err := b.WriteString("@media(prefers-color-scheme:" + scheme + "){:root{"); err != nil {
		return err
	}
	for _, c := range colorTokens {
		if _, err := b.WriteString(c.Name + ":" + pick(c) + ";"); err != nil {
			return err
		}
	}
	if _, err := b.WriteString("}}"); err != nil {
		return err
	}
	return nil
}
