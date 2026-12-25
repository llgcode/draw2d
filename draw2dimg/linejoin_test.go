package draw2dimg

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/llgcode/draw2d"
)

// strokeImage returns an image of a black line on a white background
func strokeImage(width float64, join draw2d.LineJoin, draw func(gc *GraphicContext)) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	gc := NewGraphicContext(img)
	gc.SetFillColor(color.White)
	gc.Clear()
	gc.SetStrokeColor(color.Black)
	gc.SetLineWidth(width)
	gc.SetLineCap(draw2d.ButtCap)
	gc.SetLineJoin(join)
	draw(gc)
	gc.Stroke()
	return img
}

func isBlack(img *image.RGBA, x, y int) bool {
	return img.RGBAAt(x, y).R < 128
}

// Issue #27: SetLineJoin had no effect
func TestLineJoin(t *testing.T) {
	polyline := func(closed bool, points ...float64) func(gc *GraphicContext) {
		return func(gc *GraphicContext) {
			gc.MoveTo(points[0], points[1])
			for i := 2; i < len(points); i += 2 {
				gc.LineTo(points[i], points[i+1])
			}
			if closed {
				gc.Close()
			}
		}
	}
	// The outer corner of a right angle at (50, 50) with a width of 40 is at (70, 30).
	// The bevel cuts it at (60, 40) and the arc at (64.1, 35.9).
	paths := []struct {
		name string
		draw func(gc *GraphicContext)
	}{
		{"right turn", polyline(false, 10, 50, 50, 50, 50, 90)},
		{"left turn", polyline(false, 50, 90, 50, 50, 10, 50)},
		{"start of a closed path", polyline(true, 50, 50, 50, 90, 10, 90, 10, 50)},
		{"end of a curve", func(gc *GraphicContext) {
			gc.MoveTo(10, 50)
			gc.QuadCurveTo(30, 50, 50, 50)
			gc.LineTo(50, 90)
		}},
		{"dashes", func(gc *GraphicContext) {
			gc.SetLineDash([]float64{70, 5}, 0)
			gc.MoveTo(10, 50)
			gc.LineTo(50, 50)
			gc.LineTo(50, 90)
		}},
		{"mirrored", func(gc *GraphicContext) {
			gc.Translate(0, 100)
			gc.Scale(1, -1)
			gc.MoveTo(10, 50)
			gc.LineTo(50, 50)
			gc.LineTo(50, 10)
		}},
	}
	joins := []struct {
		join         draw2d.LineJoin
		round, miter bool // whether these parts of the corner are drawn
	}{
		{draw2d.BevelJoin, false, false},
		{draw2d.RoundJoin, true, false},
		{draw2d.MiterJoin, true, true},
	}
	for _, p := range paths {
		for _, j := range joins {
			img := strokeImage(40, j.join, p.draw)
			if !isBlack(img, 57, 42) {
				t.Errorf("%s, %v: the bevel is not drawn", p.name, j.join)
			}
			if got := isBlack(img, 62, 37); got != j.round {
				t.Errorf("%s, %v: round part drawn = %v, want %v", p.name, j.join, got, j.round)
			}
			if got := isBlack(img, 68, 31); got != j.miter {
				t.Errorf("%s, %v: tip of the miter drawn = %v, want %v", p.name, j.join, got, j.miter)
			}
		}
	}
}

func TestLineJoin_MiterLimit(t *testing.T) {
	// The miter goes from x=80 to 80+2/sin(angle/2), and its length is 1/sin(angle/2)
	// times the line width: 8 times for the first height, 12 times for the second
	for _, tt := range []struct {
		ratio float64
		want  bool
	}{{8, true}, {12, false}} {
		h := 70 * math.Tan(math.Asin(1/tt.ratio))
		img := strokeImage(4, draw2d.MiterJoin, func(gc *GraphicContext) {
			gc.MoveTo(10, 50.5-h)
			gc.LineTo(80, 50.5)
			gc.LineTo(10, 50.5+h)
		})
		if got := isBlack(img, 88, 50); got != tt.want {
			t.Errorf("miter of %v times the line width drawn = %v, want %v", tt.ratio, got, tt.want)
		}
	}
}

// With round joins and caps, a line covers exactly the points that are nearer to the path
// than half of its width, even if the segments are much shorter than the width.
func TestLineJoin_RoundCoversLine(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	for n := 0; n < 100; n++ {
		points := []float64{50, 50}
		for i := 0; i < 5; i++ {
			points = append(points, points[2*i]+rnd.Float64()*24-12, points[2*i+1]+rnd.Float64()*24-12)
		}
		closed := n%2 == 1
		halfWidth := 3 + rnd.Float64()*12
		img := strokeImage(2*halfWidth, draw2d.RoundJoin, func(gc *GraphicContext) {
			gc.SetLineCap(draw2d.RoundCap)
			gc.MoveTo(points[0], points[1])
			for i := 2; i < len(points); i += 2 {
				gc.LineTo(points[i], points[i+1])
			}
			if closed {
				gc.Close()
			}
		})
		if closed {
			points = append(points, points[0], points[1])
		}
		for y := 0; y < 100; y++ {
			for x := 0; x < 100; x++ {
				d := math.Inf(1)
				for i := 2; i < len(points); i += 2 {
					d = math.Min(d, segmentDistance(float64(x)+0.5, float64(y)+0.5, points[i-2], points[i-1], points[i], points[i+1]))
				}
				// Leave out the pixels at the edge, which are partly covered
				if math.Abs(d-halfWidth) > 1 && isBlack(img, x, y) != (d < halfWidth) {
					t.Fatalf("path %v, half width %v: pixel (%d, %d) at distance %v drawn = %v",
						points, halfWidth, x, y, d, isBlack(img, x, y))
				}
			}
		}
	}
}

// segmentDistance returns the distance from (x, y) to the segment (x1, y1) - (x2, y2)
func segmentDistance(x, y, x1, y1, x2, y2 float64) float64 {
	dx, dy := x2-x1, y2-y1
	k := math.Max(0, math.Min(1, ((x-x1)*dx+(y-y1)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(x-x1-k*dx, y-y1-k*dy)
}
