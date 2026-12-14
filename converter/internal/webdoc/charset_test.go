package webdoc

import (
	"testing"

	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding/charmap"
)

// DetermineEncoding finds what golang.org/x/net/html/charset finds.
func TestDetermineEncodingMatchesXNet(t *testing.T) {
	cases := []struct{ content, contentType string }{
		{"", ""},
		{"\xef\xbb\xbf<p>x", ""},
		{"\xfe\xff\x00<", ""},
		{"\xff\xfe<\x00", "text/html; charset=shift_jis"},
		{"<p>x", "text/html; charset=shift_jis"},
		{"<p>x", "text/html; charset=nonsense"},
		{"<p>x", "nonsense"},
		{`<meta charset="EUC-JP">`, ""},
		{`<META CHARSET=euc-jp>`, ""},
		{`<meta charset=utf-16>`, ""},
		{`<meta charset="UTF-16LE">`, ""},
		{`<meta http-equiv="Content-Type" content="text/html; charset=windows-1252">`, ""},
		{`<meta content="text/html; charset=big5" http-equiv=content-type>`, ""},
		{`<meta content="text/html; charset=big5">`, ""},
		{`<meta http-equiv="refresh" content="charset=big5">`, ""},
		{`<meta http-equiv="content-type" content="text/html; charset='gb18030'">`, ""},
		{`<meta http-equiv="content-type" content="text/html; charset = iso-8859-2 ; x">`, ""},
		{`<meta http-equiv="content-type" content="text/html; charset=">`, ""},
		{`<meta http-equiv="content-type" content="text/html; charset='unterminated">`, ""},
		{`<meta charset=x charset=euc-jp>`, ""},
		{`<meta charset="euc-jp" charset="x">`, ""},
		{`<meta name=x><meta charset=koi8-r>`, ""},
		{`<!-- <meta charset=euc-jp> --><meta charset=koi8-r>`, ""},
		{`<script><meta charset=euc-jp></script><meta charset=koi8-r>`, ""},
		{`<meta charset=&quot;euc-jp&quot;>`, ""},
		{`<meta charset="euc&#45;jp">`, ""},
		{"<p>\xe3\x81\x82", ""},
		{"<p>\xe3\x81", ""},
		{"<p>\xff\xfe\xfd", ""},
		{"<p>plain ascii only", ""},
		{"<p>x" + string(make([]byte, 1100)) + `<meta charset=euc-jp>`, ""},
		{string(make([]byte, 1020)) + `<meta charset=euc-jp>`, ""},
	}
	for _, c := range cases {
		e1, n1, c1 := DetermineEncoding([]byte(c.content), c.contentType, charset.Lookup)
		e2, n2, c2 := charset.DetermineEncoding([]byte(c.content), c.contentType)
		if n1 != n2 || c1 != c2 || (e1 == nil) != (e2 == nil) {
			t.Errorf("%q %q: got %q %v (nil %v), want %q %v (nil %v)", c.content, c.contentType, n1, c1, e1 == nil, n2, c2, e2 == nil)
		}
	}
}

func FuzzDetermineEncodingMatchesXNet(f *testing.F) {
	f.Add(`<meta charset="EUC-JP">`, "")
	f.Add(`<meta http-equiv="Content-Type" content="text/html; charset=windows-1252">`, "text/html")
	f.Add("\xef\xbb\xbf<p>x", "")
	f.Fuzz(func(t *testing.T, content, contentType string) {
		_, n1, c1 := DetermineEncoding([]byte(content), contentType, charset.Lookup)
		_, n2, c2 := charset.DetermineEncoding([]byte(content), contentType)
		if n1 != n2 || c1 != c2 {
			t.Errorf("%q %q: got %q %v, want %q %v", content, contentType, n1, c1, n2, c2)
		}
	})
}

// windows1252 decodes and encodes as charmap.Windows1252.
func TestWindows1252(t *testing.T) {
	all := make([]byte, 256)
	for i := range all {
		all[i] = byte(i)
	}
	got, err := windows1252.NewDecoder().Bytes(all)
	want, _ := charmap.Windows1252.NewDecoder().Bytes(all)
	if err != nil || string(got) != string(want) {
		t.Fatalf("decoded %q, want %q (%v)", got, want, err)
	}
	s := "aé€œŽ\u00a0ÿ"
	got, err = windows1252.NewEncoder().Bytes([]byte(s))
	want, _ = charmap.Windows1252.NewEncoder().Bytes([]byte(s))
	if err != nil || string(got) != string(want) {
		t.Errorf("encoded %q, want %q (%v)", got, want, err)
	}
	for _, s := range []string{"✓", "\u0081", "a\U0001F600"} {
		_, err := windows1252.NewEncoder().Bytes([]byte(s))
		_, want := charmap.Windows1252.NewEncoder().Bytes([]byte(s))
		if (err == nil) != (want == nil) {
			t.Errorf("encoding %q: %v, charmap %v", s, err, want)
		}
	}
}
