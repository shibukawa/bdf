package gerber

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/shibukawa/bdf/internal/minijson/jsontest"
)

// readJob reads job files as json.Unmarshal reads them.
func TestReadJobAsJSON(t *testing.T) {
	rng := rand.New(rand.NewPCG(83, 84))
	seed := `{"Header":{"GenerationSoftware":{"Vendor":"KiCad"},"CreationDate":"2024-01-02T03:04:05+09:00"},
	"GeneralSpecs":{"ProjectId":{"Name":"board","GUID":"x"},"Size":{"X":10,"Y":20},"Finish":"ENIG"},
	"FilesAttributes":[{"Path":"a-F_Cu.gbr","FileFunction":"Copper,L1,Top","FilePolarity":"Positive"},{"Path":"b.gbr"}],
	"MaterialStackup":[{"Type":"Legend","Color":"White","Name":"Top Silk"},{"Type":"Copper","Thickness":0.035}]}`
	for i := range 6000 {
		b := []byte(seed)
		if i > 0 {
			b = jsontest.Mutate(rng, b)
		}
		if i%10 == 9 {
			b = b[:rng.IntN(len(b))]
		}
		var want jobFile
		werr := json.Unmarshal(b, &want)
		got, gerr := readJob(b)
		if (werr == nil) != (gerr == nil) || werr == nil && !reflect.DeepEqual(*got, want) {
			t.Fatalf("%s: %+v %v, want %+v %v", b, got, gerr, want, werr)
		}
	}
}
