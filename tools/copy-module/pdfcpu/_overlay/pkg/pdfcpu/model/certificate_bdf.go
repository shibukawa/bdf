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

import "sync/atomic"

// bdf's copy leaves out certificate.go, and with it crypto/x509: bdf
// validates no signature and installs no certificate with pdfcpu. These
// are what the configuration keeps of it.

// TrustedCertDir is the location for installed trusted certificates.
var TrustedCertDir string

var certificateStoreRevision atomic.Uint64

// MarkCertificateStoreChanged records that the certificate store changed.
func MarkCertificateStoreChanged() {
	certificateStoreRevision.Add(1)
}
