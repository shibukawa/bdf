package audio

import (
	"math/rand/v2"
	"reflect"
	"regexp"
	"testing"
)

// The scanners of LRC lyrics and chapter times are the regular
// expressions they replace.
func TestLyricScanners(t *testing.T) {
	stampsRE := regexp.MustCompile(`^(?:\s*\[\d{1,3}:\d{1,2}(?:[.:]\d{1,3})?\])+`)
	stampRE := regexp.MustCompile(`\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)
	wordRE := regexp.MustCompile(`<\d{1,3}:\d{1,2}(?:[.:]\d{1,3})?>`)
	tagRE := regexp.MustCompile(`^\[([A-Za-z_#]+):(.*)\]$`)
	chapterRE := regexp.MustCompile(`^(\d+):(\d+):(\d+)(?:\.(\d+))?$`)
	rng := rand.New(rand.NewPCG(95, 96))
	atoms := []string{"[", "]", "<", ">", ":", ".", "1", "12", "123", "1234", " ", "\t", "ar", "#", "la", "x", "\n", "é"}
	for range 300000 {
		var s string
		for range rng.IntN(10) {
			s += atoms[rng.IntN(len(atoms))]
		}
		prefix := stampsRE.FindString(s)
		stamps, n := lrcStamps(s)
		var want [][4]string
		for _, m := range stampRE.FindAllStringSubmatch(prefix, -1) {
			want = append(want, [4]string{m[0], m[1], m[2], m[3]})
		}
		if n != len(prefix) || !reflect.DeepEqual(stamps, want) {
			t.Fatalf("lrcStamps(%q) = %q %d, want %q %q", s, stamps, n, want, prefix)
		}
		if got, want := lrcWords(s), wordRE.ReplaceAllString(s, " "); got != want {
			t.Fatalf("lrcWords(%q) = %q, want %q", s, got, want)
		}
		m := tagRE.FindStringSubmatch(s)
		name, value, ok := lrcTag(s)
		if ok != (m != nil) || ok && (name != m[1] || value != m[2]) {
			t.Fatalf("lrcTag(%q) = %q %q %v, want %q", s, name, value, ok, m)
		}
		cm := chapterRE.FindStringSubmatch(s)
		got, ok := splitChapterTime(s)
		if ok != (cm != nil) || ok && !reflect.DeepEqual(got, cm) {
			t.Fatalf("splitChapterTime(%q) = %q %v, want %q", s, got, ok, cm)
		}
	}
}
