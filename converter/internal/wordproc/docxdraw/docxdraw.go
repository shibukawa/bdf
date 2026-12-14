// Package docxdraw draws the drawings of Word documents with drawingml,
// for the layout of package wordproc (see package drawing). Only the DOCX
// converter imports it, so that the converters of HTML, EPUB and Markdown,
// which share the layout, do not link drawingml.
package docxdraw

import (
	"github.com/shibukawa/bdf"
	"github.com/shibukawa/bdf/converter/internal/canvas"
	"github.com/shibukawa/bdf/converter/internal/ooxml"
	"github.com/shibukawa/bdf/converter/internal/ooxml/drawingml"
	"github.com/shibukawa/bdf/converter/internal/wordproc/drawing"
)

// New makes the drawings of a Word document with drawingml.
func New(cfg drawing.Config) drawing.Drawings {
	r := drawingml.New(drawingml.Config{Package: cfg.Package, Doc: cfg.Doc, Fonts: cfg.Fonts, Images: cfg.Images, NoTables: cfg.NoTables, Warn: cfg.Warn})
	d := &drawings{r: r, dr: r.NewDrawing(cfg.Part, nil, host{cfg.DrawTextBox})}
	r.SetPlace("pages", 0)
	return d
}

type drawings struct {
	r  *drawingml.Renderer
	dr *drawingml.Drawing
}

func (d *drawings) DrawGraphic(cv *canvas.Canvas, graphic *ooxml.Node, part string, box drawing.Box) bool {
	return d.dr.DrawGraphic(cv, graphic, part, drawingml.Box(box))
}

func (d *drawings) DrawImage(cv *canvas.Canvas, part, rid string, box drawing.Box) bool {
	return d.dr.DrawImage(cv, part, rid, drawingml.Box(box))
}

func (d *drawings) ThemeColor(part, name string) (bdf.Color, bool) { return d.r.ThemeColor(part, name) }

func (d *drawings) ThemeFont(part, typeface, script string) string {
	return d.r.ThemeFont(part, typeface, script)
}

func (d *drawings) InjectImage(data []byte) (rid string, w, h float64, ok bool) {
	return d.r.InjectImage(data)
}

func (d *drawings) InjectDrawing(paint func(o *bdf.Object, x, y, w, h float32)) string {
	return d.r.InjectDrawing(paint)
}

// host is the drawingml.Host of a Word document's drawings: Word shapes
// have no placeholders or master text styles, and their text boxes hold
// WordprocessingML paragraphs, which the layout draws.
type host struct {
	drawTextBox func(cv *canvas.Canvas, content *ooxml.Node, part string, box drawing.TextBox)
}

func (host) Placeholder(ph *ooxml.Node, part string) ([]drawingml.Inherited, bool) { return nil, true }

func (host) TextStyle(phType string) *ooxml.Node { return nil }

func (host) Field(typ string) (string, bool) { return "", false }

func (host) Link(action string, target ooxml.Rel) string { return "" }

// DrawTextBox implements drawingml.TextBoxHost.
func (h host) DrawTextBox(cv *canvas.Canvas, content *ooxml.Node, part string, box drawingml.TextBox) {
	h.drawTextBox(cv, content, part, drawing.TextBox{M: box.M, W: box.W, H: box.H, Anchor: box.Anchor, Wrap: box.Wrap, Vert: box.Vert})
}
