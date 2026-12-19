package minijson

import (
	"bytes"
	"encoding/json"
	"math"
	"math/rand/v2"
	"testing"
)

func TestString(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	cases := []string{"", "a", "<a href=\"x\">&amp;</a>", "\\/\b\f\n\r\t\x00\x1f\x7f", "\u2028\u2029", "日本語", "\xff\xfe", "a\xe3\x81", "\U0001F600"}
	for range 3000 {
		b := make([]byte, rng.IntN(12))
		for i := range b {
			b[i] = byte(rng.IntN(256))
		}
		cases = append(cases, string(b))
	}
	for _, s := range cases {
		want, _ := json.Marshal(s)
		var w Writer
		w.String(s)
		if !bytes.Equal(w.B, want) {
			t.Fatalf("%q: %s, want %s", s, w.B, want)
		}
		var got string
		d := NewDecoder(want)
		if err := d.String(&got); err != nil || d.End() != nil {
			t.Fatalf("%s: %v", want, err)
		}
		var back string
		json.Unmarshal(want, &back)
		if got != back {
			t.Fatalf("%s: %q, want %q", want, got, back)
		}
	}
}

func TestFloat(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	vals := []float64{0, math.Copysign(0, -1), 1, -1, 0.1, 1e-6, 9.99e-7, 1e20, 1e21, 123456789, 1.5e-9, math.MaxFloat32, math.SmallestNonzeroFloat32}
	for range 5000 {
		vals = append(vals, math.Float64frombits(rng.Uint64()), float64(math.Float32frombits(rng.Uint32())), rng.Float64()*1000, math.Ldexp(rng.Float64(), rng.IntN(160)-80))
	}
	for _, f := range vals {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			continue
		}
		f32 := float32(f)
		if !math.IsInf(float64(f32), 0) {
			want, _ := json.Marshal(f32)
			var w Writer
			w.Float(float64(f32), 32)
			if !bytes.Equal(w.B, want) {
				t.Fatalf("float32 %v: %s, want %s", f32, w.B, want)
			}
		}
		want, _ := json.Marshal(f)
		var w Writer
		w.Float(f, 64)
		if !bytes.Equal(w.B, want) {
			t.Fatalf("float64 %v: %s, want %s", f, w.B, want)
		}
	}
	var w Writer
	w.Float(math.NaN(), 32)
	if w.Err == nil {
		t.Error("NaN written")
	}
}

func TestIndent(t *testing.T) {
	for _, s := range []string{`{}`, `[]`, `{"a":[],"b":{},"c":[1,{"d":"x,:{}[]\"y"}],"e":null}`, `[[[]]]`, `"s"`, `1`} {
		var want bytes.Buffer
		json.Indent(&want, []byte(s), "", " ")
		if got := Indent([]byte(s), "", " "); string(got) != want.String() {
			t.Errorf("%s:\n%s\nwant\n%s", s, got, want.String())
		}
	}
}

// TestSkip reads random JSON-ish bytes: valid exactly when encoding/json
// says so.
func TestSkip(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	atoms := []string{"{", "}", "[", "]", ",", ":", `"a"`, `"\u00e9"`, `"\ud83d\ude00"`, `"\x"`, "1", "-0.5e3", "01", "1.", "true", "nul", "null", " ", "\n", `"`, "\x01"}
	for range 20000 {
		var b []byte
		for range rng.IntN(10) {
			b = append(b, atoms[rng.IntN(len(atoms))]...)
		}
		d := NewDecoder(b)
		err := d.Skip()
		if err == nil {
			err = d.End()
		}
		if (err == nil) != json.Valid(b) {
			t.Fatalf("%q: %v, valid %v", b, err, json.Valid(b))
		}
	}
	deep := bytes.Repeat([]byte("["), MaxDepth+1)
	if NewDecoder(deep).Skip() == nil {
		t.Error("too deep")
	}
}
