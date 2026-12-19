package webdoc

import (
	"math/rand/v2"
	"reflect"
	"regexp"
	"testing"
)

// urlRefs is the regular expression it replaces.
func TestURLRefs(t *testing.T) {
	re := regexp.MustCompile(`url\(\s*['"]?#([^'")\s]+)['"]?\s*\)`)
	rng := rand.New(rand.NewPCG(43, 44))
	atoms := []string{"url(", "#", "g", "id-1", ")", "'", `"`, " ", "\n", "url", "(", ";", "\v"}
	for range 200000 {
		var s string
		for range rng.IntN(10) {
			s += atoms[rng.IntN(len(atoms))]
		}
		var want []string
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			want = append(want, m[1])
		}
		if got := urlRefs(s); !reflect.DeepEqual(got, want) {
			t.Fatalf("%q: %q, want %q", s, got, want)
		}
	}
}
