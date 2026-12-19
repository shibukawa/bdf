// Added for bdf: FastParse of parser.go, which the copy leaves out with
// Parse (see internal/dom/README.md).

package dom

import (
	"io"

	"golang.org/x/net/html"
)

// FastParse parses html.Node from the specified reader without caring about
// text encoding. It always assume that the input uses UTF-8 encoding.
func FastParse(r io.Reader) (*html.Node, error) {
	return html.Parse(r)
}
