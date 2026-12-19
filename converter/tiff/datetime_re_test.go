package tiff

import (
	"math/rand/v2"
	"reflect"
	"regexp"
	"testing"
)

// splitDateTime is the regular expression it replaces.
func TestSplitDateTime(t *testing.T) {
	re := regexp.MustCompile(`^(\d{4}):(\d{2}):(\d{2}) (\d{2}):(\d{2}):(\d{2})$`)
	rng := rand.New(rand.NewPCG(99, 100))
	for i := range 100000 {
		b := []byte("2024:01:02 03:04:05")
		if i > 0 {
			for range rng.IntN(3) + 1 {
				b[rng.IntN(len(b))] = ":0 9x\n"[rng.IntN(6)]
			}
			if rng.IntN(5) == 0 {
				b = b[:rng.IntN(len(b))]
			}
		}
		want := re.FindStringSubmatch(string(b))
		got, ok := splitDateTime(string(b))
		if ok != (want != nil) || ok && !reflect.DeepEqual(got, want) {
			t.Fatalf("%q: %q %v, want %q", b, got, ok, want)
		}
	}
}
