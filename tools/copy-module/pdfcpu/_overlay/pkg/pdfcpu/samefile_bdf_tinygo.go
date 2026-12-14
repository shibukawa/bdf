//go:build tinygo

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

import "os"

// sameFile panics: TinyGo has no os.SameFile, and the browser converter
// built with TinyGo writes no files.
func sameFile(a, b os.FileInfo) bool {
	panic("filesystem identity checks are unavailable in the TinyGo browser converter")
}
