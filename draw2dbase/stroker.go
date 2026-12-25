// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 13/12/2010 by Laurent Le Goff

package draw2dbase

import (
	"math"

	"github.com/llgcode/draw2d"
)

// miterLimit is the largest ratio of the length of a miter to the width of the line.
// Sharper corners get a bevel join. This is the default limit of PDF.
const miterLimit = 10

type LineStroker struct {
	Flattener     Flattener
	HalfLineWidth float64
	Cap           draw2d.LineCap
	Join          draw2d.LineJoin
	vertices      []float64
	rewind        []float64
	x, y, nx, ny  float64
	length        float64 // length of the last segment
	firstLength   float64 // length of the first segment
	corner        bool    // LineJoin was called at the current point
	closed        bool    // a closed path has no ends, so no caps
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

// LineJoin tells that the current point is a corner of the path, where the next segment
// has to be joined with the style Join. The other points are inside a curve that was cut
// into segments: they always get a round join, so that the curve stays smooth.
func (l *LineStroker) LineJoin() {
	l.corner = true
}

func (l *LineStroker) line(x1, y1, x2, y2 float64) {
	dx := (x2 - x1)
	dy := (y2 - y1)
	d := vectorDistance(dx, dy)
	if d != 0 {
		nx := dy * l.HalfLineWidth / d
		ny := -(dx * l.HalfLineWidth / d)
		if len(l.vertices) > 0 {
			l.addJoin(nx, ny, d)
		} else {
			l.firstLength = d
		}
		l.appendVertex(x1+nx, y1+ny, x2+nx, y2+ny, x1-nx, y1-ny, x2-nx, y2-ny)
		l.x, l.y, l.nx, l.ny = x2, y2, nx, ny
		l.length = d
		l.corner = false
	}
}

func (l *LineStroker) Close() {
	if len(l.vertices) > 1 {
		l.closed = true
		// Join the last segment to the first one
		nx, ny := (l.vertices[0]-l.rewind[0])/2, (l.vertices[1]-l.rewind[1])/2
		l.corner = true
		l.addJoin(nx, ny, l.firstLength)
		l.appendVertex(l.vertices[0], l.vertices[1], l.rewind[0], l.rewind[1])
		l.nx, l.ny, l.length = nx, ny, l.firstLength
	}
}

func (l *LineStroker) End() {
	if len(l.vertices) > 1 {
		l.Flattener.MoveTo(l.vertices[0], l.vertices[1])
		for i, j := 2, 3; j < len(l.vertices); i, j = i+2, j+2 {
			l.Flattener.LineTo(l.vertices[i], l.vertices[j])
		}
	}
	if n, m := len(l.vertices), len(l.rewind); n > 1 && !l.closed {
		l.addCap(l.vertices[n-2], l.vertices[n-1], l.rewind[m-2], l.rewind[m-1])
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
	l.length, l.firstLength = 0, 0
	l.corner, l.closed = false, false
}

// addJoin adds the points between the last segment and the next one, which starts at the
// current point. (nx, ny) and length are the normal vector and the length of the next one.
func (l *LineStroker) addJoin(nx, ny, length float64) {
	// Vector along the last segment, as long as its normal vector
	tx, ty := -l.ny, l.nx
	w2 := l.HalfLineWidth * l.HalfLineWidth
	if w2 == 0 {
		return
	}
	cos := (nx*l.nx + ny*l.ny) / w2
	sin := (nx*tx + ny*ty) / w2

	// The side of vertices is outside of the turn if the normal vector turns forward
	outer, inner, side := &l.vertices, &l.rewind, 1.0
	if sin < 0 {
		outer, inner, side = &l.rewind, &l.vertices, -1.0
	}
	// Also turns -0 into 0, which matters to Atan2 when the line goes back
	sin = math.Abs(sin)

	// Inside of the turn, the edges of the segments cross each other. If a segment is too
	// short for that, going through the current point avoids holes in the line.
	if l.HalfLineWidth*sin > math.Min(l.length, length) {
		*inner = append(*inner, l.x, l.y)
	}

	join := draw2d.RoundJoin
	if l.corner {
		join = l.Join
	}
	switch join {
	case draw2d.RoundJoin:
		l.arc(l.x, l.y, side*l.nx, side*l.ny, tx, ty, math.Atan2(sin, cos), func(x, y float64) {
			*outer = append(*outer, x, y)
		})
	case draw2d.MiterJoin:
		// The ratio of the miter length to the line width is sqrt(2 / (1 + cos))
		if 2 <= miterLimit*miterLimit*(1+cos) {
			k := side / (1 + cos)
			*outer = append(*outer, l.x+k*(l.nx+nx), l.y+k*(l.ny+ny))
		}
	}
}

// arc sends to add the points of an arc around (cx, cy), without its two ends. The arc
// starts at the vector (nx, ny) from the center and turns by angle towards (tx, ty).
func (l *LineStroker) arc(cx, cy, nx, ny, tx, ty, angle float64, add func(x, y float64)) {
	// More segments for wide lines, so that the arc stays smooth
	halfCircle := math.Max(16, math.Ceil(5*math.Sqrt(l.HalfLineWidth)))
	segments := int(math.Ceil(halfCircle * angle / math.Pi))
	for i := 1; i < segments; i++ {
		sin, cos := math.Sincos(angle * float64(i) / float64(segments))
		add(cx+nx*cos+tx*sin, cy+ny*cos+ty*sin)
	}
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
		l.arc(cx, cy, nx, ny, tx, ty, math.Pi, l.Flattener.LineTo)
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
