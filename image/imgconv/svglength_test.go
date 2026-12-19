package imgconv

import (
	"math/rand/v2"
	"regexp"
	"testing"
)

// splitLength is the regular expression it replaces.
func TestSplitLength(t *testing.T) {
	re := regexp.MustCompile(`^\s*([+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?)\s*([A-Za-z%]*)\s*$`)
	rng := rand.New(rand.NewPCG(41, 42))
	atoms := []string{"1", "23", ".", "+", "-", "e", "E", "px", "em", "%", " ", "\t", "\v", "x", "5"}
	for range 200000 {
		var s string
		for range rng.IntN(8) {
			s += atoms[rng.IntN(len(atoms))]
		}
		m := re.FindStringSubmatch(s)
		n, u, ok := splitLength(s)
		if ok != (m != nil) || ok && (n != m[1] || u != m[2]) {
			t.Fatalf("%q: %q %q %v, want %q", s, n, u, ok, m)
		}
	}
}
