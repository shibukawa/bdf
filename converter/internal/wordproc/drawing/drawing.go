// Package drawing is what the layout of word processing documents
// (package wordproc) asks of the drawings of a Word document: its shapes,
// pictures and charts, drawn with DrawingML, and its theme. Package
// docxdraw provides them, with drawingml, to the DOCX converter. The other
// documents wordproc lays out (HTML, EPUB, Markdown) have none, and their
// programs do not link drawingml, the metafiles it plays and the legacy
// encodings these decode text with.
package drawing

import (
	"github.com/shibukawa/bdf"
	"github.com/shibukawa/bdf/converter/internal/canvas"
	"github.com/shibukawa/bdf/converter/internal/fontset"
	"github.com/shibukawa/bdf/converter/internal/ooxml"
	"github.com/shibukawa/bdf/image/imgconv"
)

// Box is a rectangle on the page, in points.
type Box struct{ X, Y, W, H float64 }

// TextBox is where the text of a shape goes (the content of a wps:txbx).
type TextBox struct {
	// M maps the text area, whose top left corner is (0,0), onto the page.
	// It turns with the shape and, for vertical text, by 90°.
	M canvas.Matrix
	// W and H are the size of the text area: the shape's text rectangle
	// less the insets (W is the line length, also for vertical text).
	W, H float64
	// Anchor is the vertical alignment of the text: "t", "ctr" or "b".
	Anchor string
	// Wrap is false when lines do not wrap at the width (wrap="none").
	Wrap bool
	// Vert is the text direction of the shape's body properties ("horz",
	// "vert", "vert270", "eaVert" …).
	Vert string
}

// Config is what the drawings of a document are made with.
type Config struct {
	// Package is the document the drawings are in, and Part its main part.
	Package *ooxml.Package
	Part    string
	// Doc receives the images and patterns.
	Doc *bdf.Document
	// Fonts lays out the text.
	Fonts *fontset.Set
	// Images controls whether raster images are re-encoded.
	Images imgconv.Options
	// Warn receives non-fatal problems.
	Warn func(msg string)
	// NoTables leaves the values of charts out of the document.
	NoTables bool
	// DrawTextBox lays out and draws the paragraphs of a text box (the
	// element inside wps:txbx) of part.
	DrawTextBox func(cv *canvas.Canvas, content *ooxml.Node, part string, box TextBox)
}

// Drawings draws the drawings of a document and reads its theme.
type Drawings interface {
	// DrawGraphic draws a drawing (a wp:inline or wp:anchor's graphic) of
	// part into box; false when it draws nothing.
	DrawGraphic(cv *canvas.Canvas, graphic *ooxml.Node, part string, box Box) bool
	// DrawImage draws the image of a relationship of part (VML pictures)
	// into box; false when it draws nothing.
	DrawImage(cv *canvas.Canvas, part, rid string, box Box) bool
	// ThemeColor returns a color of the theme of part by its scheme name.
	ThemeColor(part, name string) (bdf.Color, bool)
	// ThemeFont returns the font of the theme of part a typeface reference
	// (+mj-lt, +mn-ea …) names, for a script.
	ThemeFont(part, typeface, script string) string
	// InjectImage stores an image that is not in the package (a picture a
	// template fills in) and returns the relationship that draws it.
	InjectImage(data []byte) (rid string, w, h float64, ok bool)
	// InjectDrawing stores a drawing that is not in the package (a bar
	// code a template fills in) and returns the relationship that draws it.
	InjectDrawing(paint func(o *bdf.Object, x, y, w, h float32)) (rid string)
}

// New makes the drawings of a document (docxdraw.New).
type New func(Config) Drawings
