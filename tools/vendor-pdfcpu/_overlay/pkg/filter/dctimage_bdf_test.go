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
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// TestDCTImage reads back a CMYK image as the extraction of images does,
// and decodes a JPEG with the DCTDecode filter (image/jpeg writes YCbCr,
// not CMYK).
func TestDCTImage(t *testing.T) {
	src := image.NewCMYK(image.Rect(2, 1, 11, 6))
	for i := range src.Pix {
		src.Pix[i] = byte(i * 7)
	}
	var b bytes.Buffer
	if err := encodeDCTImage(&b, src); err != nil {
		t.Fatal(err)
	}
	got, err := DecodeDCTCMYK(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if got.Rect != src.Rect || got.Stride != src.Stride || !bytes.Equal(got.Pix, src.Pix) {
		t.Fatalf("read back %v, want %v", got.Rect, src.Rect)
	}
	if _, err := DecodeDCTCMYK(b.Bytes()[:30]); err == nil {
		t.Error("a short image")
	}

	gray := image.NewGray(image.Rect(0, 0, 3, 3))
	gray.Set(1, 1, color.Gray{200})
	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, src, nil); err != nil {
		t.Fatal(err)
	}
	f, err := NewFilter(DCT, nil)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.Decode(bytes.NewReader(jb.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	b.Reset()
	b.ReadFrom(r)
	if len(b.Bytes()) < 4 || string(b.Bytes()[:4]) != "DCTY" {
		t.Fatalf("the filter wrote %q", b.Bytes()[:min(4, b.Len())])
	}
	if _, err := DecodeDCTCMYK(b.Bytes()); err == nil {
		t.Error("a YCbCr image read as CMYK")
	}
	b.Reset()
	if err := encodeDCTImage(&b, gray); err != nil || string(b.Bytes()[:4]) != "DCTG" {
		t.Errorf("a gray image: %v", err)
	}
}
