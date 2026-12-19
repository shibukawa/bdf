// Package snappy decompresses the blocks of Snappy (without its framing),
// as Parquet stores them: the decoder of converter/parquet, shared with
// encoding/parquet so that neither links klauspost's s2 (and the
// encoding/json it imports) for it.
package snappy

import (
	"encoding/binary"
	"errors"
)

// ErrCorrupt is a block that is not Snappy, or not of the length it says.
var ErrCorrupt = errors.New("snappy: corrupt input")

// Len returns the length a block says it decompresses to.
func Len(src []byte) (int, error) {
	n, k := binary.Uvarint(src)
	if k <= 0 || n > 1<<31 {
		return 0, ErrCorrupt
	}
	return int(n), nil
}

// Block decompresses a Snappy block (its length, then literals and copies
// of the bytes before) into dst, which is as long as it says.
func Block(dst, src []byte) error {
	n, k := binary.Uvarint(src)
	if k <= 0 || n != uint64(len(dst)) {
		return ErrCorrupt
	}
	d, s := 0, k
	for s < len(src) {
		tag := src[s]
		var length, offset int
		switch tag & 3 {
		case 0: // a literal
			length = int(tag >> 2)
			s++
			if length >= 60 {
				nb := length - 59
				if len(src)-s < nb {
					return ErrCorrupt
				}
				length = int(leUint(src[s:], nb))
				s += nb
			}
			length++
			if length <= 0 || length > len(src)-s || length > len(dst)-d {
				return ErrCorrupt
			}
			d += copy(dst[d:], src[s:s+length])
			s += length
			continue
		case 1:
			if len(src)-s < 2 {
				return ErrCorrupt
			}
			length, offset = 4+int(tag>>2&7), int(tag>>5)<<8|int(src[s+1])
			s += 2
		case 2:
			if len(src)-s < 3 {
				return ErrCorrupt
			}
			length, offset = 1+int(tag>>2), int(binary.LittleEndian.Uint16(src[s+1:]))
			s += 3
		case 3:
			if len(src)-s < 5 {
				return ErrCorrupt
			}
			length, offset = 1+int(tag>>2), int(binary.LittleEndian.Uint32(src[s+1:]))
			s += 5
		}
		if offset <= 0 || offset > d || length > len(dst)-d {
			return ErrCorrupt
		}
		if offset >= length {
			d += copy(dst[d:d+length], dst[d-offset:])
		} else {
			for i := range length {
				dst[d+i] = dst[d-offset+i]
			}
			d += length
		}
	}
	if d != len(dst) {
		return ErrCorrupt
	}
	return nil
}

func leUint(b []byte, n int) uint64 {
	var v uint64
	for i := range n {
		v |= uint64(b[i]) << (8 * i)
	}
	return v
}
