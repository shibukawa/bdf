package webdoc

import (
	"errors"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/transform"
)

// windows1252 is windows-1252 as golang.org/x/text/encoding/charmap has it
// (charmap.Windows1252), for nil Charsets: the charmap package links all
// of its code pages. It is Latin-1 but for 0x80 to 0x9F (high1252).
var windows1252 encoding.Encoding = win1252{}

// high1252 are what 0x80 to 0x9F decode to; U+FFFD for the five that
// windows-1252 leaves unassigned, as charmap decodes them.
var high1252 = [32]rune{
	0x20AC, 0xFFFD, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0xFFFD, 0x017D, 0xFFFD,
	0xFFFD, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0xFFFD, 0x017E, 0x0178,
}

var errUnencodable = errors.New("webdoc: a character windows-1252 does not have")

type win1252 struct{}

func (win1252) NewDecoder() *encoding.Decoder { return &encoding.Decoder{Transformer: dec1252{}} }

func (win1252) NewEncoder() *encoding.Encoder { return &encoding.Encoder{Transformer: enc1252{}} }

type dec1252 struct{ transform.NopResetter }

func (dec1252) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {
	for nSrc < len(src) {
		b := src[nSrc]
		r := rune(b)
		if 0x80 <= b && b < 0xA0 {
			r = high1252[b-0x80]
		}
		if nDst+utf8.RuneLen(r) > len(dst) {
			return nDst, nSrc, transform.ErrShortDst
		}
		nDst += utf8.EncodeRune(dst[nDst:], r)
		nSrc++
	}
	return nDst, nSrc, nil
}

// enc1252 encodes to windows-1252; a rune it does not have is an error, as
// it is for charmap's encoder.
type enc1252 struct{ transform.NopResetter }

func (enc1252) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {
	for nSrc < len(src) {
		if nDst >= len(dst) {
			return nDst, nSrc, transform.ErrShortDst
		}
		r, size := utf8.DecodeRune(src[nSrc:])
		if r == utf8.RuneError && size == 1 && !atEOF && !utf8.FullRune(src[nSrc:]) {
			return nDst, nSrc, transform.ErrShortSrc
		}
		b, ok := byte(r), r < 0x80 || 0xA0 <= r && r <= 0xFF
		if !ok && r != 0xFFFD {
			for i, h := range high1252 {
				if h == r {
					b, ok = byte(0x80+i), true
					break
				}
			}
		}
		if !ok {
			return nDst, nSrc, errUnencodable
		}
		dst[nDst] = b
		nDst++
		nSrc += size
	}
	return nDst, nSrc, nil
}
