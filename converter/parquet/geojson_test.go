package parquet

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestGeoEncodings reads GeoParquet metadata as encoding/json does.
func TestGeoEncodings(t *testing.T) {
	for _, s := range []string{
		`{"version":"1.1.0","primary_column":"geom","columns":{"geom":{"encoding":"WKB","geometry_types":[],"bbox":[1,2,3,4]}}}`,
		`{"COLUMNS":{"a":{"Encoding":"wkb"},"b":null,"a":{}}}`, `{"columns":null}`, `null`, `{"columns":[]}`, `{"columns":{"a":"x"}}`,
		`{"columns":{"a":{"encoding":1}}}`, `{"columns":{}`, `{"columns":{"a":{"encoding":"WKB"}},"columns":{"b":{}}}`,
	} {
		var geo struct {
			Columns map[string]struct {
				Encoding string `json:"encoding"`
			} `json:"columns"`
		}
		werr := json.Unmarshal([]byte(s), &geo)
		var want map[string]string
		if geo.Columns != nil {
			want = map[string]string{}
			for k, v := range geo.Columns {
				want[k] = v.Encoding
			}
		}
		got, ok := geoEncodings([]byte(s))
		if ok != (werr == nil) || ok && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v %v, want %v %v", s, got, ok, want, werr)
		}
	}
}
