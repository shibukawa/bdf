//go:build bdf_noconv || bdf_nowoff2enc

package woff2

import "testing"

// TestNotAvailable checks a build without the Brotli encoder: Encode
// reports ErrNotAvailable, and callers keep the plain sfnt.
func TestNotAvailable(t *testing.T) {
	if Available() {
		t.Fatal("the encoder should be absent")
	}
	if b, err := Encode([]byte("\x00\x01\x00\x00")); err != ErrNotAvailable || b != nil {
		t.Fatalf("Encode without the encoder: %v, %d bytes", err, len(b))
	}
}
