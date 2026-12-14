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

package form

import (
	"testing"
	"unicode"

	"golang.org/x/text/width"
)

// TestWideRanges checks wideRanges against golang.org/x/text/width: run
// go run ./tools/copy-module -name pdfcpu after updating it, and update
// the table if this fails.
func TestWideRanges(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		k := width.LookupRune(r).Kind()
		wide := k == width.EastAsianWide || k == width.EastAsianFullwidth
		if got := runeWidth(r) == 2; got != wide && runeWidth(r) != 0 {
			t.Fatalf("%U: wide %v in wideRanges, %v in golang.org/x/text/width", r, got, wide)
		}
	}
	if stringWidth("aあ́") != 3 || truncateWidth("aあい", 3) != "aあ" || truncateWidth("aあい", 2) != "a" {
		t.Error("stringWidth or truncateWidth")
	}
}
