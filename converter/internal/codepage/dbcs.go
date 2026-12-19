package codepage

import (
	"sort"
	"sync"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/shibukawa/bdf/converter/internal/cjkcmap"
)

// A table is one of the decoding tables of golang.org/x/text (the WHATWG
// indexes: jis0208, jis0212, gbk, big5, euc-kr), indexed as there. Its
// characters are those of an Adobe CMap of package cjkcmap, reached by
// code: what differs is in fixes, which TestTables makes from x/text's
// source. The table is built in full the first time it is used.
type table struct {
	n          int   // the length of x/text's table
	fixes      []fix // by index
	cmap, coll string
	code       func(i int) uint32 // the CMap's code of index i

	once sync.Once
	tab  []rune // 0 where there is no character
}

// fix is an index whose character is not the CMap's (0: none).
type fix struct {
	i uint16
	r rune
}

func (t *table) at(i int) rune {
	t.once.Do(t.build)
	if i < 0 || i >= len(t.tab) {
		return 0
	}
	return t.tab[i]
}

func (t *table) build() {
	t.tab = make([]rune, t.n)
	m := cjkcmap.Lookup(t.cmap)
	for i := range t.tab {
		t.tab[i] = cmapChar(m, t.coll, t.code(i))
	}
	for _, f := range t.fixes {
		t.tab[f.i] = f.r
	}
}

// cmapChar returns the character of a code in a CMap, or 0.
func cmapChar(m *cjkcmap.CMap, coll string, code uint32) rune {
	if m == nil {
		return 0
	}
	cid, ok := m.CID(code)
	if !ok {
		return 0
	}
	r, _, ok := cjkcmap.Unicode(coll, cid)
	if !ok {
		return 0
	}
	return r
}

// The tables and the codes of their indexes.
var (
	jis0208 = &table{n: jis0208Len, fixes: jis0208Fixes, cmap: "90ms-RKSJ-H", coll: "Adobe-Japan1", code: func(i int) uint32 {
		row, cell := i/94, i%94
		lead := row>>1 + 0x81
		if lead > 0x9f {
			lead += 0x40
		}
		trail := cell + 0x9f
		if row&1 == 0 {
			if trail = cell + 0x40; trail >= 0x7f {
				trail++
			}
		}
		return uint32(lead<<8 | trail)
	}}
	jis0212 = &table{n: jis0212Len, fixes: jis0212Fixes, cmap: "Hojo-EUC-H", coll: "Adobe-Japan2", code: func(i int) uint32 {
		return uint32(0x8f<<16 | (0xa1+i/94)<<8 | (0xa1 + i%94))
	}}
	gbk = &table{n: gbkLen, fixes: gbkFixes, cmap: "GBK-EUC-H", coll: "Adobe-GB1", code: func(i int) uint32 {
		c := i % 190
		if c < 63 {
			c += 0x40
		} else {
			c += 0x41
		}
		return uint32((0x81+i/190)<<8 | c)
	}}
	big5 = &table{n: big5Len, fixes: big5Fixes, cmap: "ETenms-B5-H", coll: "Adobe-CNS1", code: func(i int) uint32 {
		c := i % 157
		if c < 63 {
			c += 0x40
		} else {
			c += 0x62
		}
		return uint32((0x81+i/157)<<8 | c)
	}}
	euckr = &table{n: euckrLen, fixes: euckrFixes, cmap: "KSCms-UHC-H", coll: "Adobe-Korea1", code: func(i int) uint32 {
		if i < 178*(0xc7-0x81) {
			c := i % 178
			switch {
			case c < 26:
				c += 0x41
			case c < 52:
				c += 0x61 - 26
			default:
				c += 0x81 - 52
			}
			return uint32((0x81+i/178)<<8 | c)
		}
		i -= 178 * (0xc7 - 0x81)
		return uint32((0xc7+i/94)<<8 | (0xa1 + i%94))
	}}
)

// The decoders below are those of golang.org/x/text/encoding (japanese,
// simplifiedchinese, traditionalchinese, korean, unicode; BSD-3-Clause, see
// LICENSE), on a whole input: the same bytes make the same characters, and
// the same bytes that are not make U+FFFD.

// orFFFD is the character of a table, or U+FFFD.
func orFFFD(r rune) rune {
	if r == 0 {
		return utf8.RuneError
	}
	return r
}

func decodeShiftJIS(src []byte) string {
	dst := make([]byte, 0, len(src)*3/2)
	var r rune
	size := 0
	for n := 0; n < len(src); n += size {
		switch c0 := src[n]; {
		case c0 < utf8.RuneSelf:
			r, size = rune(c0), 1
		case 0xa1 <= c0 && c0 < 0xe0:
			r, size = rune(c0)+(0xff61-0xa1), 1
		case (0x81 <= c0 && c0 < 0xa0) || (0xe0 <= c0 && c0 < 0xfd):
			if c0 <= 0x9f {
				c0 -= 0x70
			} else {
				c0 -= 0xb0
			}
			c0 = 2*c0 - 0x21
			if n+1 >= len(src) {
				r, size = utf8.RuneError, 1
				break
			}
			c1 := src[n+1]
			switch {
			case c1 < 0x40, c1 == 0x7f:
				r, size = utf8.RuneError, 1
				goto write
			case c1 < 0x7f:
				c0--
				c1 -= 0x40
			case c1 < 0x9f:
				c0--
				c1 -= 0x41
			case c1 < 0xfd:
				c1 -= 0x9f
			default:
				r, size = utf8.RuneError, 2
				goto write
			}
			r, size = orFFFD(jis0208.at(int(c0)*94+int(c1))), 2
		case c0 == 0x80:
			r, size = 0x80, 1
		default:
			r, size = utf8.RuneError, 1
		}
	write:
		dst = utf8.AppendRune(dst, r)
	}
	return string(dst)
}

func decodeEUCJP(src []byte) string {
	dst := make([]byte, 0, len(src)*3/2)
	var r rune
	size := 0
	for n := 0; n < len(src); n += size {
		switch c0 := src[n]; {
		case c0 < utf8.RuneSelf:
			r, size = rune(c0), 1
		case c0 == 0x8e:
			if n+1 >= len(src) {
				r, size = utf8.RuneError, 1
				break
			}
			c1 := src[n+1]
			switch {
			case c1 < 0xa1:
				r, size = utf8.RuneError, 1
			case c1 > 0xdf:
				r, size = utf8.RuneError, 2
				if c1 == 0xff {
					size = 1
				}
			default:
				r, size = rune(c1)+(0xff61-0xa1), 2
			}
		case c0 == 0x8f:
			if n+2 >= len(src) {
				r, size = utf8.RuneError, 1
				if p := n + 1; p < len(src) && 0xa1 <= src[p] && src[p] < 0xfe {
					size = 2
				}
				break
			}
			c1 := src[n+1]
			if c1 < 0xa1 || 0xfe < c1 {
				r, size = utf8.RuneError, 1
				break
			}
			c2 := src[n+2]
			if c2 < 0xa1 || 0xfe < c2 {
				r, size = utf8.RuneError, 2
				break
			}
			r, size = orFFFD(jis0212.at(int(c1-0xa1)*94+int(c2-0xa1))), 3
		case 0xa1 <= c0 && c0 <= 0xfe:
			if n+1 >= len(src) {
				r, size = utf8.RuneError, 1
				break
			}
			c1 := src[n+1]
			if c1 < 0xa1 || 0xfe < c1 {
				r, size = utf8.RuneError, 1
				break
			}
			r, size = orFFFD(jis0208.at(int(c0-0xa1)*94+int(c1-0xa1))), 2
		default:
			r, size = utf8.RuneError, 1
		}
		dst = utf8.AppendRune(dst, r)
	}
	return string(dst)
}

func decodeISO2022JP(src []byte) string {
	const (
		ascii = iota
		katakana
		jis0208State
		jis0212State
	)
	state := ascii
	dst := make([]byte, 0, len(src)*3/2)
	var r rune
	size := 0
	for n := 0; n < len(src); n += size {
		c0 := src[n]
		if c0 >= utf8.RuneSelf {
			r, size = utf8.RuneError, 1
			goto write
		}
		if c0 == 0x1b {
			if n+2 >= len(src) {
				r, size = utf8.RuneError, 1
				goto write
			}
			size = 3
			c1, c2 := src[n+1], src[n+2]
			switch {
			case c1 == '$' && (c2 == '@' || c2 == 'B'):
				state = jis0208State
				continue
			case c1 == '$' && c2 == '(':
				if n+3 >= len(src) {
					r, size = utf8.RuneError, 1
					goto write
				}
				size = 4
				if src[n+3] == 'D' {
					state = jis0212State
					continue
				}
			case c1 == '(' && (c2 == 'B' || c2 == 'J'):
				state = ascii
				continue
			case c1 == '(' && c2 == 'I':
				state = katakana
				continue
			}
			r, size = utf8.RuneError, 1
			goto write
		}
		switch state {
		case ascii:
			r, size = rune(c0), 1
		case katakana:
			if c0 < 0x21 || 0x60 <= c0 {
				r, size = utf8.RuneError, 1
				goto write
			}
			r, size = rune(c0)+(0xff61-0x21), 1
		default:
			if c0 == 0x0a {
				state = ascii
				r, size = rune(c0), 1
				goto write
			}
			if n+1 >= len(src) {
				r, size = utf8.RuneError, 1
				goto write
			}
			size = 2
			c1 := src[n+1]
			i := int(c0-0x21)*94 + int(c1-0x21) // byte arithmetic, as in x/text
			if state == jis0208State {
				r = orFFFD(jis0208.at(i))
			} else {
				r = orFFFD(jis0212.at(i))
			}
		}
	write:
		dst = utf8.AppendRune(dst, r)
	}
	return string(dst)
}

func decodeGBK(src []byte, gb18030 bool) string {
	dst := make([]byte, 0, len(src)*3/2)
	var r rune
	size := 0
	for n := 0; n < len(src); n += size {
		switch c0 := src[n]; {
		case c0 < utf8.RuneSelf:
			r, size = rune(c0), 1
		case c0 == 0x80:
			r, size = '€', 1
		case c0 < 0xff:
			if n+1 >= len(src) {
				r, size = utf8.RuneError, 1
				goto write
			}
			c1 := src[n+1]
			switch {
			case 0x40 <= c1 && c1 < 0x7f:
				c1 -= 0x40
			case 0x80 <= c1 && c1 < 0xff:
				c1 -= 0x41
			case gb18030 && 0x30 <= c1 && c1 < 0x40:
				if n+3 >= len(src) {
					r, size = utf8.RuneError, 1
					goto write
				}
				c2 := src[n+2]
				if c2 < 0x81 || 0xff <= c2 {
					r, size = utf8.RuneError, 1
					goto write
				}
				c3 := src[n+3]
				if c3 < 0x30 || 0x3a <= c3 {
					r, size = utf8.RuneError, 1
					goto write
				}
				size = 4
				r = ((rune(c0-0x81)*10+rune(c1-0x30))*126+rune(c2-0x81))*10 + rune(c3-0x30)
				if r < 39420 {
					i := sort.Search(len(gb18030Ranges), func(i int) bool { return rune(gb18030Ranges[i][0]) > r })
					d := &gb18030Ranges[i-1]
					r += rune(d[1]) - rune(d[0])
					goto write
				}
				r -= 189000
				if 0 <= r && r < 0x100000 {
					r += 0x10000
				} else {
					r, size = utf8.RuneError, 1
				}
				goto write
			default:
				r, size = utf8.RuneError, 1
				goto write
			}
			r, size = orFFFD(gbk.at(int(c0-0x81)*190+int(c1))), 2
		default:
			r, size = utf8.RuneError, 1
		}
	write:
		dst = utf8.AppendRune(dst, r)
	}
	return string(dst)
}

func decodeBig5(src []byte) string {
	dst := make([]byte, 0, len(src)*3/2)
	var r rune
	size := 0
	for n := 0; n < len(src); n += size {
		switch c0 := src[n]; {
		case c0 < utf8.RuneSelf:
			r, size = rune(c0), 1
		case 0x81 <= c0 && c0 < 0xff:
			if n+1 >= len(src) {
				r, size = utf8.RuneError, 1
				break
			}
			c1 := src[n+1]
			switch {
			case 0x40 <= c1 && c1 < 0x7f:
				c1 -= 0x40
			case 0xa1 <= c1 && c1 < 0xff:
				c1 -= 0x62
			case c1 < 0x40:
				r, size = utf8.RuneError, 1
				goto write
			default:
				r, size = utf8.RuneError, 2
				goto write
			}
			size = 2
			// the two-character codes of WHATWG's Big5: Ê̄ Ê̌ ê̄ ê̌
			switch int(c0-0x81)*157 + int(c1) {
			case 1133:
				dst = append(dst, "Ê̄"...)
				continue
			case 1135:
				dst = append(dst, "Ê̌"...)
				continue
			case 1164:
				dst = append(dst, "ê̄"...)
				continue
			case 1166:
				dst = append(dst, "ê̌"...)
				continue
			}
			r = orFFFD(big5.at(int(c0-0x81)*157 + int(c1)))
		default:
			r, size = utf8.RuneError, 1
		}
	write:
		dst = utf8.AppendRune(dst, r)
	}
	return string(dst)
}

func decodeEUCKR(src []byte) string {
	dst := make([]byte, 0, len(src)*3/2)
	var r rune
	size := 0
	for n := 0; n < len(src); n += size {
		switch c0 := src[n]; {
		case c0 < utf8.RuneSelf:
			r, size = rune(c0), 1
		case 0x81 <= c0 && c0 < 0xff:
			if n+1 >= len(src) {
				r, size = utf8.RuneError, 1
				break
			}
			c1 := src[n+1]
			size = 2
			i := -1
			if c0 < 0xc7 {
				i = 178 * int(c0-0x81)
				switch {
				case 0x41 <= c1 && c1 < 0x5b:
					i += int(c1) - 0x41
				case 0x61 <= c1 && c1 < 0x7b:
					i += int(c1) - (0x61 - 26)
				case 0x81 <= c1 && c1 < 0xff:
					i += int(c1) - (0x81 - 52)
				default:
					i = -1
				}
			} else if 0xa1 <= c1 && c1 < 0xff {
				i = 178*(0xc7-0x81) + int(c0-0xc7)*94 + int(c1-0xa1)
			}
			if r = euckr.at(i); r == 0 {
				r = utf8.RuneError
				if c1 < utf8.RuneSelf {
					size = 1
				}
			}
		default:
			r, size = utf8.RuneError, 1
		}
		dst = utf8.AppendRune(dst, r)
	}
	return string(dst)
}

func decodeUTF16(src []byte, little bool) string {
	u16 := func(n int) rune {
		if little {
			return rune(src[n]) | rune(src[n+1])<<8
		}
		return rune(src[n])<<8 | rune(src[n+1])
	}
	dst := make([]byte, 0, len(src)*3/2)
	for n := 0; n < len(src); {
		if n+1 >= len(src) {
			dst = utf8.AppendRune(dst, utf8.RuneError) // a single trailing byte
			n++
			continue
		}
		r, size := u16(n), 2
		if utf16.IsSurrogate(r) && n+3 < len(src) {
			// as x/text: two surrogates are read together when the second is
			// a low one, whatever the first is
			if x := u16(n + 2); 0xdc00 <= x && x <= 0xdfff {
				r, size = utf16.DecodeRune(r, x), 4
			}
		}
		dst = utf8.AppendRune(dst, r) // a lone surrogate is U+FFFD
		n += size
	}
	return string(dst)
}

func decodeUTF32(src []byte, little bool) string {
	dst := make([]byte, 0, len(src))
	for n := 0; n < len(src); n += 4 {
		if n+3 >= len(src) {
			dst = utf8.AppendRune(dst, utf8.RuneError) // the bytes left over
			break
		}
		var r rune
		if little {
			r = rune(uint32(src[n]) | uint32(src[n+1])<<8 | uint32(src[n+2])<<16 | uint32(src[n+3])<<24)
		} else {
			r = rune(uint32(src[n])<<24 | uint32(src[n+1])<<16 | uint32(src[n+2])<<8 | uint32(src[n+3]))
		}
		dst = utf8.AppendRune(dst, r) // outside Unicode is U+FFFD
	}
	return string(dst)
}

// decodeUTF8 replaces each maximal subpart of an ill-formed sequence with
// one U+FFFD, the WHATWG way (as x/text does; Go's way is one per byte).
func decodeUTF8(src []byte) string {
	if utf8.Valid(src) {
		return string(src)
	}
	dst := make([]byte, 0, len(src)+8)
	cont := func(i int, lo, hi byte) bool { return i < len(src) && lo <= src[i] && src[i] <= hi }
	for n := 0; n < len(src); {
		c := src[n]
		if c < utf8.RuneSelf {
			dst = append(dst, c)
			n++
			continue
		}
		size, lo, hi := 0, byte(0x80), byte(0xbf)
		switch {
		case 0xc2 <= c && c <= 0xdf:
			size = 2
		case c == 0xe0:
			size, lo = 3, 0xa0
		case c == 0xed:
			size, hi = 3, 0x9f
		case 0xe1 <= c && c <= 0xef:
			size = 3
		case c == 0xf0:
			size, lo = 4, 0x90
		case c == 0xf4:
			size, hi = 4, 0x8f
		case 0xf1 <= c && c <= 0xf3:
			size = 4
		}
		ok := 1 // the bytes of the sequence that are right
		if size > 0 && cont(n+1, lo, hi) {
			ok = 2
			for ok < size && cont(n+ok, 0x80, 0xbf) {
				ok++
			}
		}
		if size > 0 && ok == size {
			dst = append(dst, src[n:n+size]...)
		} else {
			dst = append(dst, "\ufffd"...)
		}
		n += ok
	}
	return string(dst)
}
