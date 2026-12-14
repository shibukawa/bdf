//go:build bdf_noconv || bdf_nowebpenc

package imgconv

import "image"

// Available reports whether the WebP codec is compiled in.
func Available() bool { return false }

// SIMD reports whether the codec compiled in runs libwebp's SIMD kernels.
func SIMD() bool { return false }

func encodeWebP(*image.NRGBA, int, int, bool) ([]byte, error) { return nil, ErrNotAvailable }
