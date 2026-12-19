package kicad

import (
	"math/rand/v2"
	"regexp"
	"testing"
)

// replaceTextVars and unescape are the regular expressions they replace.
func TestTextScanners(t *testing.T) {
	vars := regexp.MustCompile(`\$\{([^{}]*)\}`)
	esc := regexp.MustCompile(`\{(dblquote|quote|lt|gt|backslash|slash|bar|comma|colon|space|dollar|tab|return|brace)\}`)
	rng := rand.New(rand.NewPCG(91, 92))
	atoms := []string{"$", "{", "}", "${", "A", "REV", "quote", "dblquote", "brace", "x", " ", "lt", "{quote}", "${A}"}
	f := func(m string) string { return "<" + m + ">" }
	for range 200000 {
		var s string
		for range rng.IntN(8) {
			s += atoms[rng.IntN(len(atoms))]
		}
		if got, want := replaceTextVars(s, f), vars.ReplaceAllStringFunc(s, f); got != want {
			t.Fatalf("replaceTextVars(%q) = %q, want %q", s, got, want)
		}
		want := esc.ReplaceAllStringFunc(s, func(m string) string { return escapes[m[1:len(m)-1]] })
		if got := unescape(s); got != want {
			t.Fatalf("unescape(%q) = %q, want %q", s, got, want)
		}
	}
}
