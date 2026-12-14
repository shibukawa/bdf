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
	"errors"
	"io"
)

// ErrInstalledFontsUnavailable is the error of installing a font, or of
// reading one installed, with bdf's copy of pdfcpu. pdfcpu keeps the
// fonts it installs in its configuration directory with encoding/gob;
// bdf's copy has no such directory (model.NewDefaultConfiguration) and
// leaves encoding/gob out. The core fonts are not installed fonts.
var ErrInstalledFontsUnavailable = errors.New("pdfcpu: installed fonts are not available in bdf")

func encodeInstalled(io.Writer, any) error { return ErrInstalledFontsUnavailable }

func decodeInstalled(io.Reader, any) error { return ErrInstalledFontsUnavailable }
