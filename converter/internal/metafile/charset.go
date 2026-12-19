package metafile

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/shibukawa/bdf/converter/internal/cjkcmap"
)

// The text of WMF records is in the code page of the font's GDI charset.
// The double-byte code pages (Shift_JIS, GBK, Big5, UHC) are read with
// Adobe's CMaps of package cjkcmap, which the PDF converter links anyway:
// code → CID → Unicode. Where that differs from the Windows code page (the
// full-width space, the wave dash, vertical punctuation, compatibility
// ideographs, a few hundred codes) a table of fixes, generated from
// golang.org/x/text by `go test -run TestCharsetTables -update`, gives the
// Windows character. The single-byte code pages are tables of their upper
// halves. The tests check every code of one and two bytes against x/text.

// charFix is a code whose character differs from that of the CMap; r == 0
// when the code page has no character there. r2 is the second character of
// the four codes of Big5 (HKSCS) that are two, such as Ê̄.
type charFix struct {
	code  uint16
	r, r2 rune
}

// dbcs is a double-byte code page.
type dbcs struct {
	cmap, collection string
	fixes            []charFix // by code
}

var (
	cp932 = &dbcs{"90ms-RKSJ-H", "Adobe-Japan1", fixes932}
	cp936 = &dbcs{"GBK-EUC-H", "Adobe-GB1", fixes936}
	cp949 = &dbcs{"KSCms-UHC-H", "Adobe-Korea1", fixes949}
	cp950 = &dbcs{"ETenms-B5-H", "Adobe-CNS1", fixes950}
)

// char returns the character of a code of one or two bytes, and the second
// character of those that are two (else 0).
func (d *dbcs) char(code uint16) (r, r2 rune, ok bool) {
	i := sort.Search(len(d.fixes), func(i int) bool { return d.fixes[i].code >= code })
	if i < len(d.fixes) && d.fixes[i].code == code {
		f := d.fixes[i]
		return f.r, f.r2, f.r != 0
	}
	r, ok = d.cmapChar(code)
	return r, 0, ok
}

// cmapChar returns the character the CMap gives a code.
func (d *dbcs) cmapChar(code uint16) (rune, bool) {
	m := cjkcmap.Lookup(d.cmap)
	if m == nil {
		return 0, false
	}
	cid, ok := m.CID(uint32(code))
	if !ok {
		return 0, false
	}
	r, _, ok := cjkcmap.Unicode(d.collection, cid)
	return r, ok
}

// decode decodes text of the code page: ASCII below 0x80, then a code of
// two bytes if there is one, else of one byte, else U+FFFD.
func (d *dbcs) decode(b []byte) string {
	var s strings.Builder
	s.Grow(len(b) * 2)
	for i := 0; i < len(b); {
		c := b[i]
		if c < 0x80 {
			s.WriteByte(c)
			i++
			continue
		}
		if i+1 < len(b) {
			if r, r2, ok := d.char(uint16(c)<<8 | uint16(b[i+1])); ok {
				s.WriteRune(r)
				if r2 != 0 {
					s.WriteRune(r2)
				}
				i += 2
				continue
			}
		}
		if r, _, ok := d.char(uint16(c)); ok {
			s.WriteRune(r)
		} else {
			s.WriteRune(utf8.RuneError)
		}
		i++
	}
	return s.String()
}

// sbcs is a single-byte code page: the characters of 0x80–0xFF (U+FFFD
// where it has none).
type sbcs *[128]uint16

func decodeSBCS(b []byte, t sbcs) string {
	var s strings.Builder
	s.Grow(len(b) * 2)
	for _, c := range b {
		if c < 0x80 {
			s.WriteByte(c)
		} else {
			s.WriteRune(rune(t[c-0x80]))
		}
	}
	return s.String()
}

// decodeANSI decodes text of a GDI font charset.
func decodeANSI(b []byte, charset byte) string {
	switch charset {
	case 128: // SHIFTJIS_CHARSET
		return cp932.decode(b)
	case 129, 130: // HANGUL, JOHAB
		return cp949.decode(b)
	case 134: // GB2312
		return cp936.decode(b)
	case 136: // CHINESEBIG5
		return cp950.decode(b)
	case 161:
		return decodeSBCS(b, &cp1253)
	case 162:
		return decodeSBCS(b, &cp1254)
	case 177:
		return decodeSBCS(b, &cp1255)
	case 178:
		return decodeSBCS(b, &cp1256)
	case 186:
		return decodeSBCS(b, &cp1257)
	case 204:
		return decodeSBCS(b, &cp1251)
	case 238:
		return decodeSBCS(b, &cp1250)
	case 2: // SYMBOL_CHARSET: the codes are the symbol font's
		r := make([]rune, len(b))
		for i, c := range b {
			r[i] = rune(c)
		}
		return string(r)
	}
	return decodeSBCS(b, &cp1252)
}
