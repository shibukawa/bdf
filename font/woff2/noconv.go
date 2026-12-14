//go:build bdf_noconv || bdf_nowoff2enc

package woff2

// Available reports whether the Brotli encoder is compiled in.
func Available() bool { return false }

func compress([]byte) ([]byte, error) { return nil, ErrNotAvailable }
