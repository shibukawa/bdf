package barcode

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/shibukawa/bdf"
	"github.com/shibukawa/bdf/internal/minijson"
)

// Mark is what a BARCODE mark of a drawing says (bdf.MarkBarcode,
// docs/spec.md §7.8): the symbol that the drawing after it draws, and the
// box it is drawn in. A printer of labels prints such a symbol with its
// own barcode commands, and a raster of few dots an inch draws its
// modules on whole dots; anything else draws the drawing as it is.
type Mark struct {
	// Kind is the symbology, and Text what the symbol says (with the
	// check digit Encode adds).
	Kind string `json:"kind"`
	Text string `json:"text"`
	// Level is the level of error correction of a QR code.
	Level string `json:"level,omitempty"`
	// Quiet is Options.Quiet: 0 the quiet zone of the symbology, -1
	// none, else its modules.
	Quiet int `json:"quiet,omitempty"`
	// NoText is set when the drawing has no digits under the bars.
	NoText bool `json:"noText,omitempty"`
	// Box is the box the symbol and its quiet zone are drawn in (x, y,
	// width, height), in the units of the drawing after the mark: the box
	// of Symbol.Path.
	Box [4]float32 `json:"box"`
}

// Mark returns the payload of the BARCODE mark of the symbol drawn in the
// box at (x, y) of the size w × h, as Path draws it.
func (s *Symbol) Mark(x, y, w, h float32) string {
	m := Mark{Kind: s.Kind, Text: s.Text, Level: s.opts.Level, Quiet: s.opts.Quiet, NoText: s.noText, Box: [4]float32{x, y, w, h}}
	if s.Kind == QR && m.Level == "" {
		m.Level = "M"
	}
	if m.Quiet < 0 {
		m.Quiet = NoQuiet
	}
	return string(m.json())
}

// json is the payload, as json.Marshal writes it (without its reflection).
func (m *Mark) json() []byte {
	w := &minijson.Writer{B: make([]byte, 0, 96+len(m.Text))}
	w.Raw(`{"kind":`)
	w.String(m.Kind)
	w.Key("text", false)
	w.String(m.Text)
	if m.Level != "" {
		w.Key("level", false)
		w.String(m.Level)
	}
	if m.Quiet != 0 {
		w.Key("quiet", false)
		w.Int(int64(m.Quiet))
	}
	if m.NoText {
		w.Key("noText", false)
		w.Bool(true)
	}
	w.Raw(`,"box":[`)
	for i, v := range m.Box {
		if i > 0 {
			w.Raw(",")
		}
		w.Float(float64(v), 32)
	}
	w.Raw("]}")
	return w.B
}

// parse reads a payload as json.Unmarshal does.
func (m *Mark) parse(b []byte) error {
	d := minijson.NewDecoder(b)
	d.Object("barcode.Mark", func(name string) error {
		switch name := pickName(name, "kind", "text", "level", "quiet", "noText", "box"); name {
		case "kind":
			d.String(&m.Kind)
		case "text":
			d.String(&m.Text)
		case "level":
			d.String(&m.Level)
		case "quiet":
			n := int64(m.Quiet)
			if d.Int(&n, strconv.IntSize, "int") == nil {
				m.Quiet = int(n)
			}
		case "noText":
			d.Bool(&m.NoText)
		case "box":
			if d.Null() {
				break
			}
			n := 0
			d.Array("[4]float32", func(i int) error {
				if i < len(m.Box) {
					f := float64(m.Box[i])
					if d.Float(&f, 32, "float32") == nil {
						m.Box[i] = float32(f)
					}
					n = i + 1
				} else {
					d.Skip()
				}
				return d.Err()
			})
			for ; n < len(m.Box) && d.Err() == nil; n++ {
				m.Box[n] = 0
			}
		default:
			d.Skip()
		}
		return d.Err()
	})
	return d.End()
}

// pickName matches a member's name as encoding/json: exactly, or else
// without regard to case.
func pickName(name string, names ...string) string {
	for _, n := range names {
		if name == n {
			return n
		}
	}
	for _, n := range names {
		if strings.EqualFold(name, n) {
			return n
		}
	}
	return ""
}

// Fill draws the symbol in the box at (x, y) of the size w × h on an
// object, in its fill colour, after the BARCODE mark that says what it
// is.
func (s *Symbol) Fill(o *bdf.Object, x, y, w, h float32) {
	o.Mark(bdf.MarkBarcode, s.Mark(x, y, w, h))
	o.FillPath(o.AddPath(s.Path(x, y, w, h)), bdf.NonZero)
}

// ParseMark reads the payload of a BARCODE mark.
func ParseMark(payload string) (*Mark, error) {
	if len(payload) > MaxText*2+256 {
		return nil, fmt.Errorf("barcode: a mark of %d bytes", len(payload))
	}
	var m Mark
	if err := m.parse([]byte(payload)); err != nil {
		return nil, fmt.Errorf("barcode: the mark: %w", err)
	}
	if Kind(m.Kind) == "" {
		return nil, fmt.Errorf("barcode: the mark: %q is not a symbology", m.Kind)
	}
	m.Kind = Kind(m.Kind)
	for _, v := range m.Box {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return nil, fmt.Errorf("barcode: the mark: a box of %v", m.Box)
		}
	}
	if m.Box[2] <= 0 || m.Box[3] <= 0 {
		return nil, fmt.Errorf("barcode: the mark: an empty box")
	}
	return &m, nil
}

// Symbol makes the symbol of a mark again.
func (m *Mark) Symbol() (*Symbol, error) {
	return Encode(m.Kind, m.Text, &Options{Level: m.Level, Quiet: m.Quiet, NoText: m.NoText})
}

// Bars returns the columns of the symbol's first and last dark modules
// (x1 is past the last): the symbol without its quiet zone.
func (s *Symbol) Bars() (x0, x1 int) {
	x0, x1 = s.W, 0
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			if s.mods[y*s.W+x] {
				x0, x1 = min(x0, x), max(x1, x+1)
			}
		}
	}
	if x1 <= x0 {
		return 0, 0
	}
	return x0, x1
}

// HasText reports whether Path draws digits under the bars.
func (s *Symbol) HasText() bool {
	return !s.noText && (s.Kind == EAN13 || s.Kind == EAN8 || s.Kind == UPCA) && len(s.Text) > 0
}

// BarHeight returns the height of the bars of the symbol drawn in a box
// w × h by Path: h less the room of the digits.
func (s *Symbol) BarHeight(w, h float32) float32 {
	if !s.HasText() || w <= 0 || h <= 0 {
		return h
	}
	digitScale := min(h*0.22/750, w/float32(len(s.Text)*620))
	return h - float32(float32(digitScale*750)*1.25)
}
