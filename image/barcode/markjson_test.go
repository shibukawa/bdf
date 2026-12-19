package barcode

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
)

// TestMarkJSON checks the payload against encoding/json, both ways.
func TestMarkJSON(t *testing.T) {
	rng := rand.New(rand.NewPCG(21, 22))
	strs := []string{"", "QR", "code128", "<&>\"\\\n", "日本\xff", "12345"}
	for range 3000 {
		m := Mark{Kind: strs[rng.IntN(len(strs))], Text: strs[rng.IntN(len(strs))], Level: strs[rng.IntN(len(strs))],
			Quiet: rng.IntN(5) - 1, NoText: rng.IntN(2) == 0}
		for i := range m.Box {
			m.Box[i] = math.Float32frombits(rng.Uint32()&^(0xff<<23) | uint32(rng.IntN(254)+1)<<23)
		}
		want, _ := json.Marshal(m)
		if got := m.json(); string(got) != string(want) {
			t.Fatalf("%s, want %s", got, want)
		}
	}
	for _, s := range []string{
		`{"kind":"qr","text":"a","box":[1,2,3,4]}`, `{"KIND":"qr","Box":[1,2]}`, `{"box":[1,2,3,4,5]}`, `{"box":null,"quiet":null}`,
		`{"quiet":1.5}`, `{"box":"x"}`, `{"noText":1}`, `{"unknown":{"a":[1]},"text":"é"}`, `[]`, `null`, `{"kind":"a"} x`, `{"box":[1e39]}`,
	} {
		var want, got Mark
		werr := json.Unmarshal([]byte(s), &want)
		gerr := got.parse([]byte(s))
		if (werr == nil) != (gerr == nil) || werr == nil && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v %v, want %+v %v", s, got, gerr, want, werr)
		}
	}
}
