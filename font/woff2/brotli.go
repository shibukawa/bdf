//go:build !bdf_noconv && !bdf_nowoff2enc

package woff2

import (
	"bytes"
	"io"
	"math/bits"
	"sync"

	brrr "github.com/shibukawa/bdf/internal/brrr"
)

// Available reports whether the Brotli encoder is compiled in.
func Available() bool { return true }

// Quality 9 keeps font data lossless while avoiding quality 11's
// expensive match search for a few percent smaller embedded subsets.
const quality = 9

// The window of a writer, and so the tables of its match search, follow
// the size of the font: a writer is reused for fonts of the same window.
// Its tables are a couple of megabytes, cleared for each new writer, which
// is more than most subsets; the writers are returned to the pools without
// the output, which the callers keep.
const minLGWin, maxLGWin = 10, 22

var writers [maxLGWin - minLGWin + 1]sync.Pool

func compress(b []byte) ([]byte, error) {
	var out bytes.Buffer
	// A Brotli window holds (1<<LGWin)-16 bytes. A font is passed in one
	// write, so a larger window than its table stream cannot find more
	// matches. Quality 11 allocates eight bytes per window position for
	// its match tree; always using LGWin=22 costs 32 MiB per small subset.
	lgwin := maxLGWin
	if len(b) < (1<<22)-16 {
		lgwin = max(minLGWin, bits.Len(uint(len(b)+15)))
	}
	pool := &writers[lgwin-minLGWin]
	var w *brrr.Writer
	if reused := pool.Get(); reused != nil {
		w = reused.(*brrr.Writer)
		w.Reset(&out)
	} else {
		var err error
		if w, err = brrr.NewWriterOptions(&out, quality, brrr.WriterOptions{LGWin: lgwin}); err != nil {
			return nil, err
		}
	}
	defer func() {
		w.Reset(io.Discard) // not the caller's buffer
		pool.Put(w)
	}()
	if _, err := w.Write(b); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
