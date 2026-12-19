package parquet

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
	"time"
)

// WriteJSON writes what a json.Encoder without HTML escapes wrote.
func TestWriteJSONAsEncoder(t *testing.T) {
	cols := []Column{{Name: "s", Type: String}, {Name: "n", Type: Number}, {Name: "d", Type: Date}, {Name: "t<", Type: DateTime}, {Name: "b", Type: Other}}
	tb := &Table{Columns: cols, Rows: [][]any{
		{"a<&> ", 1.5, time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 2, 3, 4, 5, 6, time.UTC), []byte{1, 2}},
		{nil, int64(-3), nil, nil, [12]byte{1, 2, 3}},
		{"x", true},
		{},
	}}
	old := func(t *Table) string {
		out := make([]map[string]any, len(t.Rows))
		for i, r := range t.Rows {
			o := make(map[string]any, len(t.Columns))
			for j, c := range t.Columns {
				var v any
				if j < len(r) {
					v = r[j]
				}
				switch x := v.(type) {
				case time.Time, []byte:
					v = Text(c, x)
				}
				o[c.Name] = v
			}
			out[i] = o
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.Encode(out)
		return b.String()
	}
	for _, tt := range []*Table{tb, {Columns: cols}, {Columns: cols, Rows: [][]any{}}} {
		var b bytes.Buffer
		if err := WriteJSON(&b, tt); err != nil {
			t.Fatal(err)
		}
		want := old(tt)
		if tt.Rows == nil {
			want = "[]\n" // the old writer made an empty slice of no rows
		}
		if b.String() != want {
			t.Errorf("%s, want %s", b.String(), want)
		}
	}
	if WriteJSON(&bytes.Buffer{}, &Table{Columns: cols[:2], Rows: [][]any{{"", math.NaN()}}}) == nil {
		t.Error("NaN written")
	}
}
