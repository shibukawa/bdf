package mml

import (
	"math/rand/v2"
	"strings"
	"testing"

	"golang.org/x/text/encoding/japanese"
	xunicode "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// TestDecodeAsXText decodes files with byte order marks and in Shift_JIS
// as x/text's decoders did (BOMOverride over UTF-8, Shift_JIS).
func TestDecodeAsXText(t *testing.T) {
	old := func(b []byte) string {
		switch {
		case strings.HasPrefix(string(b), "\xEF\xBB\xBF"), strings.HasPrefix(string(b), "\xFF\xFE"), strings.HasPrefix(string(b), "\xFE\xFF"):
			if d, _, err := transform.Bytes(xunicode.BOMOverride(xunicode.UTF8.NewDecoder()), b); err == nil {
				b = d
			}
		default:
			if d, err := japanese.ShiftJIS.NewDecoder().Bytes(b); err == nil {
				b = d
			}
		}
		s := strings.ToValidUTF8(string(b), "�")
		s = strings.ReplaceAll(s, "\r\n", "\n")
		return strings.ReplaceAll(s, "\r", "\n")
	}
	rng := rand.New(rand.NewPCG(61, 62))
	for range 20000 {
		b := []byte([]string{"\xEF\xBB\xBF", "\xFF\xFE", "\xFE\xFF", ""}[rng.IntN(4)])
		for range rng.IntN(12) {
			b = append(b, byte(rng.IntN(256)))
		}
		if len(b) > 0 && b[0] != 0xEF && b[0] != 0xFF && b[0] != 0xFE && isValid(b) {
			continue // UTF-8 without a mark is read as it is
		}
		if got, want := decode(b), old(b); got != want {
			t.Fatalf("% x: %+q, want %+q", b, got, want)
		}
	}
}

func isValid(b []byte) bool { return strings.ToValidUTF8(string(b), "") == string(b) }
