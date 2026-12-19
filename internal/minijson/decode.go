package minijson

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// MaxDepth bounds the nesting of what a Decoder reads, as encoding/json's.
const MaxDepth = 10000

// A Decoder reads one JSON value from bytes. Its methods read the next
// value, or report what it is; the first error sticks.
type Decoder struct {
	// Name is the name of the member Next went to.
	Name string

	b     []byte
	i     int
	depth int
	err   error
}

// NewDecoder returns a decoder of b.
func NewDecoder(b []byte) *Decoder { return &Decoder{b: b} }

// SyntaxError is JSON that is not JSON.
type SyntaxError struct {
	Msg    string
	Offset int
}

func (e *SyntaxError) Error() string {
	return "json: " + e.Msg + " at offset " + strconv.Itoa(e.Offset)
}

// TypeError is a JSON value of a kind the destination does not take.
type TypeError struct {
	Value  string // "string", "number 1.5", "array" …
	Type   string // the Go type
	Offset int
}

func (e *TypeError) Error() string {
	return "json: cannot unmarshal " + e.Value + " into Go value of type " + e.Type
}

func (d *Decoder) fail(err error) error {
	if d.err == nil {
		d.err = err
	}
	return d.err
}

func (d *Decoder) syntax(msg string) error { return d.fail(&SyntaxError{msg, d.i}) }

// Fail records err (a value that the destination refuses), unless an
// error came first, and returns the first error.
func (d *Decoder) Fail(err error) error { return d.fail(err) }

// Err returns the first error.
func (d *Decoder) Err() error { return d.err }

func (d *Decoder) space() {
	for d.i < len(d.b) {
		switch d.b[d.i] {
		case ' ', '\t', '\n', '\r':
			d.i++
		default:
			return
		}
	}
}

// Peek returns the first byte of the next value ('{', '[', '"', 'n', 't',
// 'f', '-' or a digit), or 0 at the end or after an error.
func (d *Decoder) Peek() byte {
	if d.err != nil {
		return 0
	}
	d.space()
	if d.i >= len(d.b) {
		return 0
	}
	return d.b[d.i]
}

// kind names the next value for a TypeError.
func (d *Decoder) kind() string {
	switch d.Peek() {
	case '{':
		return "object"
	case '[':
		return "array"
	case '"':
		return "string"
	case 't', 'f':
		return "bool"
	case 'n':
		return "null"
	}
	return "number"
}

// Mismatch skips the next value and records that it is not of type typ.
func (d *Decoder) Mismatch(typ string) error {
	k, off := d.kind(), d.i
	if k == "number" {
		start := d.i
		if d.Skip() == nil {
			k = "number " + string(d.b[start:d.i])
		}
	} else {
		d.Skip()
	}
	return d.fail(&TypeError{k, typ, off})
}

// Null reads null if it is next.
func (d *Decoder) Null() bool {
	if d.Peek() != 'n' {
		return false
	}
	return d.literal("null")
}

func (d *Decoder) literal(s string) bool {
	if !strings.HasPrefix(string(d.b[d.i:min(len(d.b), d.i+len(s))]), s) {
		d.syntax("invalid literal")
		return false
	}
	d.i += len(s)
	return true
}

// End checks that only space is left.
func (d *Decoder) End() error {
	if d.err != nil {
		return d.err
	}
	d.space()
	if d.i < len(d.b) {
		return d.syntax("invalid character after top-level value")
	}
	return nil
}

// Open reads the start of an object (kind '{') or an array ('['), for a
// loop of Next. It is false for null, which it reads, and for a value of
// another kind, a TypeError for typ.
//
//	if d.Open('{', "T") {
//		for first := true; d.Next('{', first); first = false {
//			switch d.Name { … } // read or Skip the value
//		}
//	}
func (d *Decoder) Open(kind byte, typ string) bool {
	switch d.Peek() {
	case 'n':
		d.Null()
		return false
	case kind:
	default:
		d.Mismatch(typ)
		return false
	}
	if d.depth++; d.depth > MaxDepth {
		d.syntax("exceeded max depth")
		return false
	}
	d.i++
	return true
}

// Next goes to the first (first) or the next member or element of what
// Open opened: for an object, it reads the name into Name and the colon.
// It is false, having read the end, when there is none, and after an
// error.
func (d *Decoder) Next(kind byte, first bool) bool {
	close := byte(']')
	if kind == '{' {
		close = '}'
	}
	switch c := d.Peek(); {
	case c == close:
		d.i++
		d.depth--
		return false
	case d.err != nil:
		return false
	case !first && c != ',':
		d.syntax("expected comma after object member or array element")
		return false
	case !first:
		d.i++
	}
	if kind == '{' {
		if d.Peek() != '"' {
			d.syntax("expected the name of a member")
			return false
		}
		name, err := d.str()
		if err != nil {
			return false
		}
		if d.Peek() != ':' {
			d.syntax("expected colon after object key")
			return false
		}
		d.i++
		d.Name = name
	}
	if d.Peek() == 0 {
		d.syntax("unexpected end of JSON input")
		return false
	}
	return true
}

// Object reads an object, calling member with each name, which reads (or
// skips) the value. A value of another kind is a TypeError for typ, and
// null calls nothing (Null tells it apart first when it matters).
func (d *Decoder) Object(typ string, member func(name string) error) error {
	switch d.Peek() {
	case 'n':
		d.Null()
		return d.err
	case '{':
	default:
		return d.Mismatch(typ)
	}
	if d.depth++; d.depth > MaxDepth {
		return d.syntax("exceeded max depth")
	}
	d.i++
	if d.Peek() == '}' {
		d.i++
		d.depth--
		return nil
	}
	for {
		if d.Peek() != '"' {
			return d.syntax("expected the name of a member")
		}
		name, err := d.str()
		if err != nil {
			return err
		}
		if d.Peek() != ':' {
			return d.syntax("expected colon after object key")
		}
		d.i++
		if d.Peek() == 0 {
			return d.syntax("unexpected end of JSON input")
		}
		if err := member(name); err != nil {
			return d.fail(err)
		}
		if d.err != nil {
			return d.err
		}
		switch d.Peek() {
		case ',':
			d.i++
		case '}':
			d.i++
			d.depth--
			return nil
		default:
			return d.syntax("expected comma after object member")
		}
	}
}

// Array reads an array, calling elem for each value with its index. Null
// calls nothing; another kind is a TypeError for typ.
func (d *Decoder) Array(typ string, elem func(i int) error) error {
	switch d.Peek() {
	case 'n':
		d.Null()
		return d.err
	case '[':
	default:
		return d.Mismatch(typ)
	}
	if d.depth++; d.depth > MaxDepth {
		return d.syntax("exceeded max depth")
	}
	d.i++
	if d.Peek() == ']' {
		d.i++
		d.depth--
		return nil
	}
	for n := 0; ; n++ {
		if d.Peek() == 0 {
			return d.syntax("unexpected end of JSON input")
		}
		if err := elem(n); err != nil {
			return d.fail(err)
		}
		if d.err != nil {
			return d.err
		}
		switch d.Peek() {
		case ',':
			d.i++
		case ']':
			d.i++
			d.depth--
			return nil
		default:
			return d.syntax("expected comma after array element")
		}
	}
}

// String reads a string into *s; null leaves it.
func (d *Decoder) String(s *string) error {
	switch d.Peek() {
	case 'n':
		d.Null()
		return d.err
	case '"':
		v, err := d.str()
		if err == nil {
			*s = v
		}
		return err
	}
	return d.Mismatch("string")
}

// Bool reads true or false into *v; null leaves it.
func (d *Decoder) Bool(v *bool) error {
	switch d.Peek() {
	case 'n':
		d.Null()
	case 't':
		if d.literal("true") {
			*v = true
		}
	case 'f':
		if d.literal("false") {
			*v = false
		}
	default:
		return d.Mismatch("bool")
	}
	return d.err
}

// Int reads an integer of bits bits into *v; null leaves it. A number
// with a fraction or an exponent, or out of range, is a TypeError.
func (d *Decoder) Int(v *int64, bits int, typ string) error {
	switch c := d.Peek(); {
	case c == 'n':
		d.Null()
		return d.err
	case c == '-' || '0' <= c && c <= '9':
	default:
		return d.Mismatch(typ)
	}
	off := d.i
	lit, err := d.number()
	if err != nil {
		return err
	}
	n, err := strconv.ParseInt(lit, 10, bits)
	if err != nil {
		return d.fail(&TypeError{"number " + lit, typ, off})
	}
	*v = n
	return nil
}

// Float reads a number of bits bits into *v; null leaves it.
func (d *Decoder) Float(v *float64, bits int, typ string) error {
	switch c := d.Peek(); {
	case c == 'n':
		d.Null()
		return d.err
	case c == '-' || '0' <= c && c <= '9':
	default:
		return d.Mismatch(typ)
	}
	off := d.i
	lit, err := d.number()
	if err != nil {
		return err
	}
	f, err := strconv.ParseFloat(lit, bits)
	if err != nil {
		return d.fail(&TypeError{"number " + lit, typ, off})
	}
	*v = f
	return nil
}

// Any reads a value as json.Unmarshal reads it into an any: an object as a
// map[string]any (a name given twice keeps its last value), an array as
// []any, a number as float64, a string, a bool, or nil for null.
func (d *Decoder) Any(v *any) error {
	switch c := d.Peek(); {
	case c == '{':
		m := map[string]any{}
		d.Open('{', "")
		for first := true; d.Next('{', first); first = false {
			name := d.Name
			var e any
			if d.Any(&e) != nil {
				return d.err
			}
			m[name] = e
		}
		if d.err == nil {
			*v = m
		}
	case c == '[':
		a := []any{}
		d.Open('[', "")
		for first := true; d.Next('[', first); first = false {
			var e any
			if d.Any(&e) != nil {
				return d.err
			}
			a = append(a, e)
		}
		if d.err == nil {
			*v = a
		}
	case c == '"':
		var s string
		if d.String(&s) == nil {
			*v = s
		}
	case c == 't' || c == 'f':
		var b bool
		if d.Bool(&b) == nil {
			*v = b
		}
	case c == 'n':
		if d.Null() {
			*v = nil
		}
	case c == '-' || '0' <= c && c <= '9':
		var f float64
		if d.Float(&f, 64, "float64") == nil {
			*v = f
		}
	case c == 0 && d.err == nil:
		return d.syntax("unexpected end of JSON input")
	default:
		return d.syntax("invalid character looking for beginning of value")
	}
	return d.err
}

// Bytes reads base64 into *b; null makes it nil.
func (d *Decoder) Bytes(b *[]byte) error {
	switch d.Peek() {
	case 'n':
		d.Null()
		*b = nil
		return d.err
	case '"':
	default:
		return d.Mismatch("[]uint8")
	}
	off := d.i
	s, err := d.str()
	if err != nil {
		return err
	}
	v, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return d.fail(&TypeError{"string", "[]uint8", off})
	}
	*b = v
	return nil
}

// number reads the literal of a number.
func (d *Decoder) number() (string, error) {
	start := d.i
	b := d.b
	digits := func() bool {
		n := d.i
		for d.i < len(b) && '0' <= b[d.i] && b[d.i] <= '9' {
			d.i++
		}
		return d.i > n
	}
	if d.i < len(b) && b[d.i] == '-' {
		d.i++
	}
	switch {
	case d.i < len(b) && b[d.i] == '0':
		d.i++
	case !digits():
		return "", d.syntax("invalid number")
	}
	if d.i < len(b) && b[d.i] == '.' {
		d.i++
		if !digits() {
			return "", d.syntax("invalid number")
		}
	}
	if d.i < len(b) && (b[d.i] == 'e' || b[d.i] == 'E') {
		d.i++
		if d.i < len(b) && (b[d.i] == '+' || b[d.i] == '-') {
			d.i++
		}
		if !digits() {
			return "", d.syntax("invalid number")
		}
	}
	return string(b[start:d.i]), nil
}

// str reads a string (the next byte is its quote).
func (d *Decoder) str() (string, error) {
	b := d.b
	d.i++
	start := d.i
	// the common case: no escapes, valid UTF-8
	for d.i < len(b) {
		c := b[d.i]
		if c == '"' {
			d.i++
			return string(b[start : d.i-1]), nil // ASCII without escapes
		}
		if c == '\\' || c < 0x20 || c >= utf8.RuneSelf {
			break
		}
		d.i++
	}
	out := append([]byte(nil), b[start:d.i]...)
	for d.i < len(b) {
		c := b[d.i]
		switch {
		case c == '"':
			d.i++
			return string(out), nil
		case c < 0x20:
			return "", d.syntax("invalid character in string literal")
		case c == '\\':
			if d.i+1 >= len(b) {
				return "", d.syntax("unexpected end of JSON input")
			}
			e := b[d.i+1]
			d.i += 2
			switch e {
			case '"', '\\', '/':
				out = append(out, e)
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'u':
				r, ok := d.hex4()
				if !ok {
					return "", d.syntax("invalid escape in string literal")
				}
				if utf16.IsSurrogate(r) {
					r2 := utf8.RuneError
					if d.i+1 < len(b) && b[d.i] == '\\' && b[d.i+1] == 'u' {
						save := d.i
						d.i += 2
						var ok2 bool
						if r2, ok2 = d.hex4(); !ok2 {
							return "", d.syntax("invalid escape in string literal")
						}
						if dec := utf16.DecodeRune(r, r2); dec != utf8.RuneError {
							out = utf8.AppendRune(out, dec)
							continue
						}
						d.i = save // the next escape stands on its own
					}
					r = utf8.RuneError
				}
				out = utf8.AppendRune(out, r)
			default:
				return "", d.syntax("invalid escape in string literal")
			}
		case c < utf8.RuneSelf:
			out = append(out, c)
			d.i++
		default:
			r, size := utf8.DecodeRune(b[d.i:])
			if r == utf8.RuneError && size == 1 {
				out = append(out, "�"...)
			} else {
				out = append(out, b[d.i:d.i+size]...)
			}
			d.i += size
		}
	}
	return "", d.syntax("unexpected end of JSON input")
}

func (d *Decoder) hex4() (rune, bool) {
	if d.i+4 > len(d.b) {
		return 0, false
	}
	var r rune
	for _, c := range d.b[d.i : d.i+4] {
		switch {
		case '0' <= c && c <= '9':
			c -= '0'
		case 'a' <= c && c <= 'f':
			c -= 'a' - 10
		case 'A' <= c && c <= 'F':
			c -= 'A' - 10
		default:
			return 0, false
		}
		r = r<<4 | rune(c)
	}
	d.i += 4
	return r, true
}

var errDepth = errors.New("json: exceeded max depth")

// Skip reads the next value, whatever it is, without recursion.
func (d *Decoder) Skip() error {
	var stack []byte // '{' or '['
	for {
		switch c := d.Peek(); {
		case c == '{' || c == '[':
			if d.depth+len(stack)+1 > MaxDepth {
				return d.fail(errDepth)
			}
			d.i++
			stack = append(stack, c)
			close := byte('}')
			if c == '[' {
				close = ']'
			}
			if d.Peek() == close {
				d.i++
				stack = stack[:len(stack)-1]
				break
			}
			if c == '{' {
				if err := d.memberName(); err != nil {
					return err
				}
			}
			continue
		case c == '"':
			if _, err := d.str(); err != nil {
				return err
			}
		case c == 't':
			d.literal("true")
		case c == 'f':
			d.literal("false")
		case c == 'n':
			d.literal("null")
		case c == '-' || '0' <= c && c <= '9':
			d.number()
		case c == 0 && d.err == nil:
			return d.syntax("unexpected end of JSON input")
		default:
			return d.syntax("invalid character looking for beginning of value")
		}
		if d.err != nil {
			return d.err
		}
		// after a value: close what ends, or go on to the next member
		for {
			if len(stack) == 0 {
				return nil
			}
			top := stack[len(stack)-1]
			switch d.Peek() {
			case ',':
				d.i++
				if top == '{' {
					if err := d.memberName(); err != nil {
						return err
					}
				}
			case '}':
				if top != '{' {
					return d.syntax("invalid character '}' after array element")
				}
				d.i++
				stack = stack[:len(stack)-1]
				continue
			case ']':
				if top != '[' {
					return d.syntax("invalid character ']' after object member")
				}
				d.i++
				stack = stack[:len(stack)-1]
				continue
			default:
				return d.syntax("expected comma or the end of an object or array")
			}
			break
		}
	}
}

// memberName reads a member's name and its colon.
func (d *Decoder) memberName() error {
	if d.Peek() != '"' {
		return d.syntax("expected the name of a member")
	}
	if _, err := d.str(); err != nil {
		return err
	}
	if d.Peek() != ':' {
		return d.syntax("expected colon after object key")
	}
	d.i++
	return nil
}

// Match reports whether a member's name is name: exactly, or else (as
// encoding/json) without regard to case.
func Match(got, name string) bool { return got == name || strings.EqualFold(got, name) }

// Pick returns which of names a member's name is, as encoding/json matches
// the fields of a struct: the same, or else the same but for case; "" for
// none.
func Pick(name string, names ...string) string {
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

// FloatPtr reads a number into a pointer, made when nil; null makes it
// nil.
func (d *Decoder) FloatPtr(p **float64, bits int, typ string) {
	if d.Null() {
		*p = nil
		return
	}
	var f float64
	if *p != nil {
		f = **p
	}
	if d.Float(&f, bits, typ) == nil {
		*p = &f
	}
}
