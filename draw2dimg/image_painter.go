// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 31/12/2026 by draw2d contributors

package draw2dimg

import (
	"image"
	"image/color"

	"github.com/golang/freetype/raster"

	"golang.org/x/image/draw"
)

// imagePainter is a Painter that paints spans onto any draw.Image.
// It is slower than raster.RGBAPainter, which only supports *image.RGBA.
type imagePainter struct {
	img    draw.Image
	src    image.Uniform
	mask   image.Uniform
	opaque bool
}

func newImagePainter(img draw.Image) *imagePainter {
	return &imagePainter{img: img}
}

// SetColor sets the color to paint the spans.
func (p *imagePainter) SetColor(c color.Color) {
	p.src.C = c
	_, _, _, a := c.RGBA()
	p.opaque = a == 0xffff
}

// Paint satisfies the raster.Painter interface.
func (p *imagePainter) Paint(ss []raster.Span, done bool) {
	for _, s := range ss {
		r := image.Rect(s.X0, s.Y, s.X1, s.Y+1)
		if p.opaque && s.Alpha == 0xffff {
			// Nothing to blend: a paletted image needs only one color lookup.
			draw.Draw(p.img, r, &p.src, image.Point{}, draw.Src)
			continue
		}
		p.mask.C = color.Alpha16{A: uint16(s.Alpha)}
		draw.DrawMask(p.img, r, &p.src, image.Point{}, &p.mask, image.Point{}, draw.Over)
	}
}
