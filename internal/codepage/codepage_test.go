package codepage

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	xunicode "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/encoding/unicode/utf32"

	"github.com/shibukawa/bdf/internal/cjkcmap"
)

var update = flag.Bool("update", false, "write tables.go from the source of golang.org/x/text")

// xtext pairs the encodings with those of x/text.
var xtext = []struct {
	e *Encoding
	x encoding.Encoding
}{
	{ShiftJIS, japanese.ShiftJIS},
	{EUCJP, japanese.EUCJP},
	{ISO2022JP, japanese.ISO2022JP},
	{GBK, simplifiedchinese.GBK},
	{GB18030, simplifiedchinese.GB18030},
	{Big5, traditionalchinese.Big5},
	{EUCKR, korean.EUCKR},
	{UTF16LE, xunicode.UTF16(xunicode.LittleEndian, xunicode.IgnoreBOM)},
	{UTF16BE, xunicode.UTF16(xunicode.BigEndian, xunicode.IgnoreBOM)},
	{UTF32LE, utf32.UTF32(utf32.LittleEndian, utf32.IgnoreBOM)},
	{UTF32BE, utf32.UTF32(utf32.BigEndian, utf32.IgnoreBOM)},
}

func xdecode(t *testing.T, x encoding.Encoding, b []byte) string {
	t.Helper()
	out, err := x.NewDecoder().Bytes(b)
	if err != nil {
		t.Fatalf("x/text: %v", err)
	}
	return string(out)
}

// TestEveryCode decodes every sequence of up to two bytes, and every
// sequence of three and four bytes that leads to the tables of JIS X 0212
// and the ranges of GB18030, alone and between ASCII.
func TestEveryCode(t *testing.T) {
	for _, c := range xtext {
		bad := 0
		check := func(b []byte) {
			for _, in := range [][]byte{b, append(append([]byte("a"), b...), 'z', 'z', 'z')} {
				if got, want := c.e.Decode(in), xdecode(t, c.x, in); got != want {
					if bad++; bad <= 5 {
						t.Errorf("%s: % x is %+q, want %+q", c.e.Name, in, got, want)
					}
				}
			}
		}
		for b0 := range 256 {
			check([]byte{byte(b0)})
			for b1 := range 256 {
				check([]byte{byte(b0), byte(b1)})
			}
		}
		switch c.e {
		case EUCJP:
			for b1 := 0xa0; b1 <= 0xff; b1++ {
				for b2 := 0xa0; b2 <= 0xff; b2++ {
					check([]byte{0x8f, byte(b1), byte(b2)})
				}
			}
		case ISO2022JP:
			for _, esc := range []string{"\x1b$B", "\x1b$(D", "\x1b(I"} {
				for b0 := range 128 {
					for b1 := range 256 {
						check([]byte(esc + string([]byte{byte(b0), byte(b1)})))
					}
				}
			}
		case GB18030:
			for b0 := 0x81; b0 <= 0xfe; b0++ {
				for b2 := 0x80; b2 <= 0xff; b2++ {
					for _, b13 := range [][2]byte{{0x30, 0x30}, {0x39, 0x39}, {0x35, 0x37}, {0x30, 0x3a}} {
						check([]byte{byte(b0), b13[0], byte(b2), b13[1]})
					}
				}
			}
		}
	}
}

// TestRandom decodes random bytes, and random text of each encoding cut
// anywhere, in every encoding as x/text does.
func TestRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	all := append([]struct {
		e *Encoding
		x encoding.Encoding
	}{}, xtext...)
	for _, l := range labels {
		x, err := htmlindex.Get(l[0])
		if err != nil {
			t.Fatal(err)
		}
		e, ok := Lookup(l[0])
		if !ok {
			t.Fatalf("no %s", l[0])
		}
		all = append(all, struct {
			e *Encoding
			x encoding.Encoding
		}{e, x})
	}
	for _, c := range all {
		for range 300 {
			b := make([]byte, rng.IntN(40))
			for i := range b {
				switch rng.IntN(4) {
				case 0:
					b[i] = byte(rng.IntN(0x80))
				case 1:
					b[i] = "\x1b$(BDI@J\n"[rng.IntN(9)]
				default:
					b[i] = byte(rng.IntN(256))
				}
			}
			if got, want := c.e.Decode(b), xdecode(t, c.x, b); got != want {
				t.Fatalf("%s: % x is %+q, want %+q", c.e.Name, b, got, want)
			}
		}
	}
}

func TestLookup(t *testing.T) {
	for _, l := range []string{" Shift_JIS ", "SJIS", "cp1252", "latin1", "euc-kr", "gb2312", "csbig5", "utf-16"} {
		x, _ := htmlindex.Get(l)
		name, _ := htmlindex.Name(x)
		e, ok := Lookup(l)
		if !ok || e.Name != name {
			t.Errorf("%q: %v %v, want %s", l, e, ok, name)
		}
	}
	if _, ok := Lookup("x-unknown"); ok {
		t.Error("x-unknown found")
	}
}

// TestSBCS decodes every byte of the single-byte encodings as x/text.
func TestSBCS(t *testing.T) {
	for name, x := range sbcs {
		e := SBCS(name)
		if e == nil {
			t.Fatalf("no %s", name)
		}
		for c := range 256 {
			want := xdecode(t, x, []byte{byte(c)})
			if got := e.Decode([]byte{byte(c)}); got != want || string(e.DecodeByte(byte(c))) != want {
				t.Errorf("%s: %#x is %q (%q), want %q", name, c, got, e.DecodeByte(byte(c)), want)
			}
		}
	}
}

// TestShiftJISBytes is the length x/text's encoder writes for every
// character.
func TestShiftJISBytes(t *testing.T) {
	enc := japanese.ShiftJIS.NewEncoder()
	for r := rune(0); r <= 0x10ffff; r++ {
		if r >= 0xd800 && r <= 0xdfff {
			continue
		}
		want := 0
		if b, err := enc.Bytes([]byte(string(r))); err == nil {
			want = len(b)
		}
		if got := ShiftJISBytes(r); got != want {
			t.Fatalf("U+%04X: %d, want %d", r, got, want)
		}
	}
}

func TestJISLevel1(t *testing.T) {
	enc := japanese.ShiftJIS.NewEncoder()
	for r := rune(0); r < 0x10000; r++ {
		b, err := enc.Bytes([]byte(string(r)))
		want := err == nil && len(b) == 2 && b[0] >= 0x88 && b[0] <= 0x98
		if JISLevel1(r) != want {
			t.Fatalf("U+%04X: %v", r, !want)
		}
	}
}

// TestTables checks tables.go against x/text, or writes it with -update.
func TestTables(t *testing.T) {
	src, err := tablesSource()
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile("tables.go", src, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile("tables.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, src) {
		t.Fatal("tables.go is not what x/text makes: go test -run TestTables -update")
	}
}

// xtables reads the decoding tables of x/text's source: index → character.
func xtables(file string, names ...string) (map[string]map[int]rune, map[string]int, error) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "golang.org/x/text").Output()
	if err != nil {
		return nil, nil, err
	}
	path := filepath.Join(strings.TrimSpace(string(out)), "encoding", file)
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return nil, nil, err
	}
	tabs, lens := map[string]map[int]rune{}, map[string]int{}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range g.Specs {
			v, ok := s.(*ast.ValueSpec)
			if !ok || len(v.Values) != 1 {
				continue
			}
			for _, want := range names {
				if v.Names[0].Name != want {
					continue
				}
				m, n := map[int]rune{}, 0
				for _, e := range v.Values[0].(*ast.CompositeLit).Elts {
					kv := e.(*ast.KeyValueExpr)
					i, _ := strconv.ParseInt(kv.Key.(*ast.BasicLit).Value, 0, 64)
					r, _ := strconv.ParseInt(kv.Value.(*ast.BasicLit).Value, 0, 64)
					m[int(i)] = rune(r)
					n = max(n, int(i)+1)
				}
				tabs[want], lens[want] = m, n
			}
		}
	}
	return tabs, lens, nil
}

// gb18030Source reads the ranges of GB18030's four-byte codes.
func gb18030Source() ([][2]uint16, error) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "golang.org/x/text").Output()
	if err != nil {
		return nil, err
	}
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(strings.TrimSpace(string(out)), "encoding/simplifiedchinese/tables.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	var ranges [][2]uint16
	ast.Inspect(f, func(n ast.Node) bool {
		v, ok := n.(*ast.ValueSpec)
		if !ok || v.Names[0].Name != "gb18030" {
			return true
		}
		for _, e := range v.Values[0].(*ast.CompositeLit).Elts {
			p := e.(*ast.CompositeLit).Elts
			a, _ := strconv.ParseUint(p[0].(*ast.BasicLit).Value, 0, 16)
			b, _ := strconv.ParseUint(p[1].(*ast.BasicLit).Value, 0, 16)
			ranges = append(ranges, [2]uint16{uint16(a), uint16(b)})
		}
		return false
	})
	return ranges, nil
}

// htmlLabels reads the labels of x/text's htmlindex.
func htmlLabels() ([][2]string, error) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "golang.org/x/text").Output()
	if err != nil {
		return nil, err
	}
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(strings.TrimSpace(string(out)), "encoding/htmlindex/tables.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	var labels [][2]string
	ast.Inspect(f, func(n ast.Node) bool {
		v, ok := n.(*ast.ValueSpec)
		if !ok || v.Names[0].Name != "nameMap" {
			return true
		}
		for _, e := range v.Values[0].(*ast.CompositeLit).Elts {
			l, _ := strconv.Unquote(e.(*ast.KeyValueExpr).Key.(*ast.BasicLit).Value)
			x, err := htmlindex.Get(l)
			if err != nil {
				continue
			}
			name, err := htmlindex.Name(x)
			if err != nil {
				continue
			}
			labels = append(labels, [2]string{l, name})
		}
		return false
	})
	sort.Slice(labels, func(i, j int) bool { return labels[i][0] < labels[j][0] })
	return labels, nil
}

// sbcs are the single-byte encodings of WHATWG, by name.
var sbcs = map[string]encoding.Encoding{
	"ibm866": charmap.CodePage866, "iso-8859-2": charmap.ISO8859_2, "iso-8859-3": charmap.ISO8859_3,
	"iso-8859-4": charmap.ISO8859_4, "iso-8859-5": charmap.ISO8859_5, "iso-8859-6": charmap.ISO8859_6,
	"iso-8859-7": charmap.ISO8859_7, "iso-8859-8": charmap.ISO8859_8, "iso-8859-8-i": charmap.ISO8859_8I,
	"iso-8859-10": charmap.ISO8859_10, "iso-8859-13": charmap.ISO8859_13, "iso-8859-14": charmap.ISO8859_14,
	"iso-8859-15": charmap.ISO8859_15, "iso-8859-16": charmap.ISO8859_16, "koi8-r": charmap.KOI8R,
	"koi8-u": charmap.KOI8U, "macintosh": charmap.Macintosh, "x-mac-cyrillic": charmap.MacintoshCyrillic,
	"windows-874": charmap.Windows874, "windows-1250": charmap.Windows1250, "windows-1251": charmap.Windows1251,
	"windows-1252": charmap.Windows1252, "windows-1253": charmap.Windows1253, "windows-1254": charmap.Windows1254,
	"windows-1255": charmap.Windows1255, "windows-1256": charmap.Windows1256, "windows-1257": charmap.Windows1257,
	"windows-1258": charmap.Windows1258, "x-user-defined": charmap.XUserDefined,
	// not WHATWG's
	"cp437": charmap.CodePage437, "cp850": charmap.CodePage850, "cp852": charmap.CodePage852, "cp855": charmap.CodePage855,
	"cp860": charmap.CodePage860, "cp863": charmap.CodePage863, "cp865": charmap.CodePage865,
	"iso-8859-1": charmap.ISO8859_1, "iso-8859-9": charmap.ISO8859_9,
}

func tablesSource() ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// Code generated by go test -run TestTables -update; DO NOT EDIT.\n\npackage codepage\n\n")
	for _, s := range []struct {
		file, name string
		t          *table
	}{
		{"japanese/tables.go", "jis0208Decode", jis0208},
		{"japanese/tables.go", "jis0212Decode", jis0212},
		{"simplifiedchinese/tables.go", "decode", gbk},
		{"traditionalchinese/tables.go", "decode", big5},
		{"korean/tables.go", "decode", euckr},
	} {
		tabs, lens, err := xtables(s.file, s.name)
		if err != nil {
			return nil, err
		}
		tab, n := tabs[s.name], lens[s.name]
		if n == 0 {
			return nil, fmt.Errorf("no %s in %s", s.name, s.file)
		}
		id := map[*table]string{jis0208: "jis0208", jis0212: "jis0212", gbk: "gbk", big5: "big5", euckr: "euckr"}[s.t]
		m := cjkcmap.Lookup(s.t.cmap)
		fmt.Fprintf(&b, "// %sLen is the length of x/text's table, and %sFixes the characters that are not those of %s.\nconst %sLen = %d\n\nvar %sFixes = []fix{", id, id, s.t.cmap, id, n, id)
		k := 0
		for i := range n {
			if want, got := tab[i], cmapChar(m, s.t.coll, s.t.code(i)); want != got {
				if k%6 == 0 {
					b.WriteString("\n")
				}
				k++
				fmt.Fprintf(&b, "{%d, %#x}, ", i, want)
			}
		}
		b.WriteString("\n}\n\n")
	}
	ranges, err := gb18030Source()
	if err != nil {
		return nil, err
	}
	b.WriteString("// gb18030Ranges are the ranges of the four-byte codes of GB18030 below U+10000: pointer, code point.\nvar gb18030Ranges = [...][2]uint16{")
	for i, r := range ranges {
		if i%6 == 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "{%#x, %#x}, ", r[0], r[1])
	}
	b.WriteString("\n}\n\n")
	names := make([]string, 0, len(sbcs))
	for n := range sbcs {
		names = append(names, n)
	}
	sort.Strings(names)
	b.WriteString("// sbcsNames are the single-byte encodings, and sbcsTables their characters from 0x80.\nvar sbcsNames = [...]string{")
	for _, n := range names {
		fmt.Fprintf(&b, "%q, ", n)
	}
	b.WriteString("}\n\nvar sbcsTables = [...][128]uint16{")
	for _, n := range names {
		fmt.Fprintf(&b, "\n// %s\n{", n)
		for i := range 128 {
			if i%8 == 0 {
				b.WriteString("\n")
			}
			out, _ := sbcs[n].NewDecoder().Bytes([]byte{byte(0x80 + i)})
			fmt.Fprintf(&b, "%#04x, ", []rune(string(out))[0])
		}
		b.WriteString("\n},")
	}
	b.WriteString("\n}\n\n")
	labels, err := htmlLabels()
	if err != nil {
		return nil, err
	}
	b.WriteString("// labels are the WHATWG labels and the names of their encodings, by label.\nvar labels = [...][2]string{")
	for i, l := range labels {
		if i%4 == 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "{%q, %q}, ", l[0], l[1])
	}
	b.WriteString("\n}\n\n")
	enc := japanese.ShiftJIS.NewEncoder()
	var level1 []rune
	for r := rune(0); r < 0x10000; r++ {
		if s, err := enc.Bytes([]byte(string(r))); err == nil && len(s) == 2 && s[0] >= 0x88 && s[0] <= 0x98 {
			level1 = append(level1, r)
		}
	}
	base := level1[0]
	bits := make([]byte, (level1[len(level1)-1]-base)/8+1)
	for _, r := range level1 {
		bits[(r-base)>>3] |= 1 << ((r - base) & 7)
	}
	fmt.Fprintf(&b, "// jisLevel1 has a bit for each character whose Shift_JIS code has a first byte from 0x88 to 0x98, from jisLevel1Base.\nconst jisLevel1Base = %#x\n\nvar jisLevel1 = [...]byte{", base)
	for i, c := range bits {
		if i%16 == 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%#02x, ", c)
	}
	b.WriteString("\n}\n")
	return format.Source(b.Bytes())
}
