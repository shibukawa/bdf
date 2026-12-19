package csv

import (
	"math/rand/v2"
	"regexp"
	"testing"
)

// The shapes of values are the regular expressions they replace.
func TestValueShapes(t *testing.T) {
	res := []struct {
		re *regexp.Regexp
		f  func(string) bool
	}{
		{regexp.MustCompile(`^[+-]?(0|[1-9][0-9]{0,17})$`), isIntShape},
		{regexp.MustCompile(`^[+-]?((0|[1-9][0-9]*)(\.[0-9]*)?|\.[0-9]+)([eE][+-]?[0-9]+)?$`), isNumberShape},
		{regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`), isDateShape},
		{regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}[T ][0-9]{2}:[0-9]{2}(:[0-9]{2}(\.[0-9]+)?)?(Z|[+-][0-9]{2}:?[0-9]{2})?$`), isDateTimeShape},
	}
	rng := rand.New(rand.NewPCG(51, 52))
	atoms := []string{"0", "1", "9", "12", "2024", "-", "+", ".", "e", "E", ":", "T", " ", "Z", "x", "\n", "123456789"}
	seeds := []string{"2024-01-02", "2024-01-02T03:04", "2024-01-02 03:04:05.678+09:00", "2024-01-02T03:04:05Z", "123456789012345678", "1234567890123456789", "-0.5e+3", ".5", "1."}
	for i := range 400000 {
		var s string
		if i%3 == 0 {
			s = seeds[rng.IntN(len(seeds))]
			if rng.IntN(2) == 0 && len(s) > 0 {
				k := rng.IntN(len(s))
				s = s[:k] + atoms[rng.IntN(len(atoms))] + s[k+rng.IntN(2):]
			}
		} else {
			for range rng.IntN(8) {
				s += atoms[rng.IntN(len(atoms))]
			}
		}
		for j, r := range res {
			if r.f(s) != r.re.MatchString(s) {
				t.Fatalf("shape %d of %q: %v", j, s, r.f(s))
			}
		}
	}
}
