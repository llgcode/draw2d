// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 13/12/2010 by Laurent Le Goff

package draw2dbase

import (
	"math"

	"github.com/llgcode/draw2d"
)

type LineStroker struct {
	Flattener     Flattener
	HalfLineWidth float64
	Cap           draw2d.LineCap
	Join          draw2d.LineJoin
	vertices      []float64
	rewind        []float64
	x, y, nx, ny  float64
	closed        bool // a closed path has no ends, so no caps
}

func NewLineStroker(c draw2d.LineCap, j draw2d.LineJoin, flattener Flattener) *LineStroker {
	l := new(LineStroker)
	l.Flattener = flattener
	l.HalfLineWidth = 0.5
	l.Cap = c
	l.Join = j
	return l
}

func (l *LineStroker) MoveTo(x, y float64) {
	l.x, l.y = x, y
}

func (l *LineStroker) LineTo(x, y float64) {
	l.line(l.x, l.y, x, y)
}

func (l *LineStroker) LineJoin() {

}

func (l *LineStroker) line(x1, y1, x2, y2 float64) {
	dx := (x2 - x1)
	dy := (y2 - y1)
	d := vectorDistance(dx, dy)
	if d != 0 {
		nx := dy * l.HalfLineWidth / d
		ny := -(dx * l.HalfLineWidth / d)
		l.appendVertex(x1+nx, y1+ny, x2+nx, y2+ny, x1-nx, y1-ny, x2-nx, y2-ny)
		l.x, l.y, l.nx, l.ny = x2, y2, nx, ny
	}
}

func (l *LineStroker) Close() {
	if len(l.vertices) > 1 {
		l.closed = true
		l.appendVertex(l.vertices[0], l.vertices[1], l.rewind[0], l.rewind[1])
	}
}

func (l *LineStroker) End() {
	if len(l.vertices) > 1 {
		l.Flattener.MoveTo(l.vertices[0], l.vertices[1])
		for i, j := 2, 3; j < len(l.vertices); i, j = i+2, j+2 {
			l.Flattener.LineTo(l.vertices[i], l.vertices[j])
		}
	}
	if n := len(l.vertices); n > 1 && !l.closed {
		l.addCap(l.vertices[n-2], l.vertices[n-1], l.rewind[n-2], l.rewind[n-1])
	}
	for i, j := len(l.rewind)-2, len(l.rewind)-1; j > 0; i, j = i-2, j-2 {
		l.Flattener.LineTo(l.rewind[i], l.rewind[j])
	}
	if len(l.vertices) > 1 {
		if !l.closed {
			l.addCap(l.rewind[0], l.rewind[1], l.vertices[0], l.vertices[1])
		}
		l.Flattener.LineTo(l.vertices[0], l.vertices[1])
	}
	l.Flattener.End()
	// reinit vertices
	l.vertices = l.vertices[0:0]
	l.rewind = l.rewind[0:0]
	l.x, l.y, l.nx, l.ny = 0, 0, 0, 0
	l.closed = false
}

// addCap adds the points between (x1, y1) and (x2, y2), the two corners at an end of
// the line, in the order in which the outline goes through them. A butt cap has none.
func (l *LineStroker) addCap(x1, y1, x2, y2 float64) {
	// Center of the end, and vector from there to the first corner
	cx, cy := (x1+x2)/2, (y1+y2)/2
	nx, ny := x1-cx, y1-cy
	// Same length, pointing away from the line
	tx, ty := -ny, nx
	switch l.Cap {
	case draw2d.SquareCap:
		l.Flattener.LineTo(x1+tx, y1+ty)
		l.Flattener.LineTo(x2+tx, y2+ty)
	case draw2d.RoundCap:
		// More segments for wide lines, so that the half circle stays smooth
		segments := int(math.Max(16, math.Ceil(5*math.Sqrt(l.HalfLineWidth))))
		for i := 1; i < segments; i++ {
			sin, cos := math.Sincos(math.Pi * float64(i) / float64(segments))
			l.Flattener.LineTo(cx+nx*cos+tx*sin, cy+ny*cos+ty*sin)
		}
	}
}

func (l *LineStroker) appendVertex(vertices ...float64) {
	s := len(vertices) / 2
	l.vertices = append(l.vertices, vertices[:s]...)
	l.rewind = append(l.rewind, vertices[s:]...)
}

func vectorDistance(dx, dy float64) float64 {
	return float64(math.Sqrt(dx*dx + dy*dy))
}
