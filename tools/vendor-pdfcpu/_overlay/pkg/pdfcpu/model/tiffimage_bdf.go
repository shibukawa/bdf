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

package model

import (
	"bytes"
	"image"

	bdftiff "github.com/shibukawa/bdf/internal/tiff"
)

// imageConfig is image.DecodeConfig, and for a TIFF file the first page's
// configuration from bdf's TIFF reader, which, unlike
// github.com/hhrutter/tiff, does not register the format with the image
// package.
func imageConfig(data []byte) (image.Config, string, error) {
	if bdftiff.Sniff(data) {
		d, err := bdftiff.FirstPage(data)
		if err != nil {
			return image.Config{}, "", err
		}
		c, err := d.Config()
		return c, "tiff", err
	}
	return image.DecodeConfig(bytes.NewReader(data))
}
