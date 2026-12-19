// Package codepage decodes the legacy character encodings of the WHATWG
// Encoding Standard (Shift_JIS, EUC-JP, ISO-2022-JP, GBK, GB18030, Big5,
// EUC-KR, the single-byte ones, UTF-16) and UTF-32 as golang.org/x/text
// does, without linking its tables.
//
// The double-byte tables are the CMaps of package cjkcmap, which the PDF
// converter links anyway, read by code (→ CID → Unicode); where they differ
// from x/text (the full-width space, the wave dash, vertical punctuation,
// compatibility ideographs, the NEC and IBM extensions …) a table of fixes
// gives x/text's character. Those, the ranges of GB18030, the single-byte
// tables and the labels are made from x/text's source by
// `go test -run TestTables -update` (tables.go). The tests decode every
// code, and random bytes, as x/text does; only the tests import it.
package codepage

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// An Encoding decodes text in one encoding.
type Encoding struct {
	// Name is the WHATWG name ("shift_jis", "euc-kr", "windows-1252" …).
	Name   string
	decode func([]byte) string
}

// Decode converts text in the encoding to UTF-8: bytes that are not text
// in it become U+FFFD.
func (e *Encoding) Decode(b []byte) string { return e.decode(b) }

// The encodings that are not looked up by label.
var (
	ShiftJIS    = &Encoding{"shift_jis", decodeShiftJIS}
	EUCJP       = &Encoding{"euc-jp", decodeEUCJP}
	ISO2022JP   = &Encoding{"iso-2022-jp", decodeISO2022JP}
	GBK         = &Encoding{"gbk", func(b []byte) string { return decodeGBK(b, false) }}
	GB18030     = &Encoding{"gb18030", func(b []byte) string { return decodeGBK(b, true) }}
	Big5        = &Encoding{"big5", decodeBig5}
	EUCKR       = &Encoding{"euc-kr", decodeEUCKR} // code page 949 (UHC)
	UTF16LE     = &Encoding{"utf-16le", func(b []byte) string { return decodeUTF16(b, true) }}
	UTF16BE     = &Encoding{"utf-16be", func(b []byte) string { return decodeUTF16(b, false) }}
	UTF32LE     = &Encoding{"utf-32le", func(b []byte) string { return decodeUTF32(b, true) }}
	UTF32BE     = &Encoding{"utf-32be", func(b []byte) string { return decodeUTF32(b, false) }}
	Windows1252 = sbcsEncoding("windows-1252")
)

// UTF8 is UTF-8, which Decode leaves as it is but for its invalid bytes.
var UTF8 = &Encoding{"utf-8", decodeUTF8}

// replacement is the WHATWG encoding of labels that must not be read (such
// as "iso-2022-kr"): any text is one U+FFFD.
var replacement = &Encoding{"replacement", func([]byte) string { return "�" }}

// Lookup returns the encoding of a WHATWG label ("shift_jis", "sjis",
// "cp1252", "latin1" …), as golang.org/x/text/encoding/htmlindex.Get does.
func Lookup(label string) (*Encoding, bool) {
	label = strings.ToLower(strings.TrimSpace(label))
	i := sort.Search(len(labels), func(i int) bool { return labels[i][0] >= label })
	if i == len(labels) || labels[i][0] != label {
		return nil, false
	}
	return byName(labels[i][1]), true
}

// byName returns an encoding by its WHATWG name.
func byName(name string) *Encoding {
	for _, e := range []*Encoding{UTF8, ShiftJIS, EUCJP, ISO2022JP, GBK, GB18030, Big5, EUCKR, UTF16LE, UTF16BE, replacement} {
		if e.Name == name {
			return e
		}
	}
	return sbcsEncoding(name)
}

// sbcsEncoding returns a single-byte encoding by its WHATWG name.
func sbcsEncoding(name string) *Encoding {
	i := sort.Search(len(sbcsNames), func(i int) bool { return sbcsNames[i] >= name })
	if i == len(sbcsNames) || sbcsNames[i] != name {
		panic("codepage: no single-byte encoding " + name)
	}
	t := &sbcsTables[i]
	return &Encoding{name, func(b []byte) string { return decodeSBCS(b, t) }}
}

// SBCS returns the single-byte encoding of a WHATWG name ("windows-1251" …),
// or nil.
func SBCS(name string) *Encoding {
	i := sort.Search(len(sbcsNames), func(i int) bool { return sbcsNames[i] >= name })
	if i == len(sbcsNames) || sbcsNames[i] != name {
		return nil
	}
	return sbcsEncoding(name)
}

// decodeSBCS decodes a single-byte encoding: ASCII below 0x80, the table
// (U+FFFD where there is no character) above.
func decodeSBCS(b []byte, t *[128]uint16) string {
	dst := make([]byte, 0, len(b)*2)
	for _, c := range b {
		if c < utf8.RuneSelf {
			dst = append(dst, c)
		} else {
			dst = utf8.AppendRune(dst, rune(t[c-0x80]))
		}
	}
	return string(dst)
}

// JISLevel1 reports whether a character's Shift_JIS code has a first byte
// from 0x88 to 0x98: the kanji of JIS X 0208 level 1 (0x889F–0x9872, the
// 2,965 common ones) and the first of level 2 (0x989F–0x98FC).
func JISLevel1(r rune) bool {
	i := int(r) - jisLevel1Base
	return i >= 0 && i < len(jisLevel1)*8 && jisLevel1[i>>3]&(1<<(i&7)) != 0
}
