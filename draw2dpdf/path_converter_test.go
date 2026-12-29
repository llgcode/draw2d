// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 29/12/2026 by draw2d contributors

package draw2dpdf_test

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/llgcode/draw2d"
	"github.com/llgcode/draw2d/draw2dpdf"
)

type point struct{ x, y float64 }

// trace returns points along the curve f, which is defined from 0 to 1
func trace(f func(t float64) point) []point {
	const n = 100
	points := make([]point, n+1)
	for i := range points {
		points[i] = f(float64(i) / n)
	}
	return points
}

func arc(cx, cy, rx, ry, startAngle, angle float64) []point {
	return trace(func(t float64) point {
		sin, cos := math.Sincos(startAngle + t*angle)
		return point{cx + rx*cos, cy + ry*sin}
	})
}

func quad(p0, p1, p2 point) []point {
	return trace(func(t float64) point {
		a, b, c := (1-t)*(1-t), 2*(1-t)*t, t*t
		return point{a*p0.x + b*p1.x + c*p2.x, a*p0.y + b*p1.y + c*p2.y}
	})
}

func cubic(p0, p1, p2, p3 point) []point {
	return trace(func(t float64) point {
		u := 1 - t
		a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		return point{a*p0.x + b*p1.x + c*p2.x + d*p3.x, a*p0.y + b*p1.y + c*p2.y + d*p3.y}
	})
}

// tracePdf strokes the path in a pdf and returns points along the line that is
// drawn, read from the path operators in the content of the page.
func tracePdf(t *testing.T, path *draw2d.Path) []point {
	t.Helper()
	pdf := draw2dpdf.NewPdf("P", "mm", "A4")
	pdf.SetCompression(false)
	draw2dpdf.NewGraphicContext(pdf).Stroke(path)
	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		t.Fatal(err)
	}
	k := pdf.GetConversionRatio()
	_, height := pdf.GetPageSize()

	var points []point
	for _, line := range strings.Split(out.String(), "\n") {
		fields := strings.Fields(line)
		var p []point
		for i := 0; i+2 < len(fields); i += 2 {
			var x, y float64
			if _, err := fmt.Sscan(fields[i]+" "+fields[i+1], &x, &y); err != nil {
				break
			}
			p = append(p, point{x / k, height - y/k})
		}
		switch {
		case strings.HasSuffix(line, " m") && len(p) == 1, strings.HasSuffix(line, " l") && len(p) == 1:
			points = append(points, p[0])
		case strings.HasSuffix(line, " v") && len(p) == 2: // starts with the current point as control point
			last := points[len(points)-1]
			points = append(points, cubic(last, last, p[0], p[1])...)
		case strings.HasSuffix(line, " c") && len(p) == 3:
			points = append(points, cubic(points[len(points)-1], p[0], p[1], p[2])...)
		}
	}
	return points
}

// distance returns how far the points are at most from the polyline
func distance(points, polyline []point) float64 {
	largest := 0.0
	for _, p := range points {
		nearest := math.Inf(1)
		for i := 1; i < len(polyline); i++ {
			a, b := polyline[i-1], polyline[i]
			dx, dy := b.x-a.x, b.y-a.y
			f := 0.0
			if l := dx*dx + dy*dy; l > 0 {
				f = math.Max(0, math.Min(1, ((p.x-a.x)*dx+(p.y-a.y)*dy)/l))
			}
			nearest = math.Min(nearest, math.Hypot(p.x-a.x-f*dx, p.y-a.y-f*dy))
		}
		largest = math.Max(largest, nearest)
	}
	return largest
}

func TestConvertPath_Curves(t *testing.T) {
	const deg = math.Pi / 180
	arcs := []struct {
		name                              string
		cx, cy, rx, ry, startAngle, angle float64
	}{
		{"arc from 0", 100, 100, 50, 50, 0, 90 * deg},
		{"arc", 100, 100, 50, 50, 45 * deg, 135 * deg},
		{"negative arc", 100, 100, 50, 50, 45 * deg, -225 * deg},
		{"circle", 100, 100, 50, 50, 0, 360 * deg},
		{"negative circle", 100, 100, 50, 50, 0, -360 * deg},
		{"elliptical arc", 100, 100, 70, 30, -60 * deg, 200 * deg},
	}
	for _, tt := range arcs {
		t.Run(tt.name, func(t *testing.T) {
			path := new(draw2d.Path)
			path.ArcTo(tt.cx, tt.cy, tt.rx, tt.ry, tt.startAngle, tt.angle)
			compare(t, tracePdf(t, path), arc(tt.cx, tt.cy, tt.rx, tt.ry, tt.startAngle, tt.angle))
		})
	}

	t.Run("pie", func(t *testing.T) {
		path := new(draw2d.Path)
		path.MoveTo(100, 100)
		path.ArcTo(100, 100, 50, 50, 30*deg, 100*deg)
		path.Close()
		want := append([]point{{100, 100}}, arc(100, 100, 50, 50, 30*deg, 100*deg)...)
		compare(t, tracePdf(t, path), append(want, point{100, 100}))
	})

	t.Run("quadratic curves", func(t *testing.T) {
		// each curve starts where the previous part of the path ends
		path := new(draw2d.Path)
		path.MoveTo(20, 20)
		path.QuadCurveTo(100, 20, 100, 100)
		path.QuadCurveTo(100, 140, 60, 140)
		path.CubicCurveTo(40, 140, 40, 120, 60, 120)
		path.QuadCurveTo(80, 120, 80, 100)
		path.ArcTo(60, 100, 20, 20, 0, -180*deg)
		path.QuadCurveTo(20, 100, 20, 60)
		path.LineTo(30, 60)
		path.QuadCurveTo(30, 40, 50, 40)
		path.Close()
		path.QuadCurveTo(20, 160, 90, 160)
		want := quad(point{20, 20}, point{100, 20}, point{100, 100})
		want = append(want, quad(point{100, 100}, point{100, 140}, point{60, 140})...)
		want = append(want, cubic(point{60, 140}, point{40, 140}, point{40, 120}, point{60, 120})...)
		want = append(want, quad(point{60, 120}, point{80, 120}, point{80, 100})...)
		want = append(want, arc(60, 100, 20, 20, 0, -180*deg)...)
		want = append(want, quad(point{40, 100}, point{20, 100}, point{20, 60})...)
		want = append(want, quad(point{30, 60}, point{30, 40}, point{50, 40})...)
		want = append(want, quad(point{20, 20}, point{20, 160}, point{90, 160})...)
		compare(t, tracePdf(t, path), want)
	})
}

func compare(t *testing.T, got, want []point) {
	t.Helper()
	if d := math.Max(distance(got, want), distance(want, got)); d > 0.05 {
		t.Errorf("the line in the pdf is %.2f mm off", d)
	}
}
