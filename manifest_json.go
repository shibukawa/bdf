package bdf

import (
	"slices"
	"strconv"
	"strings"

	"github.com/shibukawa/bdf/internal/minijson"
)

// The JSON of manifests, written and read without encoding/json (whose
// reflection keeps the methods and type information of every type a program
// puts in an interface: about 700 KB of the converters). What is written is
// what json.Marshal writes from the struct tags of manifest.go, byte for
// byte, and what is read is what json.Unmarshal reads; manifest_json_test.go
// checks both against encoding/json.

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
	if m.Encryption != nil {
		w.Key("encryption", false)
		writeEncryption(w, m.Encryption)
	}
	if m.Opset != 0 {
		w.Key("opset", false)
		w.Int(int64(m.Opset))
	}
	if m.Unit != "" {
		w.Key("unit", false)
		w.String(m.Unit)
	}
	if !m.Meta.DC.allNil() || m.Meta.Source != "" || m.Meta.Generator != "" { // omitzero
		w.Key("meta", false)
		writeMeta(w, &m.Meta)
	}
	if m.Segment != nil {
		w.Key("segment", false)
		writeSegment(w, m.Segment)
	}
	if len(m.Views) > 0 {
		w.Key("views", false)
		writeSlice(w, m.Views, func(v *View) {
			if v == nil {
				w.Raw("null")
			} else {
				writeView(w, v)
			}
		})
	}
	if len(m.Tables) > 0 {
		w.Key("tables", false)
		writeSlice(w, m.Tables, func(t *Table) {
			if t == nil {
				w.Raw("null")
			} else {
				writeTable(w, t)
			}
		})
	}
	w.Key("parts", false)
	writeSlice(w, m.Parts, func(e PartEntry) { writePart(w, &e) })
	w.Raw("}")
}

// writeSlice writes a slice, or null for nil.
func writeSlice[T any](w *minijson.Writer, s []T, elem func(T)) {
	if s == nil {
		w.Raw("null")
		return
	}
	w.Raw("[")
	for i, v := range s {
		if i > 0 {
			w.Raw(",")
		}
		elem(v)
	}
	w.Raw("]")
}

func writeEncryption(w *minijson.Writer, e *Encryption) {
	w.Raw(`{"cipher":`)
	w.String(e.Cipher)
	w.Key("keys", false)
	writeSlice(w, e.Keys, func(s KeySlot) {
		w.Raw(`{"type":`)
		w.String(s.Type)
		w.Key("kdf", false)
		w.String(s.KDF)
		if s.Iter != 0 {
			w.Key("iter", false)
			w.Int(int64(s.Iter))
		}
		if len(s.Salt) > 0 {
			w.Key("salt", false)
			w.Bytes(s.Salt)
		}
		if s.Crv != "" {
			w.Key("crv", false)
			w.String(s.Crv)
		}
		if len(s.EPK) > 0 {
			w.Key("epk", false)
			w.Bytes(s.EPK)
		}
		w.Key("key", false)
		w.Bytes(s.Key)
		w.Raw("}")
	})
	w.Raw(`,"manifest":{"part":`)
	w.String(e.Manifest.Part.String())
	w.Key("enc", false)
	w.String(e.Manifest.Enc)
	w.Raw("}}")
}

func writeSegment(w *minijson.Writer, s *Segment) {
	w.Raw(`{"view":`)
	w.String(s.View)
	w.Key("from", false)
	w.Int(int64(s.From))
	w.Key("to", false)
	w.Int(int64(s.To))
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
			v.write(w)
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
	if len(v) == 1 {
		w.String(v[0])
		return
	}
	writeSlice(w, []string(v), w.String)
}

func writeView(w *minijson.Writer, v *View) {
	w.Raw(`{"id":`)
	w.String(v.ID)
	w.Key("kind", false)
	w.String(v.Kind)
	if v.Title != "" {
		w.Key("title", false)
		w.String(v.Title)
	}
	if v.TextIndex != "" {
		w.Key("textIndex", false)
		w.String(v.TextIndex)
	}
	if len(v.Pages) > 0 {
		w.Key("pages", false)
		writeSlice(w, v.Pages, func(p *Page) {
			if p == nil {
				w.Raw("null")
				return
			}
			w.Raw(`{"w":`)
			w.Float(float64(p.W), 32)
			w.Key("h", false)
			w.Float(float64(p.H), 32)
			if p.Body != nil {
				w.Key("body", false)
				w.Raw(`{"x":`)
				w.Float(float64(p.Body.X), 32)
				w.Key("y", false)
				w.Float(float64(p.Body.Y), 32)
				w.Key("w", false)
				w.Float(float64(p.Body.W), 32)
				w.Key("h", false)
				w.Float(float64(p.Body.H), 32)
				w.Raw("}")
			}
			w.Key("layers", false)
			writeSlice(w, p.Layers, func(l Layer) {
				w.Raw(`{"role":`)
				w.String(l.Role)
				w.Key("obj", false)
				w.String(l.Obj.String())
				w.Raw("}")
			})
			w.Raw("}")
		})
	}
	if v.Continuous != nil {
		w.Key("continuous", false)
		w.Raw(`{"gap":`)
		w.Float(float64(v.Continuous.Gap), 32)
		w.Raw("}")
	}
	if v.Direction != "" {
		w.Key("direction", false)
		w.String(v.Direction)
	}
	if v.Tile != 0 {
		w.Key("tile", false)
		w.Float(float64(v.Tile), 32)
	}
	runs := func(name string, rs []Run) {
		if len(rs) == 0 {
			return
		}
		w.Key(name, false)
		writeSlice(w, rs, func(r Run) {
			w.Raw("[")
			w.Float(float64(r[0]), 32)
			w.Raw(",")
			w.Float(float64(r[1]), 32)
			w.Raw("]")
		})
	}
	runs("cols", v.Cols)
	runs("rows", v.Rows)
	if v.Freeze != nil {
		w.Key("freeze", false)
		w.Raw("{")
		first := true
		if v.Freeze.Cols != 0 {
			w.Key("cols", true)
			w.Int(int64(v.Freeze.Cols))
			first = false
		}
		if v.Freeze.Rows != 0 {
			w.Key("rows", first)
			w.Int(int64(v.Freeze.Rows))
		}
		w.Raw("}")
	}
	if v.Gridlines {
		w.Key("gridlines", false)
		w.Bool(true)
	}
	if len(v.Tiles) > 0 {
		w.Key("tiles", false)
		keys := make([]string, 0, len(v.Tiles))
		for k := range v.Tiles {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		w.Raw("{")
		for i, k := range keys {
			w.Key(k, i == 0)
			w.String(v.Tiles[k])
		}
		w.Raw("}")
	}
	if v.TilesRef != "" {
		w.Key("tilesRef", false)
		w.String(v.TilesRef)
	}
	if p := v.Play; p != nil {
		w.Key("play", false)
		w.Raw("{")
		first := true
		for _, f := range [...]struct{ name, v string }{{"seq", p.Seq}, {"audio", p.Audio}, {"type", p.Type}, {"cues", p.Cues}} {
			if f.v != "" {
				w.Key(f.name, first)
				first = false
				w.String(f.v)
			}
		}
		w.Raw("}")
	}
	w.Raw("}")
}

func writeTable(w *minijson.Writer, t *Table) {
	w.Raw(`{"id":`)
	w.String(t.ID)
	if t.Title != "" {
		w.Key("title", false)
		w.String(t.Title)
	}
	w.Key("part", false)
	w.String(t.Part)
	w.Key("rows", false)
	w.Int(t.Rows)
	w.Key("columns", false)
	writeSlice(w, t.Columns, func(c TableColumn) {
		w.Raw(`{"name":`)
		w.String(c.Name)
		w.Key("type", false)
		w.String(c.Type)
		w.Raw("}")
	})
	if t.View != "" {
		w.Key("view", false)
		w.String(t.View)
	}
	if t.Page != 0 {
		w.Key("page", false)
		w.Int(int64(t.Page))
	}
	w.Raw("}")
}

func writePart(w *minijson.Writer, e *PartEntry) {
	w.Raw(`{"h":`)
	w.String(e.H.String())
	w.Key("t", false)
	w.String(e.T)
	w.Key("enc", false)
	w.String(e.Enc)
	w.Key("len", false)
	w.Int(int64(e.Len))
	w.Key("size", false)
	w.Int(int64(e.Size))
	w.Key("off", false)
	w.Int(e.Off)
	if e.Sealed != (Hash{}) {
		w.Key("sealed", false)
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

// readSlice reads an array into a slice, as encoding/json: the elements
// there are decoded into, an empty array is an empty slice, null is nil.
func readSlice[T any](d *minijson.Decoder, s *[]T, typ string, elem func(*T)) {
	if d.Peek() == 'n' {
		d.Null()
		*s = nil
		return
	}
	v := *s
	n := 0
	d.Array(typ, func(i int) error {
		if i >= len(v) {
			var zero T
			v = append(v, zero)
		}
		elem(&v[i])
		n = i + 1
		return d.Err()
	})
	if d.Err() != nil {
		return
	}
	if v == nil {
		v = []T{}
	}
	*s = v[:n]
}

// readPtr reads an object into a pointer, made when nil; null makes it nil.
func readPtr[T any](d *minijson.Decoder, p **T, read func(*T)) {
	switch d.Peek() {
	case 'n':
		d.Null()
		*p = nil
	case '{':
		if *p == nil {
			*p = new(T)
		}
		read(*p)
	default:
		var t T
		read(&t) // the mismatch
	}
}

func readManifestJSON(d *minijson.Decoder, m *Manifest) {
	d.Object("bdf.Manifest", func(name string) error {
		switch pick(name, "bdf", "encryption", "opset", "unit", "meta", "segment", "views", "tables", "parts") {
		case "bdf":
			readInt(d, &m.BDF)
		case "encryption":
			readPtr(d, &m.Encryption, func(e *Encryption) { readEncryption(d, e) })
		case "opset":
			readInt(d, &m.Opset)
		case "unit":
			d.String(&m.Unit)
		case "meta":
			readMeta(d, &m.Meta)
		case "segment":
			readPtr(d, &m.Segment, func(s *Segment) { readSegment(d, s) })
		case "views":
			readSlice(d, &m.Views, "[]*bdf.View", func(v **View) {
				readPtr(d, v, func(v *View) { readView(d, v) })
			})
		case "tables":
			readSlice(d, &m.Tables, "[]*bdf.Table", func(t **Table) {
				readPtr(d, t, func(t *Table) { readTable(d, t) })
			})
		case "parts":
			readSlice(d, &m.Parts, "[]bdf.PartEntry", func(e *PartEntry) { readPart(d, e) })
		default:
			d.Skip()
		}
		return d.Err()
	})
}

func readEncryption(d *minijson.Decoder, e *Encryption) {
	d.Object("bdf.Encryption", func(name string) error {
		switch pick(name, "cipher", "keys", "manifest") {
		case "cipher":
			d.String(&e.Cipher)
		case "keys":
			readSlice(d, &e.Keys, "[]bdf.KeySlot", func(s *KeySlot) {
				d.Object("bdf.KeySlot", func(name string) error {
					switch pick(name, "type", "kdf", "iter", "salt", "crv", "epk", "key") {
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
					return d.Err()
				})
			})
		case "manifest":
			d.Object("bdf.SealedManifest", func(name string) error {
				switch pick(name, "part", "enc") {
				case "part":
					readHash(d, &e.Manifest.Part)
				case "enc":
					d.String(&e.Manifest.Enc)
				default:
					d.Skip()
				}
				return d.Err()
			})
		default:
			d.Skip()
		}
		return d.Err()
	})
}

func readSegment(d *minijson.Decoder, s *Segment) {
	d.Object("bdf.Segment", func(name string) error {
		switch pick(name, "view", "from", "to") {
		case "view":
			d.String(&s.View)
		case "from":
			readInt(d, &s.From)
		case "to":
			readInt(d, &s.To)
		default:
			d.Skip()
		}
		return d.Err()
	})
}

func readMeta(d *minijson.Decoder, m *Meta) {
	d.Object("bdf.Meta", func(name string) error {
		switch pick(name, "dc", "source", "generator") {
		case "dc":
			d.Object("bdf.DublinCore", func(name string) error {
				if f := m.DC.Field(pick(name, DCTerms...)); f != nil {
					f.read(d)
				} else {
					d.Skip()
				}
				return d.Err()
			})
		case "source":
			d.String(&m.Source)
		case "generator":
			d.String(&m.Generator)
		default:
			d.Skip()
		}
		return d.Err()
	})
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
		readSlice(d, &a, "[]string", func(s *string) { d.String(s) })
		if d.Err() == nil {
			*v = a
		}
	default:
		d.Mismatch("bdf.DCValues")
	}
}

func readView(d *minijson.Decoder, v *View) {
	d.Object("bdf.View", func(name string) error {
		switch pick(name, "id", "kind", "title", "textIndex", "pages", "continuous", "direction", "tile", "cols", "rows", "freeze", "gridlines", "tiles", "tilesRef", "play") {
		case "id":
			d.String(&v.ID)
		case "kind":
			d.String(&v.Kind)
		case "title":
			d.String(&v.Title)
		case "textIndex":
			d.String(&v.TextIndex)
		case "pages":
			readSlice(d, &v.Pages, "[]*bdf.Page", func(p **Page) {
				readPtr(d, p, func(p *Page) { readPage(d, p) })
			})
		case "continuous":
			readPtr(d, &v.Continuous, func(c *Continuous) {
				d.Object("bdf.Continuous", func(name string) error {
					if pick(name, "gap") != "" {
						readFloat32(d, &c.Gap)
					} else {
						d.Skip()
					}
					return d.Err()
				})
			})
		case "direction":
			d.String(&v.Direction)
		case "tile":
			readFloat32(d, &v.Tile)
		case "cols":
			readSlice(d, &v.Cols, "[]bdf.Run", func(r *Run) { readRun(d, r) })
		case "rows":
			readSlice(d, &v.Rows, "[]bdf.Run", func(r *Run) { readRun(d, r) })
		case "freeze":
			readPtr(d, &v.Freeze, func(f *Freeze) {
				d.Object("bdf.Freeze", func(name string) error {
					switch pick(name, "cols", "rows") {
					case "cols":
						readInt(d, &f.Cols)
					case "rows":
						readInt(d, &f.Rows)
					default:
						d.Skip()
					}
					return d.Err()
				})
			})
		case "gridlines":
			d.Bool(&v.Gridlines)
		case "tiles":
			if d.Peek() == 'n' {
				d.Null()
				v.Tiles = nil
				break
			}
			if d.Peek() == '{' && v.Tiles == nil {
				v.Tiles = map[string]string{}
			}
			d.Object("map[string]string", func(name string) error {
				s := ""
				if d.String(&s) == nil {
					v.Tiles[name] = s
				}
				return d.Err()
			})
		case "tilesRef":
			d.String(&v.TilesRef)
		case "play":
			readPtr(d, &v.Play, func(p *Play) {
				d.Object("bdf.Play", func(name string) error {
					switch pick(name, "seq", "audio", "type", "cues") {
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
					return d.Err()
				})
			})
		default:
			d.Skip()
		}
		return d.Err()
	})
}

// readRun reads an array into the two numbers of a run: the rest of a
// shorter array is 0, the rest of a longer one is left out.
func readRun(d *minijson.Decoder, r *Run) {
	if d.Peek() == 'n' {
		d.Null()
		return
	}
	n := 0
	d.Array("bdf.Run", func(i int) error {
		if i < len(r) {
			readFloat32(d, &r[i])
			n = i + 1
		} else {
			d.Skip()
		}
		return d.Err()
	})
	for ; n < len(r) && d.Err() == nil; n++ {
		r[n] = 0
	}
}

func readPage(d *minijson.Decoder, p *Page) {
	d.Object("bdf.Page", func(name string) error {
		switch pick(name, "w", "h", "body", "layers") {
		case "w":
			readFloat32(d, &p.W)
		case "h":
			readFloat32(d, &p.H)
		case "body":
			readPtr(d, &p.Body, func(b *RectDef) {
				d.Object("bdf.RectDef", func(name string) error {
					switch pick(name, "x", "y", "w", "h") {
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
					return d.Err()
				})
			})
		case "layers":
			readSlice(d, &p.Layers, "[]bdf.Layer", func(l *Layer) {
				d.Object("bdf.Layer", func(name string) error {
					switch pick(name, "role", "obj") {
					case "role":
						d.String(&l.Role)
					case "obj":
						readHash(d, &l.Obj)
					default:
						d.Skip()
					}
					return d.Err()
				})
			})
		default:
			d.Skip()
		}
		return d.Err()
	})
}

func readTable(d *minijson.Decoder, t *Table) {
	d.Object("bdf.Table", func(name string) error {
		switch pick(name, "id", "title", "part", "rows", "columns", "view", "page") {
		case "id":
			d.String(&t.ID)
		case "title":
			d.String(&t.Title)
		case "part":
			d.String(&t.Part)
		case "rows":
			d.Int(&t.Rows, 64, "int64")
		case "columns":
			readSlice(d, &t.Columns, "[]bdf.TableColumn", func(c *TableColumn) {
				d.Object("bdf.TableColumn", func(name string) error {
					switch pick(name, "name", "type") {
					case "name":
						d.String(&c.Name)
					case "type":
						d.String(&c.Type)
					default:
						d.Skip()
					}
					return d.Err()
				})
			})
		case "view":
			d.String(&t.View)
		case "page":
			readInt(d, &t.Page)
		default:
			d.Skip()
		}
		return d.Err()
	})
}

func readPart(d *minijson.Decoder, e *PartEntry) {
	d.Object("bdf.PartEntry", func(name string) error {
		switch pick(name, "h", "t", "enc", "len", "size", "off", "sealed") {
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
		return d.Err()
	})
}
