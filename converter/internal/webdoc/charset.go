package webdoc

// The character encoding of an HTML document, found as
// golang.org/x/net/html/charset.DetermineEncoding finds it, with htmlro
// reading the meta elements in place of that package's tokenizer, so that
// the x/net/html tokenizer is not linked beside htmlro for this alone.
//
// The legacy encodings are the caller's to give (Charsets): the index of
// golang.org/x/net/html/charset links every one of them (the tables of
// Chinese, Japanese and Korean are some 550 KB), and EPUB, whose content
// documents are UTF-8 or UTF-16, has no use for them.

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"strings"
	"unicode/utf8"

	"github.com/shibukawa/bdf/encoding/htmlro"
	"github.com/shibukawa/bdf/internal/codepage"
)

// Charsets looks up an encoding by a label of the Encoding Standard, as
// golang.org/x/net/html/charset.Lookup does (codepage.Lookup with its name
// is one): the encoding
// and its canonical name, or nil for a label it does not know. nil
// Charsets know UTF-8, UTF-16 and windows-1252 (with its labels, among
// them iso-8859-1 and us-ascii, as the standard has them) only.
type Charsets func(label string) (e *codepage.Encoding, name string)

// AllCharsets are every encoding of the Encoding Standard, by its labels,
// as golang.org/x/net/html/charset.Lookup has them (codepage.Lookup).
func AllCharsets(label string) (*codepage.Encoding, string) {
	e, ok := codepage.Lookup(label)
	if !ok {
		return nil, ""
	}
	return e, e.Name
}

func (cs Charsets) lookup(label string) (*codepage.Encoding, string) {
	if cs != nil {
		return cs(label)
	}
	return unicodeCharsets(label)
}

// unicodeCharsets are the encodings nil Charsets know.
func unicodeCharsets(label string) (*codepage.Encoding, string) {
	switch strings.ToLower(strings.Trim(label, " \t\n\r\f")) {
	case "unicode-1-1-utf-8", "unicode11utf8", "unicode20utf8", "utf-8", "utf8", "x-unicode20utf8":
		return codepage.UTF8, "utf-8"
	case "csunicode", "iso-10646-ucs-2", "ucs-2", "unicode", "unicodefeff", "utf-16", "utf-16le":
		return codepage.UTF16LE, "utf-16le"
	case "unicodefffe", "utf-16be":
		return codepage.UTF16BE, "utf-16be"
	case "ansi_x3.4-1968", "ascii", "cp1252", "cp819", "csisolatin1", "ibm819", "iso-8859-1", "iso-ir-100",
		"iso8859-1", "iso88591", "iso_8859-1", "iso_8859-1:1987", "l1", "latin1", "us-ascii", "windows-1252", "x-cp1252":
		return codepage.Windows1252, "windows-1252"
	}
	return nil, ""
}

// CharsetError is the error of a document in an encoding that the
// Charsets it is read with do not know, whose bytes are not UTF-8.
type CharsetError struct {
	Label string
}

func (e *CharsetError) Error() string {
	return fmt.Sprintf("the encoding %q is not supported", e.Label)
}

// CharsetReader returns the reader of an XML document in another encoding
// than UTF-8 (xmlro.Options.CharsetReader), as
// golang.org/x/net/html/charset.NewReaderLabel with the encodings of cs.
// With nil Charsets, a document in an encoding they do not know is read as
// UTF-8 when it is, and is a CharsetError otherwise.
func CharsetReader(cs Charsets) func(label string, r io.Reader) (io.Reader, error) {
	return func(label string, r io.Reader) (io.Reader, error) {
		if e, _ := cs.lookup(label); e != nil {
			b, err := io.ReadAll(r)
			if err != nil {
				return nil, err
			}
			return strings.NewReader(e.Decode(b)), nil
		}
		if cs != nil {
			return nil, fmt.Errorf("unsupported charset: %q", label)
		}
		b, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(b) {
			return nil, &CharsetError{Label: label}
		}
		return bytes.NewReader(b), nil
	}
}

var boms = []struct {
	bom []byte
	enc string
}{
	{[]byte{0xfe, 0xff}, "utf-16be"},
	{[]byte{0xff, 0xfe}, "utf-16le"},
	{[]byte{0xef, 0xbb, 0xbf}, "utf-8"},
}

// DetermineEncoding determines the encoding of an HTML document by
// examining up to the first 1024 bytes of content and the declared
// Content-Type, as the HTML specification and
// golang.org/x/net/html/charset.DetermineEncoding have it: a byte order
// mark, then the charset of the content type, then a meta element, then
// UTF-8 when the bytes are valid UTF-8 with a byte above 0x7F, and
// Windows-1252 otherwise. certain is whether the first two found it. The
// encodings are those of cs.
func DetermineEncoding(content []byte, contentType string, cs Charsets) (e *codepage.Encoding, name string, certain bool) {
	e, name, certain, _ = determineEncoding(content, contentType, cs)
	return e, name, certain
}

// determineEncoding is DetermineEncoding that also returns the first label
// the document declares that nil Charsets do not know (unknown).
func determineEncoding(content []byte, contentType string, cs Charsets) (e *codepage.Encoding, name string, certain bool, unknown string) {
	if len(content) > 1024 {
		content = content[:1024]
	}

	for _, b := range boms {
		if bytes.HasPrefix(content, b.bom) {
			e, name = cs.lookup(b.enc)
			return e, name, true, ""
		}
	}

	if _, params, err := mime.ParseMediaType(contentType); err == nil {
		if label, ok := params["charset"]; ok {
			if e, name = cs.lookup(label); e != nil {
				return e, name, true, ""
			}
			if cs == nil {
				unknown = label
			}
		}
	}

	if len(content) > 0 {
		var label string
		e, name, label = prescan(content, cs)
		if e != nil {
			return e, name, false, ""
		}
		if unknown == "" && cs == nil {
			unknown = label
		}
	}

	// Try to detect UTF-8.
	// First eliminate any partial rune at the end.
	for i := len(content) - 1; i >= 0 && i > len(content)-4; i-- {
		b := content[i]
		if b < 0x80 {
			break
		}
		if utf8.RuneStart(b) {
			content = content[:i]
			break
		}
	}
	hasHighBit := false
	for _, c := range content {
		if c >= 0x80 {
			hasHighBit = true
			break
		}
	}
	if hasHighBit && utf8.Valid(content) {
		return codepage.Raw, "utf-8", false, unknown
	}

	if cs != nil {
		e, name = cs.lookup("windows-1252")
		return e, name, false, unknown
	}
	return codepage.Windows1252, "windows-1252", false, unknown
}

// prescan looks for a meta element that names the encoding, in the first
// bytes of a document, as the specification's prescan does, with the
// encodings of cs. unknown is the first label of a meta element that cs
// does not know.
func prescan(content []byte, cs Charsets) (e *codepage.Encoding, name, unknown string) {
	const (
		dontKnow = iota
		doNeedPragma
		doNotNeedPragma
	)
	r := htmlro.NewBytesReader(content, htmlro.Options{})
	for {
		k, err := r.Next()
		if err != nil || k == htmlro.EOF {
			return nil, "", unknown
		}
		if k != htmlro.StartTag && k != htmlro.SelfClosingTag || !r.NameIs("meta") {
			continue
		}
		gotPragma := false
		needPragma := dontKnow
		name = ""
		e = nil
		for {
			// A name the tag repeats comes once, with its first value, as
			// the tokenizer has it.
			key, v, ok := r.NextAttr()
			if !ok {
				break
			}
			val := lowerASCII(v.String())
			switch {
			case htmlro.Equal(key, "http-equiv"):
				if val == "content-type" {
					gotPragma = true
				}
			case htmlro.Equal(key, "content"):
				if e == nil {
					label := fromMetaElement(val)
					if label != "" {
						e, name = cs.lookup(label)
						if e != nil {
							needPragma = doNeedPragma
						} else if unknown == "" {
							unknown = label
						}
					}
				}
			case htmlro.Equal(key, "charset"):
				e, name = cs.lookup(val)
				if e == nil && unknown == "" && val != "" {
					unknown = val
				}
				needPragma = doNotNeedPragma
			}
		}

		if needPragma == dontKnow || needPragma == doNeedPragma && !gotPragma {
			continue
		}

		if strings.HasPrefix(name, "utf-16") {
			name = "utf-8"
			e = codepage.Raw
		}

		if e != nil {
			return e, name, unknown
		}
	}
}

// lowerASCII lower-cases the ASCII letters of s, and only those, as the
// prescan compares attribute values.
func lowerASCII(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; 'A' <= c && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if c := b[j]; 'A' <= c && c <= 'Z' {
					b[j] = c + 0x20
				}
			}
			return string(b)
		}
	}
	return s
}

// fromMetaElement extracts the charset from the content of a meta element
// with http-equiv="content-type": `text/html; charset=utf-8` gives utf-8.
func fromMetaElement(s string) string {
	for s != "" {
		csLoc := strings.Index(s, "charset")
		if csLoc == -1 {
			return ""
		}
		s = s[csLoc+len("charset"):]
		s = strings.TrimLeft(s, " \t\n\f\r")
		if !strings.HasPrefix(s, "=") {
			continue
		}
		s = s[1:]
		s = strings.TrimLeft(s, " \t\n\f\r")
		if s == "" {
			return ""
		}
		if q := s[0]; q == '"' || q == '\'' {
			s = s[1:]
			closeQuote := strings.IndexRune(s, rune(q))
			if closeQuote == -1 {
				return ""
			}
			return s[:closeQuote]
		}

		end := strings.IndexAny(s, "; \t\n\f\r")
		if end == -1 {
			end = len(s)
		}
		return s[:end]
	}
	return ""
}
