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
	"encoding/xml"
	"testing"
)

// TestValidXMPMeta compares ValidXMPMeta with encoding/xml.
func TestValidXMPMeta(t *testing.T) {
	const head = `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">`
	const tail = `</rdf:RDF></x:xmpmeta>`
	desc := func(s string) string {
		return head + `<rdf:Description xmlns:xmp="http://ns.adobe.com/xap/1.0/" xmlns:pdf="http://ns.adobe.com/pdf/1.3/">` + s + `</rdf:Description>` + tail
	}
	for _, s := range []string{
		"", "not xml", "<a/>", head + tail,
		`<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>` + head + tail + `<?xpacket end="w"?>`,
		`<x:xmpmeta xmlns:x="other"/>`,
		`<x:xmpmeta xmlns:x="adobe:ns:meta/"><RDF/></x:xmpmeta>`,
		desc(`<xmp:CreateDate>2024-05-06T07:08:09+02:00</xmp:CreateDate>`),
		desc(`<xmp:CreateDate>2024-05</xmp:CreateDate><xmp:ModifyDate> 2024 </xmp:ModifyDate>`),
		desc(`<xmp:CreateDate>yesterday</xmp:CreateDate>`),
		desc(`<xmp:ModifyDate>2024-13-40</xmp:ModifyDate>`),
		desc(`<pdf:Trapped>True</pdf:Trapped>`),
		desc(`<pdf:Trapped>Unknown</pdf:Trapped>`),
		desc(`<pdf:Producer>x</pdf:Producer><dc:title xmlns:dc="http://purl.org/dc/elements/1.1/"><rdf:Alt><rdf:li>t</rdf:li></rdf:Alt></dc:title>`),
		head + `<rdf:Description/>` + tail,
		head + tail + `trailing <junk`,
		head + `<rdf:Description><unclosed>` + tail,
		desc(`<xmp:CreateDate>2024-05-06<b>x</b></xmp:CreateDate>`),
		desc(`<pdf:Trapped> &#84;rue </pdf:Trapped>`),
		`<x:xmpmeta xmlns:x="adobe:ns:meta/"><r:RDF xmlns:r="urn:x"><r:Description xmlns:xmp="http://ns.adobe.com/xap/1.0/"><xmp:CreateDate>no</xmp:CreateDate></r:Description></r:RDF></x:xmpmeta>`,
		head + `<d:Description xmlns:d="urn:y" xmlns:xmp="http://ns.adobe.com/xap/1.0/"><xmp:CreateDate>no</xmp:CreateDate></d:Description>` + tail,
		desc(`<a:CreateDate xmlns:a="urn:z">no</a:CreateDate>`),
	} {
		var x XMPMeta
		want := xml.Unmarshal([]byte(s), &x) == nil
		if got := ValidXMPMeta([]byte(s)); got != want {
			t.Errorf("%q: %v, encoding/xml %v", s, got, want)
		}
	}
}
