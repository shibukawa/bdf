package metafile

import "testing"

// The code pages themselves are tested in package codepage.
func TestDecodeANSI(t *testing.T) {
	for _, s := range []struct {
		charset byte
		in      []byte
		want    string
	}{
		{128, []byte{0x93, 0xfa, 0x96, 0x7b, 0x81, 0x40, 0x81, 0x60, 0xb1, 'A'}, "日本　～ｱA"},
		{134, []byte{0xd6, 0xd0, 0xce, 0xc4}, "中文"},
		{136, []byte{0xa4, 0xa4, 0xa4, 0xe5}, "中文"},
		{129, []byte{0xc7, 0xd1, 0xb1, 0xdb}, "한글"},
		{204, []byte{0xcf, 0xf0, 0xe8}, "При"},
		{238, []byte{0x8a}, "Š"},
		{0, []byte{0x80, 'x'}, "€x"},
		{2, []byte{0xf0}, "ð"},
		{128, []byte{0x93}, "�"}, // a lead byte at the end
	} {
		if got := decodeANSI(s.in, s.charset); got != s.want {
			t.Errorf("charset %d: % x is %q, want %q", s.charset, s.in, got, s.want)
		}
	}
}
