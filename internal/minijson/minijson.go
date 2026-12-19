// Package minijson writes and reads JSON without reflection, for the few
// documents bdf reads and writes itself (the manifest, the marks of
// barcodes, the metadata of GeoParquet, the index of a font directory).
//
// encoding/json reflects over the values it is given, which keeps the
// methods and the type information of every type a program converts to an
// interface: linking it costs the converters about 700 KB. What this
// package writes is what encoding/json writes, byte for byte (the escaping
// of strings, the form of numbers, MarshalIndent's layout), and what it
// reads it reads as encoding/json does, the callers' tests check against
// it.
package minijson

import (
	"encoding/base64"
	"errors"
	"math"
	"sort"
	"strconv"
	"unicode/utf8"
)

// ErrUnsupported is returned for a number JSON cannot hold (NaN, ±Inf).
var ErrUnsupported = errors.New("json: unsupported value")

// A Writer appends JSON to B.
type Writer struct {
	B   []byte
	Err error // the first ErrUnsupported
	// NoHTML leaves <, > and & as they are (json.Encoder.SetEscapeHTML(false)).
	NoHTML bool
}

// Raw appends s as it is (punctuation, a key's colon).
func (w *Writer) Raw(s string) { w.B = append(w.B, s...) }

// Key appends a member's name and its colon, after a comma unless first.
func (w *Writer) Key(name string, first bool) {
	if !first {
		w.B = append(w.B, ',')
	}
	w.String(name)
	w.B = append(w.B, ':')
}

// Bool appends true or false.
func (w *Writer) Bool(v bool) { w.B = strconv.AppendBool(w.B, v) }

// Int appends an integer.
func (w *Writer) Int(v int64) { w.B = strconv.AppendInt(w.B, v, 10) }

// Float appends a float of 32 or 64 bits as encoding/json does.
func (w *Writer) Float(f float64, bits int) {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		if w.Err == nil {
			w.Err = ErrUnsupported
		}
		w.B = append(w.B, '0')
		return
	}
	abs := math.Abs(f)
	format := byte('f')
	if abs != 0 {
		if bits == 64 && (abs < 1e-6 || abs >= 1e21) || bits == 32 && (float32(abs) < 1e-6 || float32(abs) >= 1e21) {
			format = 'e'
		}
	}
	w.B = strconv.AppendFloat(w.B, f, format, -1, bits)
	if format == 'e' {
		// clean up e-09 to e-9
		if n := len(w.B); n >= 4 && w.B[n-4] == 'e' && w.B[n-3] == '-' && w.B[n-2] == '0' {
			w.B[n-2] = w.B[n-1]
			w.B = w.B[:n-1]
		}
	}
}

// Bytes appends base64, or null for nil.
func (w *Writer) Bytes(b []byte) {
	if b == nil {
		w.B = append(w.B, "null"...)
		return
	}
	w.B = append(w.B, '"')
	w.B = base64.StdEncoding.AppendEncode(w.B, b)
	w.B = append(w.B, '"')
}

const hex = "0123456789abcdef"

// String appends a string as encoding/json does: with <, > and & escaped
// for HTML, U+2028 and U+2029 for JavaScript, and invalid UTF-8 as U+FFFD.
func (w *Writer) String(s string) {
	b := append(w.B, '"')
	start := 0
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			if c >= 0x20 && c != '"' && c != '\\' && (w.NoHTML || c != '<' && c != '>' && c != '&') {
				i++
				continue
			}
			b = append(b, s[start:i]...)
			switch c {
			case '\\', '"':
				b = append(b, '\\', c)
			case '\b':
				b = append(b, '\\', 'b')
			case '\f':
				b = append(b, '\\', 'f')
			case '\n':
				b = append(b, '\\', 'n')
			case '\r':
				b = append(b, '\\', 'r')
			case '\t':
				b = append(b, '\\', 't')
			default:
				b = append(b, '\\', 'u', '0', '0', hex[c>>4], hex[c&0xf])
			}
			i++
			start = i
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b = append(b, s[start:i]...)
			b = append(b, `�`...)
			i += size
			start = i
			continue
		}
		if r == ' ' || r == ' ' {
			b = append(b, s[start:i]...)
			b = append(b, '\\', 'u', '2', '0', '2', hex[r&0xf])
			i += size
			start = i
			continue
		}
		i += size
	}
	b = append(b, s[start:]...)
	w.B = append(b, '"')
}

// Any writes a value of the kinds json.Unmarshal makes of JSON into an
// any (nil, bool, float64, string, []any, map[string]any, with its keys
// in order), and int, int64 and json.Number-like values as numbers, as
// json.Marshal writes them. It reports false for a value of another type.
func (w *Writer) Any(v any) bool {
	switch x := v.(type) {
	case nil:
		w.Raw("null")
	case bool:
		w.Bool(x)
	case string:
		w.String(x)
	case float64:
		w.Float(x, 64)
	case float32:
		w.Float(float64(x), 32)
	case int:
		w.Int(int64(x))
	case int64:
		w.Int(x)
	case []any:
		if x == nil {
			w.Raw("null")
			return true
		}
		w.Raw("[")
		for i, e := range x {
			if i > 0 {
				w.Raw(",")
			}
			if !w.Any(e) {
				return false
			}
		}
		w.Raw("]")
	case map[string]any:
		if x == nil {
			w.Raw("null")
			return true
		}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		w.Raw("{")
		for i, k := range keys {
			w.Key(k, i == 0)
			if !w.Any(x[k]) {
				return false
			}
		}
		w.Raw("}")
	default:
		return false
	}
	return true
}

// Indent lays out compact JSON as encoding/json's MarshalIndent does.
func Indent(src []byte, prefix, indent string) []byte {
	dst := make([]byte, 0, len(src)+len(src)/2)
	newline := func(depth int) {
		dst = append(dst, '\n')
		dst = append(dst, prefix...)
		for range depth {
			dst = append(dst, indent...)
		}
	}
	depth, needIndent, inString, escaped := 0, false, false, false
	for _, c := range src {
		if inString {
			dst = append(dst, c)
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		if needIndent && c != ']' && c != '}' {
			needIndent = false
			depth++
			newline(depth)
		}
		switch c {
		case '"':
			inString = true
			dst = append(dst, c)
		case '{', '[':
			needIndent = true
			dst = append(dst, c)
		case ',':
			dst = append(dst, c)
			newline(depth)
		case ':':
			dst = append(dst, c, ' ')
		case '}', ']':
			if needIndent {
				needIndent = false // an empty object or array stays {} or []
			} else {
				depth--
				newline(depth)
			}
			dst = append(dst, c)
		default:
			dst = append(dst, c)
		}
	}
	return dst
}
