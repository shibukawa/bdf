package bdf

import (
	"slices"
	"strconv"
	"strings"

	"github.com/shibukawa/bdf/internal/minijson"
)

// The JSON of manifests, written and read without encoding/json (whose
// reflection keeps the methods and type information of every type a program
// puts in an interface: about 550 KB of the converters). What is written is
// what json.Marshal writes from the struct tags of manifest.go, byte for
// byte, and what is read is what json.Unmarshal reads; manifest_json_test.go
// checks both against encoding/json. The code is loops rather than
// callbacks: closures cost the most in the wasm builds.

// marshalManifest returns the JSON of a manifest, as json.Marshal.
func marshalManifest(m *Manifest) ([]byte, error) {
	w := &minijson.Writer{B: make([]byte, 0, 256+len(m.Parts)*128)}
	writeManifest(w, m)
	if w.Err != nil {
		return nil, w.Err
	}
	return w.B, nil
}

// unmarshalManifest reads the JSON of a manifest into m, as json.Unmarshal.
func unmarshalManifest(b []byte, m *Manifest) error {
	d := minijson.NewDecoder(b)
	readManifestJSON(d, m)
	return d.End()
}

// pick returns which of names a member's name is: the same, or else the same
// but for case (as encoding/json matches them); "" for none.
func pick(name string, names ...string) string {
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

func writeManifest(w *minijson.Writer, m *Manifest) {
	w.Raw(`{"bdf":`)
	w.Int(int64(m.BDF))
	if e := m.Encryption; e != nil {
		w.Raw(`,"encryption":{"cipher":`)
		w.String(e.Cipher)
		w.Raw(`,"keys":`)
		if e.Keys == nil {
			w.Raw("null")
		} else {
			w.Raw("[")
			for i := range e.Keys {
				if i > 0 {
					w.Raw(",")
				}
				writeKeySlot(w, &e.Keys[i])
			}
			w.Raw("]")
		}
		w.Raw(`,"manifest":{"part":`)
		w.String(e.Manifest.Part.String())
		w.Raw(`,"enc":`)
		w.String(e.Manifest.Enc)
		w.Raw("}}")
	}
	if m.Opset != 0 {
		w.Raw(`,"opset":`)
		w.Int(int64(m.Opset))
	}
	if m.Unit != "" {
		w.Raw(`,"unit":`)
		w.String(m.Unit)
	}
	if !m.Meta.DC.allNil() || m.Meta.Source != "" || m.Meta.Generator != "" { // omitzero
		w.Raw(`,"meta":`)
		writeMeta(w, &m.Meta)
	}
	if s := m.Segment; s != nil {
		w.Raw(`,"segment":{"view":`)
		w.String(s.View)
		w.Raw(`,"from":`)
		w.Int(int64(s.From))
		w.Raw(`,"to":`)
		w.Int(int64(s.To))
		w.Raw("}")
	}
	if len(m.Views) > 0 {
		w.Raw(`,"views":[`)
		for i, v := range m.Views {
			if i > 0 {
				w.Raw(",")
			}
			writeView(w, v)
		}
		w.Raw("]")
	}
	if len(m.Tables) > 0 {
		w.Raw(`,"tables":[`)
		for i, t := range m.Tables {
			if i > 0 {
				w.Raw(",")
			}
			writeTable(w, t)
		}
		w.Raw("]")
	}
	w.Raw(`,"parts":`)
	if m.Parts == nil {
		w.Raw("null")
	} else {
		w.Raw("[")
		for i := range m.Parts {
			if i > 0 {
				w.Raw(",")
			}
			writePart(w, &m.Parts[i])
		}
		w.Raw("]")
	}
	w.Raw("}")
}

func writeKeySlot(w *minijson.Writer, s *KeySlot) {
	w.Raw(`{"type":`)
	w.String(s.Type)
	w.Raw(`,"kdf":`)
	w.String(s.KDF)
	if s.Iter != 0 {
		w.Raw(`,"iter":`)
		w.Int(int64(s.Iter))
	}
	if len(s.Salt) > 0 {
		w.Raw(`,"salt":`)
		w.Bytes(s.Salt)
	}
	if s.Crv != "" {
		w.Raw(`,"crv":`)
		w.String(s.Crv)
	}
	if len(s.EPK) > 0 {
		w.Raw(`,"epk":`)
		w.Bytes(s.EPK)
	}
	w.Raw(`,"key":`)
	w.Bytes(s.Key)
	w.Raw("}")
}

func writeMeta(w *minijson.Writer, m *Meta) {
	w.Raw("{")
	first := true
	if !m.DC.IsZero() {
		w.Key("dc", first)
		first = false
		w.Raw("{")
		f := true
		for _, name := range DCTerms {
			v := *m.DC.Field(name)
			if len(v) == 0 {
				continue
			}
			w.Key(name, f)
			f = false
			// DCValues has its own MarshalJSON, whose output a json.Encoder
			// copies with <, > and & escaped even after SetEscapeHTML(false)
			noHTML := w.NoHTML
			w.NoHTML = false
			v.write(w)
			w.NoHTML = noHTML
		}
		w.Raw("}")
	}
	if m.Source != "" {
		w.Key("source", first)
		first = false
		w.String(m.Source)
	}
	if m.Generator != "" {
		w.Key("generator", first)
		w.String(m.Generator)
	}
	w.Raw("}")
}

// allNil reports whether every element is nil: the zero value, which
// omitzero leaves out of the manifest (IsZero is about values).
func (dc *DublinCore) allNil() bool {
	for _, name := range DCTerms {
		if *dc.Field(name) != nil {
			return false
		}
	}
	return true
}

// write writes one value as a string and several as an array.
func (v DCValues) write(w *minijson.Writer) {
	switch {
	case len(v) == 1:
		w.String(v[0])
	case v == nil:
		w.Raw("null")
	default:
		w.Raw("[")
		for i, s := range v {
			if i > 0 {
				w.Raw(",")
			}
			w.String(s)
		}
		w.Raw("]")
	}
}

func writeFloats(w *minijson.Writer, fs ...float32) {
	for i, f := range fs {
		if i > 0 {
			w.Raw(",")
		}
		w.Float(float64(f), 32)
	}
}

func writeView(w *minijson.Writer, v *View) {
	if v == nil {
		w.Raw("null")
		return
	}
	w.Raw(`{"id":`)
	w.String(v.ID)
	w.Raw(`,"kind":`)
	w.String(v.Kind)
	if v.Title != "" {
		w.Raw(`,"title":`)
		w.String(v.Title)
	}
	if v.TextIndex != "" {
		w.Raw(`,"textIndex":`)
		w.String(v.TextIndex)
	}
	if len(v.Pages) > 0 {
		w.Raw(`,"pages":[`)
		for i, p := range v.Pages {
			if i > 0 {
				w.Raw(",")
			}
			writePage(w, p)
		}
		w.Raw("]")
	}
	if v.Continuous != nil {
		w.Raw(`,"continuous":{"gap":`)
		w.Float(float64(v.Continuous.Gap), 32)
		w.Raw("}")
	}
	if v.Direction != "" {
		w.Raw(`,"direction":`)
		w.String(v.Direction)
	}
	if v.Tile != 0 {
		w.Raw(`,"tile":`)
		w.Float(float64(v.Tile), 32)
	}
	for k, rs := range [2][]Run{v.Cols, v.Rows} {
		if len(rs) == 0 {
			continue
		}
		w.Raw([2]string{`,"cols":[`, `,"rows":[`}[k])
		for i, r := range rs {
			if i > 0 {
				w.Raw(",")
			}
			w.Raw("[")
			writeFloats(w, r[0], r[1])
			w.Raw("]")
		}
		w.Raw("]")
	}
	if f := v.Freeze; f != nil {
		w.Raw(`,"freeze":{`)
		if f.Cols != 0 {
			w.Raw(`"cols":`)
			w.Int(int64(f.Cols))
		}
		if f.Rows != 0 {
			w.Key("rows", f.Cols == 0)
			w.Int(int64(f.Rows))
		}
		w.Raw("}")
	}
	if v.Gridlines {
		w.Raw(`,"gridlines":true`)
	}
	if len(v.Tiles) > 0 {
		keys := make([]string, 0, len(v.Tiles))
		for k := range v.Tiles {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		w.Raw(`,"tiles":{`)
		for i, k := range keys {
			w.Key(k, i == 0)
			w.String(v.Tiles[k])
		}
		w.Raw("}")
	}
	if v.TilesRef != "" {
		w.Raw(`,"tilesRef":`)
		w.String(v.TilesRef)
	}
	if p := v.Play; p != nil {
		w.Raw(`,"play":{`)
		first := true
		for i, s := range [4]string{p.Seq, p.Audio, p.Type, p.Cues} {
			if s != "" {
				w.Key([4]string{"seq", "audio", "type", "cues"}[i], first)
				first = false
				w.String(s)
			}
		}
		w.Raw("}")
	}
	w.Raw("}")
}

func writePage(w *minijson.Writer, p *Page) {
	if p == nil {
		w.Raw("null")
		return
	}
	w.Raw(`{"w":`)
	w.Float(float64(p.W), 32)
	w.Raw(`,"h":`)
	w.Float(float64(p.H), 32)
	if b := p.Body; b != nil {
		w.Raw(`,"body":{"x":`)
		w.Float(float64(b.X), 32)
		w.Raw(`,"y":`)
		w.Float(float64(b.Y), 32)
		w.Raw(`,"w":`)
		w.Float(float64(b.W), 32)
		w.Raw(`,"h":`)
		w.Float(float64(b.H), 32)
		w.Raw("}")
	}
	w.Raw(`,"layers":`)
	if p.Layers == nil {
		w.Raw("null")
	} else {
		w.Raw("[")
		for i, l := range p.Layers {
			if i > 0 {
				w.Raw(",")
			}
			w.Raw(`{"role":`)
			w.String(l.Role)
			w.Raw(`,"obj":`)
			w.String(l.Obj.String())
			w.Raw("}")
		}
		w.Raw("]")
	}
	w.Raw("}")
}

func writeTable(w *minijson.Writer, t *Table) {
	if t == nil {
		w.Raw("null")
		return
	}
	w.Raw(`{"id":`)
	w.String(t.ID)
	if t.Title != "" {
		w.Raw(`,"title":`)
		w.String(t.Title)
	}
	w.Raw(`,"part":`)
	w.String(t.Part)
	w.Raw(`,"rows":`)
	w.Int(t.Rows)
	w.Raw(`,"columns":`)
	if t.Columns == nil {
		w.Raw("null")
	} else {
		w.Raw("[")
		for i, c := range t.Columns {
			if i > 0 {
				w.Raw(",")
			}
			w.Raw(`{"name":`)
			w.String(c.Name)
			w.Raw(`,"type":`)
			w.String(c.Type)
			w.Raw("}")
		}
		w.Raw("]")
	}
	if t.View != "" {
		w.Raw(`,"view":`)
		w.String(t.View)
	}
	if t.Page != 0 {
		w.Raw(`,"page":`)
		w.Int(int64(t.Page))
	}
	w.Raw("}")
}

func writePart(w *minijson.Writer, e *PartEntry) {
	w.Raw(`{"h":`)
	w.String(e.H.String())
	w.Raw(`,"t":`)
	w.String(e.T)
	w.Raw(`,"enc":`)
	w.String(e.Enc)
	w.Raw(`,"len":`)
	w.Int(int64(e.Len))
	w.Raw(`,"size":`)
	w.Int(int64(e.Size))
	w.Raw(`,"off":`)
	w.Int(e.Off)
	if e.Sealed != (Hash{}) {
		w.Raw(`,"sealed":`)
		w.String(e.Sealed.String())
	}
	w.Raw("}")
}

// Reading. The rules are encoding/json's: a member of another kind is an
// error, null leaves a value as it is (and makes pointers, slices and maps
// nil), unknown members are skipped, names match without regard to case
// when none matches exactly, and a second member of a name decodes into
// what the first left.

func readInt(d *minijson.Decoder, v *int) {
	n := int64(*v)
	if d.Int(&n, strconv.IntSize, "int") == nil {
		*v = int(n)
	}
}

func readFloat32(d *minijson.Decoder, v *float32) {
	f := float64(*v)
	if d.Float(&f, 32, "float32") == nil {
		*v = float32(f)
	}
}

func readHash(d *minijson.Decoder, h *Hash) {
	if d.Peek() != '"' {
		if !d.Null() {
			d.Mismatch("bdf.Hash")
		}
		return
	}
	var s string
	if d.String(&s) != nil {
		return
	}
	v, err := ParseHash(s)
	if err != nil {
		d.Fail(err)
		return
	}
	*h = v
}

// readSlice reads an array into a slice with elem, as encoding/json: the
// elements there are decoded into, an empty array is an empty slice, null
// is nil.
func readSlice[T any](d *minijson.Decoder, s *[]T, typ string, elem func(*minijson.Decoder, *T)) {
	if d.Peek() == 'n' {
		d.Null()
		*s = nil
		return
	}
	v, n := *s, 0
	if d.Open('[', typ) {
		for first := true; d.Next('[', first); first = false {
			if n >= len(v) {
				var zero T
				v = append(v, zero)
			}
			elem(d, &v[n])
			n++
		}
	}
	if d.Err() != nil {
		return
	}
	if v == nil {
		v = []T{}
	}
	*s = v[:n]
}

// openPtr reads null into a pointer (nil) and returns false, or makes it for
// an object and returns true; other values are a TypeError for typ.
func openPtr[T any](d *minijson.Decoder, p **T, typ string) bool {
	switch d.Peek() {
	case 'n':
		d.Null()
		*p = nil
		return false
	case '{':
		if *p == nil {
			*p = new(T)
		}
		return true
	}
	d.Mismatch(typ)
	return false
}

func readManifestJSON(d *minijson.Decoder, m *Manifest) {
	if !d.Open('{', "bdf.Manifest") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "bdf", "encryption", "opset", "unit", "meta", "segment", "views", "tables", "parts") {
		case "bdf":
			readInt(d, &m.BDF)
		case "encryption":
			if openPtr(d, &m.Encryption, "bdf.Encryption") {
				readEncryption(d, m.Encryption)
			}
		case "opset":
			readInt(d, &m.Opset)
		case "unit":
			d.String(&m.Unit)
		case "meta":
			readMeta(d, &m.Meta)
		case "segment":
			if openPtr(d, &m.Segment, "bdf.Segment") {
				readSegment(d, m.Segment)
			}
		case "views":
			readSlice(d, &m.Views, "[]*bdf.View", readViewPtr)
		case "tables":
			readSlice(d, &m.Tables, "[]*bdf.Table", readTablePtr)
		case "parts":
			readSlice(d, &m.Parts, "[]bdf.PartEntry", readPart)
		default:
			d.Skip()
		}
	}
}

func readEncryption(d *minijson.Decoder, e *Encryption) {
	if !d.Open('{', "bdf.Encryption") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "cipher", "keys", "manifest") {
		case "cipher":
			d.String(&e.Cipher)
		case "keys":
			readSlice(d, &e.Keys, "[]bdf.KeySlot", readKeySlot)
		case "manifest":
			if !d.Open('{', "bdf.SealedManifest") {
				break
			}
			for first := true; d.Next('{', first); first = false {
				switch pick(d.Name, "part", "enc") {
				case "part":
					readHash(d, &e.Manifest.Part)
				case "enc":
					d.String(&e.Manifest.Enc)
				default:
					d.Skip()
				}
			}
		default:
			d.Skip()
		}
	}
}

func readKeySlot(d *minijson.Decoder, s *KeySlot) {
	if !d.Open('{', "bdf.KeySlot") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "type", "kdf", "iter", "salt", "crv", "epk", "key") {
		case "type":
			d.String(&s.Type)
		case "kdf":
			d.String(&s.KDF)
		case "iter":
			readInt(d, &s.Iter)
		case "salt":
			d.Bytes(&s.Salt)
		case "crv":
			d.String(&s.Crv)
		case "epk":
			d.Bytes(&s.EPK)
		case "key":
			d.Bytes(&s.Key)
		default:
			d.Skip()
		}
	}
}

func readSegment(d *minijson.Decoder, s *Segment) {
	if !d.Open('{', "bdf.Segment") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "view", "from", "to") {
		case "view":
			d.String(&s.View)
		case "from":
			readInt(d, &s.From)
		case "to":
			readInt(d, &s.To)
		default:
			d.Skip()
		}
	}
}

func readMeta(d *minijson.Decoder, m *Meta) {
	if !d.Open('{', "bdf.Meta") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "dc", "source", "generator") {
		case "dc":
			if !d.Open('{', "bdf.DublinCore") {
				break
			}
			for first := true; d.Next('{', first); first = false {
				if f := m.DC.Field(pick(d.Name, DCTerms...)); f != nil {
					f.read(d)
				} else {
					d.Skip()
				}
			}
		case "source":
			d.String(&m.Source)
		case "generator":
			d.String(&m.Generator)
		default:
			d.Skip()
		}
	}
}

// read accepts a string, an array of strings or null (nil).
func (v *DCValues) read(d *minijson.Decoder) {
	switch d.Peek() {
	case '"':
		var s string
		if d.String(&s) == nil {
			*v = DCValues{s}
		}
	case 'n', '[':
		var a []string
		readSlice(d, &a, "[]string", readString)
		if d.Err() == nil {
			*v = a
		}
	default:
		d.Mismatch("bdf.DCValues")
	}
}

func readString(d *minijson.Decoder, s *string) { d.String(s) }

func readViewPtr(d *minijson.Decoder, p **View) {
	if openPtr(d, p, "bdf.View") {
		readView(d, *p)
	}
}

func readView(d *minijson.Decoder, v *View) {
	if !d.Open('{', "bdf.View") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "id", "kind", "title", "textIndex", "pages", "continuous", "direction", "tile", "cols", "rows", "freeze", "gridlines", "tiles", "tilesRef", "play") {
		case "id":
			d.String(&v.ID)
		case "kind":
			d.String(&v.Kind)
		case "title":
			d.String(&v.Title)
		case "textIndex":
			d.String(&v.TextIndex)
		case "pages":
			readSlice(d, &v.Pages, "[]*bdf.Page", readPagePtr)
		case "continuous":
			if !openPtr(d, &v.Continuous, "bdf.Continuous") || !d.Open('{', "bdf.Continuous") {
				break
			}
			for first := true; d.Next('{', first); first = false {
				if pick(d.Name, "gap") != "" {
					readFloat32(d, &v.Continuous.Gap)
				} else {
					d.Skip()
				}
			}
		case "direction":
			d.String(&v.Direction)
		case "tile":
			readFloat32(d, &v.Tile)
		case "cols":
			readSlice(d, &v.Cols, "[]bdf.Run", readRun)
		case "rows":
			readSlice(d, &v.Rows, "[]bdf.Run", readRun)
		case "freeze":
			if !openPtr(d, &v.Freeze, "bdf.Freeze") || !d.Open('{', "bdf.Freeze") {
				break
			}
			for first := true; d.Next('{', first); first = false {
				switch pick(d.Name, "cols", "rows") {
				case "cols":
					readInt(d, &v.Freeze.Cols)
				case "rows":
					readInt(d, &v.Freeze.Rows)
				default:
					d.Skip()
				}
			}
		case "gridlines":
			d.Bool(&v.Gridlines)
		case "tiles":
			if d.Null() {
				v.Tiles = nil
				break
			}
			if d.Peek() == '{' && v.Tiles == nil {
				v.Tiles = map[string]string{}
			}
			if !d.Open('{', "map[string]string") {
				break
			}
			for first := true; d.Next('{', first); first = false {
				name, s := d.Name, ""
				if d.String(&s) == nil {
					v.Tiles[name] = s
				}
			}
		case "tilesRef":
			d.String(&v.TilesRef)
		case "play":
			if !openPtr(d, &v.Play, "bdf.Play") || !d.Open('{', "bdf.Play") {
				break
			}
			p := v.Play
			for first := true; d.Next('{', first); first = false {
				switch pick(d.Name, "seq", "audio", "type", "cues") {
				case "seq":
					d.String(&p.Seq)
				case "audio":
					d.String(&p.Audio)
				case "type":
					d.String(&p.Type)
				case "cues":
					d.String(&p.Cues)
				default:
					d.Skip()
				}
			}
		default:
			d.Skip()
		}
	}
}

// readRun reads an array into the two numbers of a run: the rest of a
// shorter array is 0, the rest of a longer one is left out.
func readRun(d *minijson.Decoder, r *Run) {
	if !d.Open('[', "bdf.Run") {
		return
	}
	n := 0
	for first := true; d.Next('[', first); first = false {
		if n < len(r) {
			readFloat32(d, &r[n])
			n++
		} else {
			d.Skip()
		}
	}
	for ; n < len(r) && d.Err() == nil; n++ {
		r[n] = 0
	}
}

func readPagePtr(d *minijson.Decoder, p **Page) {
	if openPtr(d, p, "bdf.Page") {
		readPage(d, *p)
	}
}

func readPage(d *minijson.Decoder, p *Page) {
	if !d.Open('{', "bdf.Page") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "w", "h", "body", "layers") {
		case "w":
			readFloat32(d, &p.W)
		case "h":
			readFloat32(d, &p.H)
		case "body":
			if !openPtr(d, &p.Body, "bdf.RectDef") || !d.Open('{', "bdf.RectDef") {
				break
			}
			b := p.Body
			for first := true; d.Next('{', first); first = false {
				switch pick(d.Name, "x", "y", "w", "h") {
				case "x":
					readFloat32(d, &b.X)
				case "y":
					readFloat32(d, &b.Y)
				case "w":
					readFloat32(d, &b.W)
				case "h":
					readFloat32(d, &b.H)
				default:
					d.Skip()
				}
			}
		case "layers":
			readSlice(d, &p.Layers, "[]bdf.Layer", readLayer)
		default:
			d.Skip()
		}
	}
}

func readLayer(d *minijson.Decoder, l *Layer) {
	if !d.Open('{', "bdf.Layer") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "role", "obj") {
		case "role":
			d.String(&l.Role)
		case "obj":
			readHash(d, &l.Obj)
		default:
			d.Skip()
		}
	}
}

func readTablePtr(d *minijson.Decoder, p **Table) {
	if openPtr(d, p, "bdf.Table") {
		readTable(d, *p)
	}
}

func readTable(d *minijson.Decoder, t *Table) {
	if !d.Open('{', "bdf.Table") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "id", "title", "part", "rows", "columns", "view", "page") {
		case "id":
			d.String(&t.ID)
		case "title":
			d.String(&t.Title)
		case "part":
			d.String(&t.Part)
		case "rows":
			d.Int(&t.Rows, 64, "int64")
		case "columns":
			readSlice(d, &t.Columns, "[]bdf.TableColumn", readColumn)
		case "view":
			d.String(&t.View)
		case "page":
			readInt(d, &t.Page)
		default:
			d.Skip()
		}
	}
}

func readColumn(d *minijson.Decoder, c *TableColumn) {
	if !d.Open('{', "bdf.TableColumn") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "name", "type") {
		case "name":
			d.String(&c.Name)
		case "type":
			d.String(&c.Type)
		default:
			d.Skip()
		}
	}
}

func readPart(d *minijson.Decoder, e *PartEntry) {
	if !d.Open('{', "bdf.PartEntry") {
		return
	}
	for first := true; d.Next('{', first); first = false {
		switch pick(d.Name, "h", "t", "enc", "len", "size", "off", "sealed") {
		case "h":
			readHash(d, &e.H)
		case "t":
			d.String(&e.T)
		case "enc":
			d.String(&e.Enc)
		case "len":
			readInt(d, &e.Len)
		case "size":
			readInt(d, &e.Size)
		case "off":
			d.Int(&e.Off, 64, "int64")
		case "sealed":
			readHash(d, &e.Sealed)
		default:
			d.Skip()
		}
	}
}

// AppendJSON appends the JSON of a page to b, as json.Marshal writes it
// (an error for a number JSON cannot hold).
func (p *Page) AppendJSON(b []byte) ([]byte, error) {
	w := &minijson.Writer{B: b}
	writePage(w, p)
	return w.B, w.Err
}

// AppendJSON appends the JSON of a view to b, as json.Marshal writes it
// (an error for a number JSON cannot hold).
func (v *View) AppendJSON(b []byte) ([]byte, error) {
	w := &minijson.Writer{B: b}
	writeView(w, v)
	return w.B, w.Err
}

// AppendJSON appends the JSON of the search text to b, as json.Marshal
// writes it, or with < > & as they are when escapeHTML is false (as a
// json.Encoder after SetEscapeHTML(false)).
func (st *SearchText) AppendJSON(b []byte, escapeHTML bool) []byte {
	w := &minijson.Writer{B: b, NoHTML: !escapeHTML}
	w.Raw(`{"meta":`)
	writeMeta(w, &st.Meta)
	w.Raw(`,"views":`)
	if st.Views == nil {
		w.Raw("null")
	} else {
		w.Raw("[")
		for i := range st.Views {
			v := &st.Views[i]
			if i > 0 {
				w.Raw(",")
			}
			w.Raw(`{"id":`)
			w.String(v.ID)
			w.Raw(`,"kind":`)
			w.String(v.Kind)
			if v.Title != "" {
				w.Raw(`,"title":`)
				w.String(v.Title)
			}
			w.Raw(`,"pages":`)
			if v.Pages == nil {
				w.Raw("null")
			} else {
				w.Raw("[")
				for j, p := range v.Pages {
					if j > 0 {
						w.Raw(",")
					}
					w.Raw("{")
					if p.Page != 0 {
						w.Raw(`"page":`)
						w.Int(int64(p.Page))
						w.Raw(",")
					}
					w.Raw(`"text":`)
					w.String(p.Text)
					w.Raw("}")
				}
				w.Raw("]")
			}
			w.Raw("}")
		}
		w.Raw("]")
	}
	w.Raw("}")
	return w.B
}
