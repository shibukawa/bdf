package kicad

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/shibukawa/bdf/internal/minijson/jsontest"
)

// readPro reads .kicad_pro files as json.Unmarshal reads them.
func TestReadProAsJSON(t *testing.T) {
	rng := rand.New(rand.NewPCG(81, 82))
	seed := `{"meta":{"filename":"a.kicad_pro","version":1},"text_variables":{"REV":"A","X":null},
	"schematic":{"page_layout_descr_file":"p.kicad_wks","drawing":{"default_line_thickness":6.0,"text_offset_ratio":0.15,
	"label_size_ratio":0.375,"pin_symbol_size":25,"junction_size_choice":3,"dashed_lines_dash_length_ratio":12,
	"dashed_lines_gap_length_ratio":3},"meta":{"version":1}},
	"net_settings":{"classes":[{"name":"Default","wire_width":6,"bus_width":12,"clearance":0.2},{"name":"Power","wire_width":null}]}}`
	for i := range 6000 {
		b := []byte(seed)
		if i > 0 {
			b = jsontest.Mutate(rng, b)
		}
		if i%10 == 9 {
			b = b[:rng.IntN(len(b))]
		}
		var want project
		werr := json.Unmarshal(b, &want)
		got, gerr := readPro(b)
		if (werr == nil) != (gerr == nil) || werr == nil && !reflect.DeepEqual(*got, want) {
			t.Fatalf("%s: %+v %v, want %+v %v", b, got, gerr, want, werr)
		}
	}
}
