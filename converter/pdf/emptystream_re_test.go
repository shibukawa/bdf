package pdf

import (
	"math/rand/v2"
	"regexp"
	"testing"
)

// The scanners of emptystream.go are the regular expressions they replace.
func TestEmptyStreamScanners(t *testing.T) {
	const space = `[\x00\t\n\f\r ]`
	objHeader := regexp.MustCompile(`[0-9]+` + space + `+[0-9]+` + space + `+obj`)
	length := regexp.MustCompile(`/Length` + space + `+(([0-9]+)(?:` + space + `+[0-9]+` + space + `+R)?)`)
	clear := regexp.MustCompile(`/Type` + space + `*/XRef|/Crypt`)
	rng := rand.New(rand.NewPCG(31, 32))
	atoms := []string{"1", "12", "0", " ", "\n", "\r\n", "\x00", "\t", "obj", "ob", "j", "R", "/Length", "/Length1", "/Type", "/XRef", "/Crypt", "/X", "<<", ">>", "a", "/"}
	for range 200000 {
		var b []byte
		for range rng.IntN(14) {
			b = append(b, atoms[rng.IntN(len(atoms))]...)
		}
		want := -1
		if all := objHeader.FindAllIndex(b, -1); all != nil {
			want = all[len(all)-1][1]
		}
		if got := lastObjHeader(b); got != want {
			t.Fatalf("lastObjHeader(%q) = %d, want %d", b, got, want)
		}
		m := length.FindSubmatchIndex(b)
		from, to, number, ok := streamLength(b)
		if ok != (m != nil) || ok && (from != m[2] || to != m[3] || number != m[5]) {
			t.Fatalf("streamLength(%q) = %d %d %d %v, want %v", b, from, to, number, ok, m)
		}
		if got := clearStream(b); got != clear.Match(b) {
			t.Fatalf("clearStream(%q) = %v", b, got)
		}
	}
}
