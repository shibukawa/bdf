package xmp

import (
	"math/rand/v2"
	"reflect"
	"regexp"
	"testing"
)

// splitDate is the regular expression it replaces: on dates of every form,
// and on them with a few bytes changed, added or taken out.
func TestSplitDate(t *testing.T) {
	re := regexp.MustCompile(`^(\d{4})(?:[-:](\d{2})(?:[-:](\d{2})(?:[T ](\d{2}):(\d{2})(?::(\d{2})(\.\d+)?)?\s*(Z|[+-]\d{2}:?\d{2})?)?)?)?$`)
	rng := rand.New(rand.NewPCG(97, 98))
	forms := []string{"2026", "2026-09", "2026:09", "2026-09-01", "2026:09:01", "2026-09-01T10:20", "2026-09-01 10:20",
		"2026-09-01T10:20:30", "2026-09-01T10:20:30.25", "2026-09-01T10:20Z", "2026-09-01T10:20:30+09:00",
		"2026-09-01T10:20:30.125 -0500", "2026:09:01 10:20:30", "2026-09-01T10:20 Z"}
	const alphabet = "0123456789-:T .Z+x\t"
	matched := 0
	for i := range 300000 {
		b := []byte(forms[rng.IntN(len(forms))])
		if i%4 != 0 {
			for range rng.IntN(3) + 1 {
				k := rng.IntN(len(b) + 1)
				switch c := alphabet[rng.IntN(len(alphabet))]; rng.IntN(3) {
				case 0:
					if k < len(b) {
						b[k] = c
					}
				case 1:
					b = append(b[:k], append([]byte{c}, b[k:]...)...)
				default:
					if k < len(b) {
						b = append(b[:k], b[k+1:]...)
					}
				}
			}
		}
		s := string(b)
		want := re.FindStringSubmatch(s)
		got, ok := splitDate(s)
		if ok != (want != nil) || ok && !reflect.DeepEqual(got, want) {
			t.Fatalf("%q: %q %v, want %q", s, got, ok, want)
		}
		if ok {
			matched++
		}
	}
	if matched < 50000 {
		t.Fatalf("only %d dates matched: the test does not reach the forms", matched)
	}
}
