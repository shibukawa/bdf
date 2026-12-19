package pdf

import (
	"bytes"
	"io"
	"sort"
	"strings"
)

// An AES stream is an initialization vector of 16 bytes and the data, padded
// to whole blocks: an empty one takes 32 bytes. Some writers leave the block
// of padding out and write an empty stream as its vector alone (seen in a
// file whose producer is PDF-XChange Standard 10.5); pdfcpu refuses such a
// file ("ciphertext too short"). A file refused for that is read
// again through emptyStreams, which shows pdfcpu those streams empty and
// in the clear: a Length of 0, which makes pdfcpu look for endstream, and
// line ends for data. Nothing moves in the file, so the cross-reference
// table holds.

// ivOnly is the size of an AES stream that is its initialization vector alone.
const ivOnly = 16

// shortCiphertext reports that pdfcpu refused an AES stream or string
// shorter than a vector and a block. pdfcpu does not export the error.
func shortCiphertext(err error) bool {
	return err != nil && strings.Contains(err.Error(), "ciphertext too short")
}

// patch replaces the bytes of a file from an offset on.
type patch struct {
	at   int64
	with []byte
}

// patched reads a file with some of its bytes replaced.
type patched struct {
	rs      io.ReadSeeker
	at      int64
	patches []patch // in the order of the file
}

func (p *patched) Read(b []byte) (int, error) {
	n, err := p.rs.Read(b)
	end := p.at + int64(n)
	// the first patch that ends after the bytes read start
	i := sort.Search(len(p.patches), func(i int) bool { return p.patches[i].at+int64(len(p.patches[i].with)) > p.at })
	for ; i < len(p.patches) && p.patches[i].at < end; i++ {
		pt := p.patches[i]
		if pt.at >= p.at {
			copy(b[pt.at-p.at:n], pt.with)
		} else {
			copy(b[:n], pt.with[p.at-pt.at:])
		}
	}
	p.at = end
	return n, err
}

func (p *patched) Seek(offset int64, whence int) (int64, error) {
	at, err := p.rs.Seek(offset, whence)
	if err == nil {
		p.at = at
	}
	return at, err
}

const (
	// scanChunk is how much of the file the scan reads at a time, and
	// scanBack how far before its endstream an object may start.
	scanChunk = 1 << 20
	scanBack  = 64 << 10
)

// isPDFSpace reports whether c is white space in PDF: NUL, tab, LF, FF,
// CR or space.
func isPDFSpace(c byte) bool {
	return c == 0 || c == '\t' || c == '\n' || c == '\f' || c == '\r' || c == ' '
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// lastObjHeader returns the end of the last header of an object in b
// ("12 0 obj": digits, space, digits, space, obj), or -1. (The regular
// expression [0-9]+S+[0-9]+S+obj, without linking regexp.)
func lastObjHeader(b []byte) int {
	for end := len(b); ; {
		i := bytes.LastIndex(b[:end], []byte("obj"))
		if i < 0 {
			return -1
		}
		end = i
		j := i
		for _, digits := range [...]bool{false, true, false, true} { // backwards: space, digits, space, digits
			n := j
			for j > 0 && (digits && isDigit(b[j-1]) || !digits && isPDFSpace(b[j-1])) {
				j--
			}
			if j == n {
				j = -1
				break
			}
		}
		if j >= 0 {
			return i + len("obj")
		}
	}
}

// streamLength finds the Length of a stream dictionary, a number or a
// reference to one ("/Length 16", "/Length 12 0 R"; not Length1 of a font
// file): the value, and the end of its first number. (The regular
// expression /LengthS+(([0-9]+)(?:S+[0-9]+S+R)?), without regexp.)
func streamLength(dict []byte) (from, to, number int, ok bool) {
	for at := 0; ; {
		i := bytes.Index(dict[at:], []byte("/Length"))
		if i < 0 {
			return 0, 0, 0, false
		}
		i += at
		at = i + 1
		j := i + len("/Length")
		spaces := func() bool {
			n := j
			for j < len(dict) && isPDFSpace(dict[j]) {
				j++
			}
			return j > n
		}
		digits := func() bool {
			n := j
			for j < len(dict) && isDigit(dict[j]) {
				j++
			}
			return j > n
		}
		if !spaces() {
			continue
		}
		from = j
		if !digits() {
			continue
		}
		number, to = j, j
		if spaces() && digits() && spaces() && j < len(dict) && dict[j] == 'R' {
			to = j + 1
		}
		return from, to, number, true
	}
}

// clearStream reports whether a stream dictionary is that of a stream that
// is never encrypted, or not with the document's filter: /Type /XRef, or
// /Crypt.
func clearStream(dict []byte) bool {
	if bytes.Contains(dict, []byte("/Crypt")) {
		return true
	}
	for at := 0; ; {
		i := bytes.Index(dict[at:], []byte("/Type"))
		if i < 0 {
			return false
		}
		j := at + i + len("/Type")
		at = at + i + 1
		for j < len(dict) && isPDFSpace(dict[j]) {
			j++
		}
		if bytes.HasPrefix(dict[j:], []byte("/XRef")) {
			return true
		}
	}
}

// emptyStreams returns rs with every stream that is 16 bytes long shown as
// an empty one, or nil when the file has none. The streams are found by
// their shape, without the cross-reference table: a stream dictionary of an
// object, then stream, 16 bytes and endstream.
func emptyStreams(rs io.ReadSeeker) (io.ReadSeeker, error) {
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	var patches []patch
	buf := make([]byte, 0, scanChunk+scanBack)
	base := int64(0) // the offset of buf[0] in the file
	from := 0        // where the search goes on in buf
	for {
		n, err := io.ReadFull(rs, buf[len(buf):min(cap(buf), len(buf)+scanChunk)])
		buf = buf[:len(buf)+n]
		for {
			i := bytes.Index(buf[from:], []byte("endstream"))
			if i < 0 {
				break
			}
			i += from
			from = i + len("endstream")
			for _, p := range emptyStream(buf, i) {
				patches = append(patches, patch{at: base + int64(p.at), with: p.with})
			}
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return nil, err
		}
		// an endstream cut by the end of the chunk is found with the next one
		from = max(from, len(buf)-len("endstream")+1)
		if drop := len(buf) - scanBack; drop > 0 {
			copy(buf, buf[drop:])
			buf = buf[:scanBack]
			base += int64(drop)
			from -= drop
		}
	}
	if len(patches) == 0 {
		return nil, nil
	}
	return &patched{rs: rs, patches: patches}, nil
}

// emptyStream returns the patches (with offsets in buf) that empty the
// stream ending with the endstream at end, when it is 16 bytes long and
// can be encrypted.
func emptyStream(buf []byte, end int) []patch {
	// the data, and an optional line end before endstream
	for _, tail := range []string{"", "\n", "\r", "\r\n"} {
		data := end - len(tail) - ivOnly
		if data < 0 || string(buf[data+ivOnly:end]) != tail {
			continue
		}
		// the line end after stream is LF or CR LF
		kw := data - 1
		if kw < 1 || buf[kw] != '\n' {
			continue
		}
		if buf[kw-1] == '\r' {
			kw--
		}
		kw -= len("stream")
		if kw < 0 || !bytes.HasPrefix(buf[kw:], []byte("stream")) || bytes.HasSuffix(buf[:kw], []byte("end")) {
			continue
		}
		// its dictionary: all there is between the header of the object and the stream
		start := max(0, kw-scanBack)
		header := lastObjHeader(buf[start:kw])
		if header < 0 {
			return nil
		}
		dictAt := start + header
		dict := buf[dictAt:kw]
		if t := bytes.TrimSpace(dict); !bytes.HasPrefix(t, []byte("<<")) || !bytes.HasSuffix(t, []byte(">>")) || clearStream(dict) {
			return nil
		}
		from, to, number, ok := streamLength(dict)
		if !ok {
			return nil
		}
		value := dict[from:to]
		if to == number && string(value) != "16" {
			return nil // another length said, directly: not a stream of this shape
		}
		zero := bytes.Repeat([]byte{' '}, len(value))
		zero[0] = '0'
		return []patch{{at: int64(dictAt + from), with: zero}, {at: int64(data), with: bytes.Repeat([]byte{'\n'}, ivOnly)}}
	}
	return nil
}
