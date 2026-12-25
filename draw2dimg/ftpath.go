// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 13/12/2010 by Laurent Le Goff

package draw2dimg

import (
	"image"

	"github.com/golang/freetype/raster"
	"golang.org/x/image/math/fixed"
)

type FtLineBuilder struct {
	Adder raster.Adder
}

func (liner FtLineBuilder) MoveTo(x, y float64) {
	liner.Adder.Start(fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(y * 64)})
}

func (liner FtLineBuilder) LineTo(x, y float64) {
	liner.Adder.Add1(fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(y * 64)})
}

func (liner FtLineBuilder) LineJoin() {
}

func (liner FtLineBuilder) Close() {
}

func (liner FtLineBuilder) End() {
}

// newRasterizer creates a rasterizer covering the bounds b. A rasterizer only
// handles coordinates starting at 0, so its Dx and Dy fields hold the origin of
// the area it covers. Paths must be added with newLineBuilder.
func newRasterizer(b image.Rectangle) *raster.Rasterizer {
	origin := b.Min
	// The rasterizer rounds coordinates towards 0, so what lies just before its
	// origin leaks into its first row and column. The extra pixel keeps that
	// out of the image, which makes drawing on a sub-image the same as drawing
	// on the whole image.
	if origin.X != 0 {
		origin.X--
	}
	if origin.Y != 0 {
		origin.Y--
	}
	r := raster.NewRasterizer(b.Max.X-origin.X, b.Max.Y-origin.Y)
	r.Dx, r.Dy = origin.X, origin.Y
	return r
}

// newLineBuilder returns a line builder which adds paths in image coordinates
// to a rasterizer created by newRasterizer.
func newLineBuilder(r *raster.Rasterizer) FtLineBuilder {
	if r.Dx == 0 && r.Dy == 0 {
		return FtLineBuilder{Adder: r}
	}
	return FtLineBuilder{Adder: offsetAdder{r, fixed.P(r.Dx, r.Dy)}}
}

// offsetAdder moves the points by -origin before adding them.
type offsetAdder struct {
	adder  raster.Adder
	origin fixed.Point26_6
}

func (o offsetAdder) Start(a fixed.Point26_6) {
	o.adder.Start(a.Sub(o.origin))
}

func (o offsetAdder) Add1(b fixed.Point26_6) {
	o.adder.Add1(b.Sub(o.origin))
}

func (o offsetAdder) Add2(b, c fixed.Point26_6) {
	o.adder.Add2(b.Sub(o.origin), c.Sub(o.origin))
}

func (o offsetAdder) Add3(b, c, d fixed.Point26_6) {
	o.adder.Add3(b.Sub(o.origin), c.Sub(o.origin), d.Sub(o.origin))
}
