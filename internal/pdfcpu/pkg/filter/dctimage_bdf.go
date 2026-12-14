/*
Copyright 2026 The bdf Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Added for bdf (see internal/pdfcpu/README.md).

package filter

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
)

// The DCTDecode filter decodes a JPEG into an image, which pdfcpu wrote
// with encoding/gob for the extraction of CMYK images to read back. bdf's
// copy writes it as a header and the samples instead, which leaves gob out
// of the programs that link the filter; the bytes are only read by
// DecodeDCTCMYK:
//
//	"DCT", the kind ('G' gray, 'C' CMYK, 'Y' YCbCr), the bounds x0 y0 x1 y1
//	and the stride (big-endian int32 each), then the samples: Pix, or for
//	YCbCr the subsample ratio (a byte), Y, Cb and Cr.

var errDCTImage = errors.New("filter: not an image of the DCT decoder")

// encodeDCTImage writes img, as image/jpeg decodes it.
func encodeDCTImage(w io.Writer, img image.Image) error {
	var kind byte
	var r image.Rectangle
	var stride int
	var planes [][]byte
	switch m := img.(type) {
	case *image.Gray:
		kind, r, stride, planes = 'G', m.Rect, m.Stride, [][]byte{m.Pix}
	case *image.CMYK:
		kind, r, stride, planes = 'C', m.Rect, m.Stride, [][]byte{m.Pix}
	case *image.YCbCr:
		kind, r, stride, planes = 'Y', m.Rect, m.YStride, [][]byte{{byte(m.SubsampleRatio)}, m.Y, m.Cb, m.Cr}
	default:
		return fmt.Errorf("filter: a DCT image of %T", img)
	}
	b := []byte{'D', 'C', 'T', kind}
	for _, v := range []int{r.Min.X, r.Min.Y, r.Max.X, r.Max.Y, stride} {
		b = binary.BigEndian.AppendUint32(b, uint32(int32(v)))
	}
	if _, err := w.Write(b); err != nil {
		return err
	}
	for _, p := range planes {
		if _, err := w.Write(p); err != nil {
			return err
		}
	}
	return nil
}

// DecodeDCTCMYK reads a CMYK image the DCTDecode filter decoded.
func DecodeDCTCMYK(b []byte) (*image.CMYK, error) {
	if len(b) < 24 || string(b[:4]) != "DCTC" {
		return nil, errDCTImage
	}
	var v [5]int
	for i := range v {
		v[i] = int(int32(binary.BigEndian.Uint32(b[4+4*i:])))
	}
	r := image.Rect(v[0], v[1], v[2], v[3])
	stride, pix := v[4], b[24:]
	if r.Empty() || stride < 4*r.Dx() || int64(stride)*int64(r.Dy()) != int64(len(pix)) {
		return nil, errDCTImage
	}
	return &image.CMYK{Pix: pix, Stride: stride, Rect: r}, nil
}
