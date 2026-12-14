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
	"strconv"
	"strings"
	"time"

	"github.com/shibukawa/bdf/internal/xmltree"
	"github.com/shibukawa/tinygodriver/encoding/xmlro"
)

const (
	xmpRDFSpace = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
	xmpXAPSpace = "http://ns.adobe.com/xap/1.0/"
	xmpPDFSpace = "http://ns.adobe.com/pdf/1.3/"
)

// ValidXMPMeta reports whether b is an XMP packet that encoding/xml
// unmarshals into an XMPMeta, which pdfcpu asks of a metadata stream to
// tell whether it is plain text: an x:xmpmeta element whose dates
// (xmp:CreateDate, xmp:ModifyDate) and pdf:Trapped, in the Descriptions of
// its rdf:RDF children, parse. It streams b through bdf's XML reader
// (encoding/xmlro of tinygodriver, which the converters link anyway) up to
// the end of the root element, as encoding/xml reads it, so that the PDF
// converter does not link the decoder of encoding/xml as well.
func ValidXMPMeta(b []byte) bool {
	r := xmltree.Open(b, xmlro.Options{})
	for {
		k, err := r.Next()
		if err != nil || k == xmlro.EOF {
			return false
		}
		if k == xmlro.StartElement {
			break
		}
	}
	if n := xmltree.ElementName(r); n.Space != "adobe:ns:meta/" || n.Local != "xmpmeta" {
		return false
	}
	return xmpChildren(r, func() bool {
		if n := xmltree.ElementName(r); n.Local != "RDF" || n.Space != xmpRDFSpace {
			return true // as encoding/xml skips an element no field takes
		}
		return xmpChildren(r, func() bool {
			if !xmlro.Equal(r.LocalName(), "Description") {
				return true
			}
			return xmpChildren(r, func() bool {
				n := xmltree.ElementName(r)
				switch {
				case n.Space == xmpXAPSpace && (n.Local == "CreateDate" || n.Local == "ModifyDate"):
					v, err := r.ElementText()
					return err == nil && validUserDate(v.String())
				case n.Space == xmpPDFSpace && n.Local == "Trapped":
					v, err := r.ElementText()
					if err != nil {
						return false
					}
					_, err = strconv.ParseBool(strings.TrimSpace(v.String()))
					return err == nil
				}
				return true
			})
		})
	})
}

// xmpChildren calls f on each child element of the element r is on, and
// reports whether f accepted every one and the element read to its end.
func xmpChildren(r *xmlro.Reader, f func() bool) bool {
	e := r.Element()
	for {
		ok, err := r.NextChild(e)
		if err != nil {
			return false
		}
		if !ok {
			return true
		}
		if !f() {
			return false
		}
	}
}

// validUserDate reports whether UserDate.UnmarshalXML parses s.
func validUserDate(s string) bool {
	s = strings.TrimSpace(s)
	for _, layout := range userDateFormats {
		if _, err := time.Parse(layout, s); err == nil {
			return true
		}
	}
	return false
}
