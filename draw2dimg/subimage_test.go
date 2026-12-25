package draw2dimg

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/llgcode/draw2d"
	"github.com/llgcode/draw2d/draw2dkit"
)

// Drawing on a sub-image must give the same pixels as drawing on the whole
// image, and leave the pixels outside of the sub-image untouched (issue #88).
func TestSubImage_SameAsWholeImage(t *testing.T) {
	photo := image.NewRGBA(image.Rect(0, 0, 40, 30))
	draw.Draw(photo, photo.Bounds(), image.NewUniform(color.RGBA{0, 0, 255, 255}), image.Point{}, draw.Src)

	scenes := map[string]func(gc *GraphicContext){
		"clear": func(gc *GraphicContext) {
			gc.Clear()
		},
		"fill": func(gc *GraphicContext) {
			draw2dkit.Rectangle(gc, -200, -200, 200, 200)
			gc.Fill()
		},
		"fill even-odd": func(gc *GraphicContext) {
			gc.SetFillRule(draw2d.FillRuleEvenOdd)
			draw2dkit.Circle(gc, 45.3, 40.7, 42.5)
			draw2dkit.Circle(gc, 45.3, 40.7, 25.2)
			gc.Fill()
		},
		"stroke": func(gc *GraphicContext) {
			gc.SetLineWidth(3.5)
			gc.MoveTo(-60, -45)
			gc.LineTo(95, 80)
			gc.LineTo(20.5, 85)
			gc.LineTo(30.5, -50)
			gc.Stroke()
		},
		"dashed fill and stroke": func(gc *GraphicContext) {
			gc.SetLineDash([]float64{7, 4}, 0)
			gc.SetLineWidth(2)
			draw2dkit.Ellipse(gc, 40, 40, 38, 30)
			gc.FillStroke()
		},
		"image": func(gc *GraphicContext) {
			gc.Translate(15, 20)
			gc.Rotate(0.3)
			gc.DrawImage(photo)
		},
	}
	whole := image.Rect(0, 0, 100, 90)
	negative := image.Rect(-70, -60, 100, 90)
	tests := []struct {
		name        string
		parent, sub image.Rectangle
	}{
		{"offset", whole, image.Rect(30, 25, 80, 75)},
		{"horizontal offset", whole, image.Rect(30, 0, 80, 75)},
		{"vertical offset", whole, image.Rect(0, 25, 80, 75)},
		{"no offset", whole, image.Rect(0, 0, 50, 45)},
		{"negative origin", negative, image.Rect(-50, -40, 60, 70)},
		{"all negative", negative, image.Rect(-50, -40, -10, -5)},
	}
	for _, tt := range tests {
		for name, scene := range scenes {
			t.Run(tt.name+"/"+name, func(t *testing.T) {
				paint := func(img *image.RGBA) {
					gc := NewGraphicContext(img)
					gc.SetFillColor(color.RGBA{255, 0, 0, 255})
					gc.SetStrokeColor(color.RGBA{0, 128, 0, 255})
					scene(gc)
				}
				want := newWhite(tt.parent)
				paint(want)
				got := newWhite(tt.parent)
				paint(got.SubImage(tt.sub).(*image.RGBA))

				wrong := 0
				for y := tt.parent.Min.Y; y < tt.parent.Max.Y; y++ {
					for x := tt.parent.Min.X; x < tt.parent.Max.X; x++ {
						expected := color.RGBA{255, 255, 255, 255}
						if image.Pt(x, y).In(tt.sub) {
							expected = want.RGBAAt(x, y)
						}
						if c := got.RGBAAt(x, y); c != expected {
							if wrong == 0 {
								t.Errorf("pixel (%d, %d) is %v, want %v", x, y, c, expected)
							}
							wrong++
						}
					}
				}
				if wrong > 0 {
					t.Errorf("%d wrong pixels", wrong)
				}
			})
		}
	}
}

// The area with negative coordinates must be painted, exactly where asked.
func TestNegativeBounds_Fill(t *testing.T) {
	img := newWhite(image.Rect(-20, -10, 20, 10))
	gc := NewGraphicContext(img)
	red := color.RGBA{255, 0, 0, 255}
	gc.SetFillColor(red)
	draw2dkit.Rectangle(gc, -15, -5, 5, 5)
	gc.Fill()
	for y := -10; y < 10; y++ {
		for x := -20; x < 20; x++ {
			want := color.RGBA{255, 255, 255, 255}
			if image.Pt(x, y).In(image.Rect(-15, -5, 5, 5)) {
				want = red
			}
			if got := img.RGBAAt(x, y); got != want {
				t.Fatalf("pixel (%d, %d) is %v, want %v", x, y, got, want)
			}
		}
	}
}

func newWhite(r image.Rectangle) *image.RGBA {
	img := image.NewRGBA(r)
	draw.Draw(img, r, image.White, image.Point{}, draw.Src)
	return img
}
