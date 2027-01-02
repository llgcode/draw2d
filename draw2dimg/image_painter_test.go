// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 31/12/2026 by draw2d contributors

package draw2dimg

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"testing"

	"github.com/llgcode/draw2d/draw2dkit"
)

// customImage hides the optional methods of the image it wraps.
type customImage struct{ draw.Image }

// drawScene uses opaque and translucent colors, and overflows the image.
func drawScene(img draw.Image) {
	gc := NewGraphicContext(img)
	gc.SetFillColor(color.White)
	gc.Clear()

	gc.SetFillColor(color.RGBA{255, 0, 0, 255})
	draw2dkit.Rectangle(gc, 5, 5, 30, 30)
	gc.Fill()

	gc.SetFillColor(color.NRGBA{0, 0, 255, 128})
	gc.SetStrokeColor(color.RGBA{0, 128, 0, 255})
	gc.SetLineWidth(3)
	draw2dkit.Circle(gc, 35, 30, 20.5)
	gc.FillStroke()

	photo := image.NewRGBA(image.Rect(0, 0, 10, 10))
	draw.Draw(photo, photo.Bounds(), image.NewUniform(color.RGBA{255, 200, 0, 255}), image.Point{}, draw.Src)
	gc.Translate(5, 40)
	gc.DrawImage(photo)
}

// All types of images must get the same drawing as an RGBA image (issue #143).
func TestNewGraphicContext_ImageTypes(t *testing.T) {
	r := image.Rect(-3, -2, 50, 60)
	reference := image.NewRGBA(r)
	drawScene(reference)

	images := map[string]draw.Image{
		"NRGBA":   image.NewNRGBA(r),
		"RGBA64":  image.NewRGBA64(r),
		"NRGBA64": image.NewNRGBA64(r),
		"CMYK":    image.NewCMYK(r),
		"Gray":    image.NewGray(r),
		"Gray16":  image.NewGray16(r),
		"Alpha":   image.NewAlpha(r),
		"Alpha16": image.NewAlpha16(r),
		"custom":  customImage{image.NewRGBA(r)},
	}
	for name, img := range images {
		t.Run(name, func(t *testing.T) {
			drawScene(img)
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					want := img.ColorModel().Convert(reference.At(x, y))
					if got := img.At(x, y); !closeColors(got, want) {
						t.Fatalf("pixel (%d, %d) is %v, want %v", x, y, got, want)
					}
				}
			}
		})
	}
}

// Each pixel of a paletted image must get the closest color of the palette.
func TestNewGraphicContext_Paletted(t *testing.T) {
	r := image.Rect(0, 0, 20, 20)
	for name, c := range map[string]color.Color{
		"opaque":      color.RGBA{250, 10, 5, 255},
		"translucent": color.NRGBA{0, 0, 255, 100},
	} {
		t.Run(name, func(t *testing.T) {
			reference := image.NewRGBA(r)
			img := image.NewPaletted(r, palette.Plan9)
			for _, m := range []draw.Image{reference, img} {
				gc := NewGraphicContext(m)
				gc.SetFillColor(color.White)
				gc.Clear()
				gc.SetFillColor(c)
				// The edges cover half of the pixels.
				draw2dkit.Rectangle(gc, 4.5, 4.5, 15.5, 15.5)
				gc.Fill()
			}
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					want := img.Palette.Convert(reference.At(x, y))
					if got := img.At(x, y); got != want {
						t.Fatalf("pixel (%d, %d) is %v, want %v", x, y, got, want)
					}
				}
			}
		})
	}
}

// Drawing on a sub-image must not touch the pixels around it.
func TestNewGraphicContext_PalettedSubImage(t *testing.T) {
	img := image.NewPaletted(image.Rect(0, 0, 20, 20), color.Palette{color.White, color.Black})
	sub := image.Rect(5, 6, 12, 14)
	gc := NewGraphicContext(img.SubImage(sub).(draw.Image))
	gc.SetFillColor(color.Black)
	draw2dkit.Rectangle(gc, -10, -10, 30, 30)
	gc.Fill()
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			want := uint8(0)
			if image.Pt(x, y).In(sub) {
				want = 1
			}
			if got := img.ColorIndexAt(x, y); got != want {
				t.Fatalf("pixel (%d, %d) has index %d, want %d", x, y, got, want)
			}
		}
	}
}

// closeColors tolerates the rounding errors of 8-bit channels.
func closeColors(a, b color.Color) bool {
	const tolerance = 3 * 0x101
	r1, g1, b1, a1 := a.RGBA()
	r2, g2, b2, a2 := b.RGBA()
	for _, d := range []int{int(r1) - int(r2), int(g1) - int(g2), int(b1) - int(b2), int(a1) - int(a2)} {
		if d < -tolerance || d > tolerance {
			return false
		}
	}
	return true
}
