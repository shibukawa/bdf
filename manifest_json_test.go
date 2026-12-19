package bdf

import (
	"bytes"
	"encoding/json"
	"math"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// randManifest makes a manifest with every field at random: unset, empty
// or set, with strings and numbers that are hard to write.
func randManifest(rng *rand.Rand) *Manifest {
	str := func() string {
		switch rng.IntN(6) {
		case 0:
			return ""
		case 1:
			return "<a & \"b\">\\\n\t \x01"
		case 2:
			return "日本語\xff\xfe"
		}
		return strconv.Itoa(rng.IntN(1000))
	}
	f32 := func() float32 {
		switch rng.IntN(6) {
		case 0:
			return 0
		case 1:
			return float32(math.Copysign(0, -1))
		case 2:
			return math.Float32frombits(rng.Uint32()&^(0xff<<23) | uint32(rng.IntN(254)+1)<<23)
		case 3:
			return 1e-7
		}
		return float32(rng.IntN(5000)) / 7
	}
	num := func() int { return []int{0, 1, -1, 1 << 40, rng.IntN(100)}[rng.IntN(5)] }
	hash := func() Hash {
		var h Hash
		if rng.IntN(3) > 0 {
			for i := range h {
				h[i] = byte(rng.IntN(256))
			}
		}
		return h
	}
	maybe := func() bool { return rng.IntN(2) == 0 }
	bytesOf := func() []byte {
		switch rng.IntN(3) {
		case 0:
			return nil
		case 1:
			return []byte{}
		}
		return []byte(str())
	}
	dc := func() DCValues {
		switch rng.IntN(4) {
		case 0:
			return nil
		case 1:
			return DCValues{}
		case 2:
			return DCValues{str()}
		}
		return DCValues{str(), str(), str()}
	}
	m := &Manifest{BDF: num(), Opset: num(), Unit: str()}
	if maybe() {
		e := &Encryption{Cipher: str(), Manifest: SealedManifest{Part: hash(), Enc: str()}}
		if maybe() {
			e.Keys = []KeySlot{}
			for range rng.IntN(3) {
				e.Keys = append(e.Keys, KeySlot{Type: str(), KDF: str(), Iter: num(), Salt: bytesOf(), Crv: str(), EPK: bytesOf(), Key: bytesOf()})
			}
		}
		m.Encryption = e
	}
	if maybe() {
		for _, n := range DCTerms {
			*m.Meta.DC.Field(n) = dc()
		}
		if maybe() {
			m.Meta.Source, m.Meta.Generator = str(), str()
		}
	}
	if maybe() {
		m.Segment = &Segment{View: str(), From: num(), To: num()}
	}
	if maybe() {
		m.Views = []*View{}
		for range rng.IntN(3) {
			if rng.IntN(6) == 0 {
				m.Views = append(m.Views, nil)
				continue
			}
			v := &View{ID: str(), Kind: str(), Title: str(), TextIndex: str(), Direction: str(), Tile: f32(), Gridlines: maybe(), TilesRef: str()}
			if maybe() {
				v.Pages = []*Page{}
				for range rng.IntN(3) {
					if rng.IntN(5) == 0 {
						v.Pages = append(v.Pages, nil)
						continue
					}
					p := &Page{W: f32(), H: f32()}
					if maybe() {
						p.Body = &RectDef{f32(), f32(), f32(), f32()}
					}
					if maybe() {
						p.Layers = []Layer{}
						for range rng.IntN(3) {
							p.Layers = append(p.Layers, Layer{Role: str(), Obj: hash()})
						}
					}
					v.Pages = append(v.Pages, p)
				}
			}
			if maybe() {
				v.Continuous = &Continuous{f32()}
			}
			if maybe() {
				v.Cols = []Run{{f32(), f32()}}
				v.Rows = []Run{}
			}
			if maybe() {
				v.Freeze = &Freeze{num(), num()}
			}
			if maybe() {
				v.Tiles = map[string]string{}
				for range rng.IntN(4) {
					v.Tiles[str()] = str()
				}
			}
			if maybe() {
				v.Play = &Play{str(), str(), str(), str()}
			}
			m.Views = append(m.Views, v)
		}
	}
	if maybe() {
		m.Tables = []*Table{nil, {ID: str(), Title: str(), Part: str(), Rows: int64(num()), View: str(), Page: num()}}
		if maybe() {
			m.Tables[1].Columns = []TableColumn{{str(), str()}}
		}
	}
	if maybe() {
		m.Parts = []PartEntry{}
		for range rng.IntN(4) {
			m.Parts = append(m.Parts, PartEntry{H: hash(), T: str(), Enc: str(), Len: num(), Size: num(), Off: int64(num()), Sealed: hash()})
		}
	}
	return m
}

func TestManifestJSONWrite(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 12))
	for i := range 3000 {
		m := randManifest(rng)
		want, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		got, err := marshalManifest(m)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%d: %v\n%s\nwant\n%s", i, err, got, want)
		}
		wantI, _ := json.MarshalIndent(m, "", " ")
		if gotI := indentJSON(got); !bytes.Equal(gotI, wantI) {
			t.Fatalf("%d: indented\n%s\nwant\n%s", i, gotI, wantI)
		}
	}
	m := &Manifest{Views: []*View{{Tile: float32(math.NaN())}}}
	if _, err := marshalManifest(m); err == nil {
		t.Error("NaN written")
	}
}

func indentJSON(b []byte) []byte {
	var out bytes.Buffer
	json.Indent(&out, b, "", " ")
	return out.Bytes()
}

// A node is JSON in the order it was written, to be changed and written
// again.
type node struct {
	kind byte // '{', '[' or 0 for a scalar
	keys []string
	vals []*node
	raw  string
}

func parseNode(dec *json.Decoder) *node {
	tok, _ := dec.Token()
	switch tok {
	case json.Delim('{'):
		n := &node{kind: '{'}
		for dec.More() {
			k, _ := dec.Token()
			n.keys = append(n.keys, k.(string))
			n.vals = append(n.vals, parseNode(dec))
		}
		dec.Token()
		return n
	case json.Delim('['):
		n := &node{kind: '['}
		for dec.More() {
			n.vals = append(n.vals, parseNode(dec))
		}
		dec.Token()
		return n
	}
	b, _ := json.Marshal(tok)
	return &node{raw: string(b)}
}

func (n *node) write(b *strings.Builder) {
	switch n.kind {
	case '{':
		b.WriteByte('{')
		for i, k := range n.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			b.Write(kb)
			b.WriteByte(':')
			n.vals[i].write(b)
		}
		b.WriteByte('}')
	case '[':
		b.WriteByte('[')
		for i, v := range n.vals {
			if i > 0 {
				b.WriteByte(',')
			}
			v.write(b)
		}
		b.WriteByte(']')
	default:
		b.WriteString(n.raw)
	}
}

// mutate changes a node at random: what readers meet in files that other
// writers wrote, or that are wrong.
func mutate(rng *rand.Rand, n *node) {
	others := []string{`null`, `"x"`, `"0123456789abcdef0123456789abcdef"`, `1`, `1.5`, `-2`, `1e3`, `1e40`, `true`, `[]`, `{}`, `[null]`, `["a",2]`, `{"a":"b"}`, `[1,2,3]`, `"AAEC"`, `"!!"`}
	for i := range n.vals {
		if rng.IntN(8) == 0 {
			n.vals[i] = &node{raw: others[rng.IntN(len(others))]}
			continue
		}
		mutate(rng, n.vals[i])
	}
	if n.kind == '{' {
		for i := range n.keys {
			if rng.IntN(6) == 0 {
				n.keys[i] = strings.ToUpper(n.keys[i])
			}
		}
		if rng.IntN(4) == 0 {
			n.keys = append(n.keys, "unknown")
			n.vals = append(n.vals, &node{raw: `{"a":[1,{"b":null}],"c":"é"}`})
		}
		if len(n.keys) > 0 && rng.IntN(5) == 0 {
			i := rng.IntN(len(n.keys))
			n.keys = append(n.keys, n.keys[i])
			n.vals = append(n.vals, n.vals[rng.IntN(len(n.vals))])
		}
	}
}

func TestManifestJSONRead(t *testing.T) {
	rng := rand.New(rand.NewPCG(13, 14))
	for i := range 6000 {
		b, _ := json.Marshal(randManifest(rng))
		if i%2 == 1 {
			dec := json.NewDecoder(bytes.NewReader(b))
			n := parseNode(dec)
			mutate(rng, n)
			var sb strings.Builder
			n.write(&sb)
			b = []byte(sb.String())
		}
		if i%10 == 9 {
			b = b[:rng.IntN(len(b))]
		}
		var want, got Manifest
		werr := json.Unmarshal(b, &want)
		gerr := unmarshalManifest(b, &got)
		if (werr == nil) != (gerr == nil) {
			t.Fatalf("%d: %s\nerror %v, want %v", i, b, gerr, werr)
		}
		if werr == nil && !reflect.DeepEqual(got, want) {
			t.Fatalf("%d: %s\n%+v\nwant\n%+v", i, b, got, want)
		}
	}
}

// TestAppendJSON writes pages, views and search text as json.Marshal.
func TestAppendJSON(t *testing.T) {
	rng := rand.New(rand.NewPCG(15, 16))
	for range 2000 {
		m := randManifest(rng)
		for _, v := range m.Views {
			if v == nil {
				continue
			}
			want, _ := json.Marshal(v)
			if got, err := v.AppendJSON(nil); err != nil || !bytes.Equal(got, want) {
				t.Fatalf("view %s, want %s", got, want)
			}
			for _, p := range v.Pages {
				if p == nil {
					continue
				}
				want, _ := json.Marshal(p)
				if got, err := p.AppendJSON(nil); err != nil || !bytes.Equal(got, want) {
					t.Fatalf("page %s, want %s", got, want)
				}
			}
		}
		st := &SearchText{Meta: m.Meta}
		if rng.IntN(3) > 0 {
			st.Views = []ViewText{{ID: "a<b", Kind: "fixed"}, {ID: "v", Kind: "sheet", Title: "t&", Pages: []PageText{{Page: 1, Text: "x>y "}, {Text: ""}}}}
		}
		want, _ := json.Marshal(st)
		if got := st.AppendJSON(nil, true); !bytes.Equal(got, want) {
			t.Fatalf("search text %s, want %s", got, want)
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.Encode(st)
		if got := string(st.AppendJSON(nil, false)) + "\n"; got != buf.String() {
			t.Fatalf("search text %s, want %s", got, buf.String())
		}
	}
}
