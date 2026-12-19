package drawio

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/shibukawa/bdf/internal/minijson/jsontest"
)

// The JSON of styles is read as json.Unmarshal reads it.
func TestStyleJSON(t *testing.T) {
	rng := rand.New(rand.NewPCG(71, 72))
	seeds := []string{`[[0,0.5,1],[1,0.5,0,2,3],null]`, `[]`, `null`, `[[0,1],5]`, `[0.25,"x"]`, `{"a":1}`, `[[0,`, `[[1e400]]`}
	for i := range 5000 {
		s := seeds[rng.IntN(len(seeds))]
		if i%2 == 1 && json.Valid([]byte(s)) {
			s = string(jsontest.Mutate(rng, []byte(s)))
		}
		var want [][]any
		werr := json.Unmarshal([]byte(s), &want)
		got, ok := jsonArrays(s)
		if ok != (werr == nil) || ok && !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: %#v %v, want %#v %v", s, got, ok, want, werr)
		}
		var x any
		werr = json.Unmarshal([]byte(s), &x)
		wa, _ := x.([]any)
		ga, ok := parseJSONArray(s)
		if ok != (werr == nil) || ok && !reflect.DeepEqual(ga, wa) {
			t.Fatalf("%s: %#v %v, want %#v %v", s, ga, ok, wa, werr)
		}
	}
}
