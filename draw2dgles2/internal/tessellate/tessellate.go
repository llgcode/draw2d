// Copyright 2010 The draw2d Authors. All rights reserved.

// Package tessellate cuts the area enclosed by a set of contours into trapezoids
// that a GPU can draw. It has no dependency on OpenGL.
package tessellate

import (
	"math"
	"sort"
)

// minHeight is the height, in pixels, under which a band of the sweep is ignored
const minHeight = 1e-4

// Point is a point in screen coordinates
type Point struct {
	X, Y float64
}

// Trapezoid is an area between two horizontal lines. Its corners are (LeftTop, Top),
// (RightTop, Top), (RightBottom, Bottom) and (LeftBottom, Bottom).
type Trapezoid struct {
	Top, Bottom             float64
	LeftTop, RightTop       float64
	LeftBottom, RightBottom float64
}

// edge is a side of a contour, with y0 < y1
type edge struct {
	x0, y0, x1, y1 float64
	winding        int
}

func (e *edge) at(y float64) float64 {
	switch {
	case y <= e.y0:
		return e.x0
	case y >= e.y1:
		return e.x1
	}
	return e.x0 + (e.x1-e.x0)*(y-e.y0)/(e.y1-e.y0)
}

// span is the inside area between two edges, open from the ordinate top
type span struct {
	left, right *edge
	top         float64
}

func (s span) trapezoid(bottom float64) Trapezoid {
	return Trapezoid{
		Top: s.top, Bottom: bottom,
		LeftTop: s.left.at(s.top), RightTop: s.right.at(s.top),
		LeftBottom: s.left.at(bottom), RightBottom: s.right.at(bottom),
	}
}

// Tessellate returns trapezoids that cover, without overlap, the inside of the
// contours taken together, so a contour within another one can be a hole. Contours
// are implicitly closed and may intersect. The inside is given by the non-zero
// winding rule if nonZero is true, by the even-odd rule otherwise.
func Tessellate(contours [][]Point, nonZero bool) []Trapezoid {
	edges := makeEdges(contours)
	if len(edges) == 0 {
		return nil
	}
	bands := bandLimits(edges)

	var (
		result []Trapezoid
		active []*edge
		spans  []span
		next   int
	)
	for i := 0; i+1 < len(bands); i++ {
		top, bottom := bands[i], bands[i+1]
		middle := (top + bottom) / 2

		// Edges do not cross within a band, so their order at the middle holds for all of it
		kept := active[:0]
		for _, e := range active {
			if e.y1 > middle {
				kept = append(kept, e)
			}
		}
		active = kept
		for ; next < len(edges) && edges[next].y0 <= middle; next++ {
			if edges[next].y1 > middle {
				active = append(active, edges[next])
			}
		}
		sort.SliceStable(active, func(a, b int) bool { return active[a].at(middle) < active[b].at(middle) })

		current := insideSpans(active, top, middle, nonZero)

		// A span between the same edges as in the previous band goes on, the others end
		for _, s := range spans {
			goesOn := false
			for j := range current {
				if current[j].left == s.left && current[j].right == s.right {
					current[j].top = s.top
					goesOn = true
					break
				}
			}
			if !goesOn {
				result = append(result, s.trapezoid(top))
			}
		}
		spans = current
	}
	for _, s := range spans {
		result = append(result, s.trapezoid(bands[len(bands)-1]))
	}
	return result
}

// insideSpans returns the spans of a band from its edges, sorted from left to right
func insideSpans(active []*edge, top, middle float64, nonZero bool) []span {
	var spans []span
	var left *edge
	winding := 0
	inside := func() bool {
		if nonZero {
			return winding != 0
		}
		return winding%2 != 0
	}
	for _, e := range active {
		wasInside := inside()
		winding += e.winding
		switch {
		case !wasInside && inside():
			left = e
			// Join two spans that touch along the same line
			if n := len(spans); n > 0 && spans[n-1].right.at(middle) == e.at(middle) {
				left = spans[n-1].left
				spans = spans[:n-1]
			}
		case wasInside && !inside():
			if left.at(middle) < e.at(middle) {
				spans = append(spans, span{left, e, top})
			}
		}
	}
	return spans
}

// makeEdges returns the edges of the contours sorted by their top, without the horizontal ones
func makeEdges(contours [][]Point) []*edge {
	var edges []*edge
	for _, contour := range contours {
		if !isFinite(contour) {
			continue
		}
		for i, p := range contour {
			q := contour[(i+1)%len(contour)]
			switch {
			case p.Y < q.Y:
				edges = append(edges, &edge{p.X, p.Y, q.X, q.Y, 1})
			case p.Y > q.Y:
				edges = append(edges, &edge{q.X, q.Y, p.X, p.Y, -1})
			}
		}
	}
	sort.SliceStable(edges, func(a, b int) bool { return edges[a].y0 < edges[b].y0 })
	return edges
}

func isFinite(contour []Point) bool {
	for _, p := range contour {
		if math.IsNaN(p.X+p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
			return false
		}
	}
	return true
}

// bandLimits returns the sorted ordinates where an edge starts, ends or crosses another one
func bandLimits(edges []*edge) []float64 {
	ys := make([]float64, 0, 2*len(edges))
	var active []*edge
	for _, e := range edges {
		ys = append(ys, e.y0, e.y1)
		left, right := math.Min(e.x0, e.x1), math.Max(e.x0, e.x1)
		kept := active[:0]
		for _, o := range active {
			if o.y1 <= e.y0 {
				continue
			}
			kept = append(kept, o)
			if math.Max(o.x0, o.x1) < left || math.Min(o.x0, o.x1) > right {
				continue
			}
			top, bottom := e.y0, math.Min(e.y1, o.y1)
			dTop, dBottom := e.at(top)-o.at(top), e.at(bottom)-o.at(bottom)
			if dTop*dBottom < 0 {
				ys = append(ys, top+(bottom-top)*dTop/(dTop-dBottom))
			}
		}
		active = append(kept, e)
	}
	sort.Float64s(ys)
	limits := ys[:1]
	for _, y := range ys[1:] {
		if y-limits[len(limits)-1] > minHeight {
			limits = append(limits, y)
		}
	}
	return limits
}
