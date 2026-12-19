package hpgl

import (
	"math/rand/v2"
	"regexp"
	"testing"
)

// pjlJobName is the regular expression it replaces.
func TestPJLJobName(t *testing.T) {
	re := regexp.MustCompile(`(?i)\bNAME\s*=\s*(?:"([^"]*)"|(\S+))`)
	rng := rand.New(rand.NewPCG(93, 94))
	atoms := []string{"NAME", "name", "Name", "X", "_", "=", " ", "\t", `"`, "job", "@PJL JOB ", "é", "\v"}
	for range 200000 {
		var s string
		for range rng.IntN(9) {
			s += atoms[rng.IntN(len(atoms))]
		}
		m := re.FindStringSubmatch(s)
		got, ok := pjlJobName(s)
		if ok != (m != nil) || ok && got != m[1]+m[2] {
			t.Fatalf("%q: %q %v, want %q", s, got, ok, m)
		}
	}
}
