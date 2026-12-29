// Copyright 2015 The draw2d Authors. All rights reserved.
// created: 26/06/2015 by Stani Michiels

package draw2dpdf

import (
	"math"

	"github.com/llgcode/draw2d"
)

// ConvertPath converts a paths to the pdf api
func ConvertPath(path *draw2d.Path, pdf Vectorizer) {
	var startX, startY float64 = 0, 0
	var x, y float64 = 0, 0 // current point
	i := 0
	for _, cmp := range path.Components {
		switch cmp {
		case draw2d.MoveToCmp:
			startX, startY = path.Points[i], path.Points[i+1]
			pdf.MoveTo(startX, startY)
			x, y = startX, startY
			i += 2
		case draw2d.LineToCmp:
			x, y = path.Points[i], path.Points[i+1]
			pdf.LineTo(x, y)
			i += 2
		case draw2d.QuadCurveToCmp:
			// gofpdf.CurveTo does not draw a quadratic curve, so convert it to a cubic one
			cx, cy := path.Points[i], path.Points[i+1]
			endX, endY := path.Points[i+2], path.Points[i+3]
			pdf.CurveBezierCubicTo(x+(cx-x)*2/3, y+(cy-y)*2/3, endX+(cx-endX)*2/3, endY+(cy-endY)*2/3, endX, endY)
			x, y = endX, endY
			i += 4
		case draw2d.CubicCurveToCmp:
			pdf.CurveBezierCubicTo(path.Points[i], path.Points[i+1], path.Points[i+2], path.Points[i+3], path.Points[i+4], path.Points[i+5])
			x, y = path.Points[i+4], path.Points[i+5]
			i += 6
		case draw2d.ArcToCmp:
			x, y = convertArc(pdf, path.Points[i], path.Points[i+1], path.Points[i+2], path.Points[i+3], path.Points[i+4], path.Points[i+5])
			i += 6
		case draw2d.CloseCmp:
			pdf.LineTo(startX, startY)
			pdf.ClosePath()
			x, y = startX, startY
		}
	}
}

// convertArc draws an arc as cubic bezier curves of at most a quarter turn
// and returns its end point. gofpdf.ArcTo is not used, because it measures
// angles counterclockwise and draws every clockwise arc with only two curves.
func convertArc(pdf Vectorizer, cx, cy, rx, ry, startAngle, angle float64) (x, y float64) {
	segments := math.Max(1, math.Ceil(math.Abs(angle)/(math.Pi/2)))
	step := angle / segments
	k := 4.0 / 3.0 * math.Tan(step/4) // length of the control lines for a unit circle
	sin, cos := math.Sincos(startAngle)
	for j := 1.0; j <= segments; j++ {
		endSin, endCos := math.Sincos(startAngle + j*step)
		pdf.CurveBezierCubicTo(
			cx+rx*(cos-k*sin), cy+ry*(sin+k*cos),
			cx+rx*(endCos+k*endSin), cy+ry*(endSin-k*endCos),
			cx+rx*endCos, cy+ry*endSin)
		sin, cos = endSin, endCos
	}
	return cx + rx*cos, cy + ry*sin
}
