// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 13/12/2010 by Laurent Le Goff

package draw2dbase

import "math"

type DashVertexConverter struct {
	next           Flattener
	x, y, distance float64
	dash           []float64
	currentDash    int
	dashOffset     float64
	split          bool // a dash or gap of the current subpath has ended
}

func NewDashConverter(dash []float64, dashOffset float64, flattener Flattener) *DashVertexConverter {
	var dasher DashVertexConverter
	dasher.dash = dash
	dasher.currentDash = 0
	dasher.dashOffset = reduceDashOffset(dash, dashOffset)
	dasher.next = flattener
	return &dasher
}

// reduceDashOffset returns the equivalent offset that is shorter than the pattern,
// with the same sign. An offset that is infinite or not a number is ignored.
func reduceDashOffset(dash []float64, dashOffset float64) float64 {
	length := 0.0
	for _, d := range dash {
		length += d
	}
	offset := math.Mod(dashOffset, length)
	if math.IsNaN(offset) {
		return 0
	}
	return offset
}

func (dasher *DashVertexConverter) LineTo(x, y float64) {
	dasher.lineTo(x, y)
}

func (dasher *DashVertexConverter) MoveTo(x, y float64) {
	dasher.next.MoveTo(x, y)
	dasher.x, dasher.y = x, y
	dasher.distance = dasher.dashOffset
	dasher.currentDash = 0
	dasher.split = false
	// A negative offset starts in one of the dashes that come before the first one
	for dasher.distance < 0 {
		dasher.currentDash = (dasher.currentDash + len(dasher.dash) - 1) % len(dasher.dash)
		dasher.distance += dasher.dash[dasher.currentDash]
	}
}

func (dasher *DashVertexConverter) LineJoin() {
	dasher.next.LineJoin()
}

// Close closes the path if it is shorter than the first dash. Otherwise only the
// last dash is left to close, and that would connect its end to its own start.
func (dasher *DashVertexConverter) Close() {
	if !dasher.split {
		dasher.next.Close()
	}
}

func (dasher *DashVertexConverter) End() {
	dasher.next.End()
}

func (dasher *DashVertexConverter) lineTo(x, y float64) {
	rest := dasher.dash[dasher.currentDash] - dasher.distance
	for rest < 0 {
		dasher.distance = dasher.distance - dasher.dash[dasher.currentDash]
		dasher.currentDash = (dasher.currentDash + 1) % len(dasher.dash)
		rest = dasher.dash[dasher.currentDash] - dasher.distance
	}
	d := distance(dasher.x, dasher.y, x, y)
	for d >= rest {
		k := rest / d
		lx := dasher.x + k*(x-dasher.x)
		ly := dasher.y + k*(y-dasher.y)
		if dasher.currentDash%2 == 0 {
			// line
			dasher.next.LineTo(lx, ly)
		} else {
			// gap
			dasher.next.End()
			dasher.next.MoveTo(lx, ly)
		}
		d = d - rest
		dasher.x, dasher.y = lx, ly
		dasher.distance = 0
		dasher.split = true
		dasher.currentDash = (dasher.currentDash + 1) % len(dasher.dash)
		rest = dasher.dash[dasher.currentDash]
	}
	// Add to the distance, as this line may not have reached the end of the dash (issue #95)
	dasher.distance += d
	if dasher.currentDash%2 == 0 {
		// line
		dasher.next.LineTo(x, y)
	} else {
		// gap
		dasher.next.End()
		dasher.next.MoveTo(x, y)
	}
	if dasher.distance >= dasher.dash[dasher.currentDash] {
		dasher.distance = dasher.distance - dasher.dash[dasher.currentDash]
		dasher.currentDash = (dasher.currentDash + 1) % len(dasher.dash)
	}
	dasher.x, dasher.y = x, y
}

func distance(x1, y1, x2, y2 float64) float64 {
	return vectorDistance(x2-x1, y2-y1)
}
