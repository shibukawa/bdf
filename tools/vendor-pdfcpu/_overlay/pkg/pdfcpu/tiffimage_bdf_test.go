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

package pdfcpu

import (
	"bytes"
	"image"
	"os"
	"testing"

	"github.com/shibukawa/bdf/internal/pdfcpu/pkg/pdfcpu/model"
	"github.com/shibukawa/bdf/internal/pdfcpu/pkg/pdfcpu/types"
	bdftiff "github.com/shibukawa/bdf/internal/tiff"
)

// TestTIFFImageResources imports the TIFF files of bdf's TIFF reader: a
// resource for each IFD, of the first page's size.
func TestTIFFImageResources(t *testing.T) {
	for _, name := range []string{"bw.tif", "cmyk.tif", "g4.tif", "gray.tif", "jpeg.tif", "pal.tif", "rgba.tif", "rgb-be.tif", "rgb-bigtiff.tif", "rgb.tif", "thumb.tif"} {
		b, err := os.ReadFile("../../../tiff/testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := bdftiff.Open(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			t.Fatal(err)
		}
		ctx, err := CreateContextWithXRefTable(model.NewStatelessConfiguration(), types.PaperSize["A4"])
		if err != nil {
			t.Fatal(err)
		}
		res, err := model.CreateImageResources(ctx.XRefTable, bytes.NewReader(b), false, false)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		w, h := f.IFDs[0].Size()
		if len(res) != len(f.IFDs) || res[0].Width != w || res[0].Height != h {
			t.Errorf("%s: %d resources, the first %d×%d; want %d, %d×%d", name, len(res), res[0].Width, res[0].Height, len(f.IFDs), w, h)
		}
	}
	// the image package reads no TIFF: bdf's reader does not register it
	b, _ := os.ReadFile("../../../tiff/testdata/rgb.tif")
	if _, _, err := image.DecodeConfig(bytes.NewReader(b)); err == nil {
		t.Error("a TIFF format is registered with the image package")
	}
}
