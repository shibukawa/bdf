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

package font

import (
	"testing"

	"golang.org/x/text/encoding/charmap"
)

// TestWindows1252 checks windows1252 against golang.org/x/text.
func TestWindows1252(t *testing.T) {
	for i, v := range windows1252 {
		if got := charmap.Windows1252.DecodeByte(byte(0x80 + i)); got != rune(v) {
			t.Errorf("0x%02X: %U in golang.org/x/text, %U in windows1252", 0x80+i, got, v)
		}
	}
}
