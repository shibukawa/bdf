package kicad

import (
	"github.com/shibukawa/bdf/internal/minijson"
	"math"
	"path"
	"strconv"
	"strings"
	"time"
)

// readProject reads the project's name and text variables.
func (c *conv) readProject(in *input) {
	name := in.pro
	if name == "" {
		name = in.sch
	}
	if name == "" {
		name = in.pcb
	}
	c.project = strings.TrimSuffix(path.Base(name), path.Ext(name))
	c.textVars = map[string]string{}
	if in.proData == nil {
		return
	}
	pro, err := readPro(in.proData)
	if err != nil {
		c.warnf("%s: %v", in.pro, err)
		return
	}
	for k, v := range pro.TextVariables {
		c.textVars[k] = v
	}
	c.schSheetFile = pro.Schematic.PageLayout

	// SCHEMATIC_SETTINGS, with its limits
	s := &c.sch
	d := pro.Schematic.Drawing
	mils := func(v *float64, lo, hi float64, dst *float64) {
		if v != nil && !math.IsNaN(*v) {
			*dst = math.Min(math.Max(*v, lo), hi) * 0.0254
		}
	}
	ratio := func(v *float64, dst *float64) {
		if v != nil && !math.IsNaN(*v) {
			*dst = math.Min(math.Max(*v, 0), 2)
		}
	}
	mils(d.LineThickness, 5, 1000, &s.line)
	mils(d.PinSymbolSize, 0, 1000, &s.pinSymbol)
	ratio(d.TextOffset, &s.textOffset)
	ratio(d.LabelSize, &s.labelBox)
	if d.LabelSize == nil && d.TextOffset != nil && pro.Schematic.Meta.Version < 1 {
		// settings of before the label size had its own ratio
		s.labelBox = s.textOffset
	}
	if d.DashRatio != nil && *d.DashRatio > 0 && *d.DashRatio < 1000 {
		s.dash = *d.DashRatio
	}
	if d.GapRatio != nil && *d.GapRatio > 0 && *d.GapRatio < 1000 {
		s.gap = *d.GapRatio
	}
	for _, nc := range pro.NetSettings.Classes {
		if nc.Name == "Default" {
			mils(nc.WireWidth, 1, 1000, &s.wire)
			mils(nc.BusWidth, 1, 1000, &s.bus)
		}
	}
	choice := 3
	if d.JunctionSize != nil && *d.JunctionSize >= 0 && *d.JunctionSize < len(junctionSizes) {
		choice = *d.JunctionSize
	}
	s.junction = s.wire * junctionSizes[choice]
}

// schSettings are the drawing settings of a schematic (SCHEMATIC_SETTINGS
// and the Default net class of its project), in mm.
type schSettings struct {
	line       float64 // the pen of lines and texts without a width
	wire, bus  float64 // wires and buses without a width
	junction   float64 // the diameter of junctions without one
	textOffset float64 // labels' and pins' distance from their wire, of the text height
	labelBox   float64 // global labels' margin, of the text height
	pinSymbol  float64 // the size of pin decorations (0: from the pin's texts)
	dash, gap  float64 // dashes and gaps, of the line width
}

var defaultSchSettings = schSettings{
	line:       schLineWidth,
	wire:       schLineWidth,
	bus:        schBusWidth,
	junction:   schJunctionDiam,
	textOffset: 0.15,
	labelBox:   0.375,
	pinSymbol:  0.635, // 25 mils
	dash:       12,
	gap:        3,
}

// junctionSizes are the junction sizes a project chooses from, times the
// wire width (none, smallest, small, default, large, largest).
var junctionSizes = []float64{0, 1.7, 4, 6, 9, 12}

// pinTextOffset is the distance of pins' texts from the pin: 24 mils times
// the text offset ratio, in whole mils.
func (s *schSettings) pinTextOffset() float64 {
	return math.Round(24*s.textOffset) * 0.0254
}

// readWorksheet reads the drawing sheet a project names (relative to the
// project, ${KIPRJMOD} standing for its directory), or returns the default
// one.
func (c *conv) readWorksheet(from, name string) *worksheet {
	name = strings.TrimSpace(name)
	if name == "" {
		return defaultWorksheet
	}
	name = strings.TrimPrefix(strings.TrimPrefix(name, "${KIPRJMOD}"), "$(KIPRJMOD)")
	name = strings.TrimLeft(strings.ReplaceAll(name, `\`, "/"), "/")
	if c.refs == nil {
		c.warnf("the drawing sheet %s was not given with the schematic: the default one is drawn", name)
		return defaultWorksheet
	}
	b, _, err := c.readRef(from, name)
	if err != nil {
		c.warnf("the drawing sheet %s is not among the files given: the default one is drawn", name)
		return defaultWorksheet
	}
	ws, err := parseWorksheet(b)
	if err != nil {
		c.warnf("drawing sheet %s: %v; the default one is drawn", name, err)
		return defaultWorksheet
	}
	return ws
}

// replaceTextVars replaces each ${NAME} of s (NAME without braces) with
// what f makes of it: the matches of \$\{([^{}]*)\}, without regexp.
func replaceTextVars(s string, f func(m string) string) string {
	var b strings.Builder
	last := 0
	for i := 0; i+1 < len(s); i++ {
		if s[i] != '$' || s[i+1] != '{' {
			continue
		}
		j := strings.IndexAny(s[i+2:], "{}")
		if j < 0 || s[i+2+j] != '}' {
			continue
		}
		end := i + 2 + j + 1
		b.WriteString(s[last:i])
		b.WriteString(f(s[i:end]))
		last = end
		i = end - 1
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// expand replaces the ${VARIABLE} references of a text: lookup resolves
// the names of the item's context (fields of a symbol, the page's
// variables); then the project's variables. Unknown ones stay as they are.
func (c *conv) expand(s string, lookup func(name string) (string, bool)) string {
	s = unescape(s)
	if !strings.Contains(s, "${") {
		return s
	}
	for range 4 { // variables may refer to variables
		out := replaceTextVars(s, func(m string) string {
			name := m[2 : len(m)-1]
			if lookup != nil {
				if v, ok := lookup(name); ok {
					return v
				}
			}
			if v, ok := c.textVars[name]; ok {
				return v
			}
			switch name {
			case "PROJECTNAME":
				return c.project
			case "CURRENT_DATE":
				return time.Now().Format("2006-01-02")
			}
			return m
		})
		if out == s {
			break
		}
		s = out
	}
	return s
}

// kicadVersion is the text of ${KICAD_VERSION}: KiCad's name and the
// version that saved the file.
func kicadVersion(file *node) string {
	if v := file.str("generator_version"); v != "" {
		return "KiCad E.D.A. " + v
	}
	return "KiCad E.D.A."
}

// escapes are the {tokens} KiCad writes for characters that net names
// cannot hold, and shows as the characters (UnescapeString).
var escapes = map[string]string{
	"dblquote": `"`, "quote": "'", "lt": "<", "gt": ">", "backslash": `\`, "slash": "/", "bar": "|",
	"comma": ",", "colon": ":", "space": " ", "dollar": "$", "tab": "\t", "return": "\n", "brace": "{",
}

// unescape replaces the escapes of a text with their characters.
func unescape(s string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	// the matches of \{(dblquote|quote|…|brace)\}: a name between braces
	var b strings.Builder
	last := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '{' {
			continue
		}
		j := strings.IndexByte(s[i+1:], '}')
		if j < 0 {
			break
		}
		v, ok := escapes[s[i+1:i+1+j]]
		if !ok {
			continue
		}
		b.WriteString(s[last:i])
		b.WriteString(v)
		last = i + 1 + j + 1
		i = last - 1
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// project is what the converter reads of a .kicad_pro file.
type project struct {
	TextVariables map[string]string `json:"text_variables"`
	Schematic     struct {
		PageLayout string `json:"page_layout_descr_file"`
		Drawing    struct {
			LineThickness *float64 `json:"default_line_thickness"` // mils
			TextOffset    *float64 `json:"text_offset_ratio"`
			LabelSize     *float64 `json:"label_size_ratio"`
			PinSymbolSize *float64 `json:"pin_symbol_size"` // mils
			JunctionSize  *int     `json:"junction_size_choice"`
			DashRatio     *float64 `json:"dashed_lines_dash_length_ratio"`
			GapRatio      *float64 `json:"dashed_lines_gap_length_ratio"`
		} `json:"drawing"`
		Meta struct {
			Version int `json:"version"`
		} `json:"meta"`
	} `json:"schematic"`
	NetSettings struct {
		Classes []netClass `json:"classes"`
	} `json:"net_settings"`
}

type netClass struct {
	Name      string   `json:"name"`
	WireWidth *float64 `json:"wire_width"` // mils
	BusWidth  *float64 `json:"bus_width"`
}

// readPro reads a .kicad_pro file as json.Unmarshal reads it into a
// project (without encoding/json: project_test.go compares them).
func readPro(b []byte) (*project, error) {
	var pro project
	d := minijson.NewDecoder(b)
	if d.Open('{', "main.project") {
		for first := true; d.Next('{', first); first = false {
			switch minijson.Pick(d.Name, "text_variables", "schematic", "net_settings") {
			case "text_variables":
				if d.Null() {
					pro.TextVariables = nil
					break
				}
				if d.Peek() == '{' && pro.TextVariables == nil {
					pro.TextVariables = map[string]string{}
				}
				if d.Open('{', "map[string]string") {
					for first := true; d.Next('{', first); first = false {
						name, v := d.Name, ""
						if d.String(&v) == nil {
							pro.TextVariables[name] = v
						}
					}
				}
			case "schematic":
				readSchematic(d, &pro)
			case "net_settings":
				if !d.Open('{', "struct") {
					break
				}
				for first := true; d.Next('{', first); first = false {
					if minijson.Pick(d.Name, "classes") == "" {
						d.Skip()
						continue
					}
					readClasses(d, &pro.NetSettings.Classes)
				}
			default:
				d.Skip()
			}
		}
	}
	if err := d.End(); err != nil {
		return nil, err
	}
	return &pro, nil
}

func readSchematic(d *minijson.Decoder, pro *project) {
	if !d.Open('{', "struct") {
		return
	}
	sch := &pro.Schematic
	for first := true; d.Next('{', first); first = false {
		switch minijson.Pick(d.Name, "page_layout_descr_file", "drawing", "meta") {
		case "page_layout_descr_file":
			d.String(&sch.PageLayout)
		case "drawing":
			if !d.Open('{', "struct") {
				break
			}
			dr := &sch.Drawing
			for first := true; d.Next('{', first); first = false {
				switch minijson.Pick(d.Name, "default_line_thickness", "text_offset_ratio", "label_size_ratio", "pin_symbol_size", "junction_size_choice", "dashed_lines_dash_length_ratio", "dashed_lines_gap_length_ratio") {
				case "default_line_thickness":
					d.FloatPtr(&dr.LineThickness, 64, "float64")
				case "text_offset_ratio":
					d.FloatPtr(&dr.TextOffset, 64, "float64")
				case "label_size_ratio":
					d.FloatPtr(&dr.LabelSize, 64, "float64")
				case "pin_symbol_size":
					d.FloatPtr(&dr.PinSymbolSize, 64, "float64")
				case "junction_size_choice":
					if d.Null() {
						dr.JunctionSize = nil
						break
					}
					var n int64
					if dr.JunctionSize != nil {
						n = int64(*dr.JunctionSize)
					}
					if d.Int(&n, strconv.IntSize, "int") == nil {
						v := int(n)
						dr.JunctionSize = &v
					}
				case "dashed_lines_dash_length_ratio":
					d.FloatPtr(&dr.DashRatio, 64, "float64")
				case "dashed_lines_gap_length_ratio":
					d.FloatPtr(&dr.GapRatio, 64, "float64")
				default:
					d.Skip()
				}
			}
		case "meta":
			if !d.Open('{', "struct") {
				break
			}
			for first := true; d.Next('{', first); first = false {
				if minijson.Pick(d.Name, "version") == "" {
					d.Skip()
					continue
				}
				n := int64(sch.Meta.Version)
				if d.Int(&n, strconv.IntSize, "int") == nil {
					sch.Meta.Version = int(n)
				}
			}
		default:
			d.Skip()
		}
	}
}

// readClasses reads the net classes as encoding/json reads a slice: the
// elements there are decoded into, [] is empty, null is nil.
func readClasses(d *minijson.Decoder, cs *[]netClass) {
	if d.Null() {
		*cs = nil
		return
	}
	v, n := *cs, 0
	if d.Open('[', "[]struct") {
		for first := true; d.Next('[', first); first = false {
			if n >= len(v) {
				v = append(v, netClass{})
			}
			c := &v[n]
			n++
			if !d.Open('{', "struct") {
				continue
			}
			for first := true; d.Next('{', first); first = false {
				switch minijson.Pick(d.Name, "name", "wire_width", "bus_width") {
				case "name":
					d.String(&c.Name)
				case "wire_width":
					d.FloatPtr(&c.WireWidth, 64, "float64")
				case "bus_width":
					d.FloatPtr(&c.BusWidth, 64, "float64")
				default:
					d.Skip()
				}
			}
		}
	}
	if d.Err() != nil {
		return
	}
	if v == nil {
		v = []netClass{}
	}
	*cs = v[:n]
}
