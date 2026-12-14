package tiff

import (
	"errors"
	"image"
	"image/color"
)

// The package does not register the format "tiff" with the image package:
// bdf's picture handling (image/imgconv) does not store TIFF pictures, and
// the converters that take them read them here (Picture, FirstPage). A
// registration would link the reader into every program of the image
// package's callers, among them the PDF converter, which reads no TIFF.

// ErrDamaged is the error of a reader that wants a whole page, for one
// whose pixel data ended early or did not decode (IFD.Decode, which
// returns what decoded).
var ErrDamaged = errors.New("tiff: the pixel data is damaged")

// Config returns the size of the page and the colour model of the image
// Decode returns for it (for JPEG compression, the one of its colour
// samples), without decoding the pixels.
func (d *IFD) Config() (image.Config, error) {
	l, err := d.layout()
	if err != nil {
		return image.Config{}, err
	}
	c := image.Config{Width: l.w, Height: l.h}
	switch {
	case l.photo == PhotometricPalette:
		pal, err := l.palette()
		if err != nil {
			return image.Config{}, err
		}
		c.ColorModel = pal
	case l.ncolor == 1 && l.alpha == 0 && l.bps == 1 && l.comp != CompressionJPEG:
		c.ColorModel = color.Palette{color.Gray{0}, color.Gray{255}}
	case l.ncolor == 1 && l.alpha == 0:
		c.ColorModel = color.GrayModel
	case l.ncolor == 4:
		c.ColorModel = color.CMYKModel
	case l.comp == CompressionJPEG:
		c.ColorModel = color.YCbCrModel
	case l.alpha == 2:
		c.ColorModel = color.NRGBAModel
	default:
		c.ColorModel = color.RGBAModel
	}
	return c, nil
}
