// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 07/02/2026 by draw2d contributors

package draw2dbase

import (
	"math"
	"testing"

	"github.com/llgcode/draw2d"
)

func TestLineStroker_BasicLine(t *testing.T) {
	segPath := &SegmentedPath{}
	stroker := NewLineStroker(draw2d.RoundCap, draw2d.RoundJoin, segPath)
	stroker.HalfLineWidth = 1.0
	
	stroker.MoveTo(0, 0)
	stroker.LineTo(10, 0)
	stroker.End()
	
	// Should produce output in the inner flattener
	if len(segPath.Points) == 0 {
		t.Error("LineStroker should produce output")
	}
}

func TestLineStroker_HalfLineWidth(t *testing.T) {
	segPath1 := &SegmentedPath{}
	stroker1 := NewLineStroker(draw2d.RoundCap, draw2d.RoundJoin, segPath1)
	stroker1.HalfLineWidth = 1.0
	stroker1.MoveTo(0, 0)
	stroker1.LineTo(10, 0)
	stroker1.End()
	
	segPath2 := &SegmentedPath{}
	stroker2 := NewLineStroker(draw2d.RoundCap, draw2d.RoundJoin, segPath2)
	stroker2.HalfLineWidth = 2.0
	stroker2.MoveTo(0, 0)
	stroker2.LineTo(10, 0)
	stroker2.End()
	
	// Different line widths should produce different output
	if len(segPath1.Points) == len(segPath2.Points) {
		// Check if points are actually different
		allSame := true
		for i := range segPath1.Points {
			if segPath1.Points[i] != segPath2.Points[i] {
				allSame = false
				break
			}
		}
		if allSame && len(segPath1.Points) > 0 {
			t.Error("Different HalfLineWidth should produce different output")
		}
	}
}

func TestLineStroker_End(t *testing.T) {
	segPath := &SegmentedPath{}
	stroker := NewLineStroker(draw2d.RoundCap, draw2d.RoundJoin, segPath)
	stroker.HalfLineWidth = 1.0
	
	stroker.MoveTo(0, 0)
	stroker.LineTo(10, 0)
	stroker.LineTo(10, 10)
	
	initialLen := len(segPath.Points)
	stroker.End()
	afterEndLen := len(segPath.Points)
	
	// End should flush output
	if afterEndLen <= initialLen {
		t.Error("End should flush and add points to output")
	}
	
	// After End, internal state should be reset
	if len(stroker.vertices) != 0 || len(stroker.rewind) != 0 {
		t.Error("End should reset internal vertices and rewind")
	}
}

func TestVectorDistance(t *testing.T) {
	tests := []struct {
		name     string
		dx, dy   float64
		expected float64
	}{
		{"horizontal", 3, 0, 3},
		{"vertical", 0, 4, 4},
		{"diagonal", 3, 4, 5},
		{"zero", 0, 0, 0},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := vectorDistance(tt.dx, tt.dy)
			if math.Abs(result-tt.expected) > 1e-6 {
				t.Errorf("vectorDistance(%f, %f) = %f, want %f", tt.dx, tt.dy, result, tt.expected)
			}
		})
	}
}

func TestLineStroker_Caps(t *testing.T) {
	tests := []struct {
		name       string
		cap        draw2d.LineCap
		close      bool
		minX, maxX float64
		corner     bool // the outline goes through the corner of a square cap
	}{
		{"butt", draw2d.ButtCap, false, 0, 10, false},
		{"square", draw2d.SquareCap, false, -2, 12, true},
		{"round", draw2d.RoundCap, false, -2, 12, false},
		{"closed path has no caps", draw2d.SquareCap, true, 0, 10, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segPath := &SegmentedPath{}
			stroker := NewLineStroker(tt.cap, draw2d.BevelJoin, segPath)
			stroker.HalfLineWidth = 2
			// The second time checks that End resets the stroker
			for i := 0; i < 2; i++ {
				segPath.Points = nil
				stroker.MoveTo(0, 0)
				stroker.LineTo(10, 0)
				if tt.close {
					stroker.LineJoin()
					stroker.LineTo(0, 0)
					stroker.Close()
				}
				stroker.End()

				minX, maxX, corner := math.Inf(1), math.Inf(-1), false
				for i := 0; i < len(segPath.Points); i += 2 {
					x, y := segPath.Points[i], segPath.Points[i+1]
					minX, maxX = math.Min(minX, x), math.Max(maxX, x)
					corner = corner || (x == 12 && math.Abs(y) == 2)
				}
				if math.Abs(minX-tt.minX) > 1e-6 || math.Abs(maxX-tt.maxX) > 1e-6 {
					t.Errorf("outline goes from x=%v to x=%v, want %v to %v", minX, maxX, tt.minX, tt.maxX)
				}
				if corner != tt.corner {
					t.Errorf("square corner = %v, want %v", corner, tt.corner)
				}
			}
		})
	}
}

func TestLineStroker_JoinWhenLineGoesBack(t *testing.T) {
	for _, tt := range []struct {
		join       draw2d.LineJoin
		minX, maxX float64
	}{
		{draw2d.BevelJoin, 0, 10},
		{draw2d.RoundJoin, -2, 12},
		{draw2d.MiterJoin, 0, 10}, // over the miter limit
	} {
		path := new(draw2d.Path)
		path.MoveTo(0, 0)
		path.LineTo(10, 0)
		path.Close()
		segPath := &SegmentedPath{}
		stroker := NewLineStroker(draw2d.ButtCap, tt.join, segPath)
		stroker.HalfLineWidth = 2
		Flatten(path, stroker, 1)

		minX, maxX := math.Inf(1), math.Inf(-1)
		for i := 0; i < len(segPath.Points); i += 2 {
			minX, maxX = math.Min(minX, segPath.Points[i]), math.Max(maxX, segPath.Points[i])
		}
		if math.Abs(minX-tt.minX) > 1e-6 || math.Abs(maxX-tt.maxX) > 1e-6 {
			t.Errorf("%v: outline goes from x=%v to x=%v, want %v to %v", tt.join, minX, maxX, tt.minX, tt.maxX)
		}
	}
}

func TestLineStroker_CurveStaysRoundWithMiterJoin(t *testing.T) {
	// The segments of such a small arc make large angles
	path := new(draw2d.Path)
	path.ArcTo(0, 0, 0.5, 0.5, 0, math.Pi)
	segPath := &SegmentedPath{}
	stroker := NewLineStroker(draw2d.ButtCap, draw2d.MiterJoin, segPath)
	stroker.HalfLineWidth = 20
	Flatten(path, stroker, 1)
	for i := 0; i < len(segPath.Points); i += 2 {
		if d := math.Hypot(segPath.Points[i], segPath.Points[i+1]); d > 20.5+1e-6 {
			t.Errorf("point %d of the outline is at %v from the center, want at most 20.5", i/2, d)
		}
	}
}
