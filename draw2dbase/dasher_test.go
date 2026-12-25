// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 07/02/2026 by draw2d contributors

package draw2dbase

import (
	"math"
	"reflect"
	"testing"
)

// Test related to issue #95: DashVertexConverter state preservation
func TestDashVertexConverter_StatePreservation(t *testing.T) {
	segPath := &SegmentedPath{}
	dash := []float64{5, 5}
	dasher := NewDashConverter(dash, 0, segPath)
	
	dasher.MoveTo(0, 0)
	initialLen := len(segPath.Points)
	
	dasher.LineTo(10, 0)
	afterFirstLen := len(segPath.Points)
	
	dasher.LineTo(20, 0)
	afterSecondLen := len(segPath.Points)
	
	// Second LineTo should add more points
	if afterSecondLen <= afterFirstLen {
		t.Error("Second LineTo should add more points, state may not be preserved")
	}
	if initialLen >= afterFirstLen {
		t.Error("First LineTo should add points")
	}
}

func TestDashVertexConverter_SingleDash(t *testing.T) {
	segPath := &SegmentedPath{}
	dash := []float64{10}
	dasher := NewDashConverter(dash, 0, segPath)
	
	dasher.MoveTo(0, 0)
	dasher.LineTo(50, 0)
	
	// Should produce output
	if len(segPath.Points) == 0 {
		t.Error("Single-element dash array should produce output")
	}
}

func TestDashVertexConverter_DashOffset(t *testing.T) {
	segPath1 := &SegmentedPath{}
	segPath2 := &SegmentedPath{}
	dash := []float64{5, 5}
	
	dasher1 := NewDashConverter(dash, 0, segPath1)
	dasher1.MoveTo(0, 0)
	dasher1.LineTo(50, 0)
	
	dasher2 := NewDashConverter(dash, 2.5, segPath2)
	dasher2.MoveTo(0, 0)
	dasher2.LineTo(50, 0)
	
	// Different offsets should produce different output
	if len(segPath1.Points) == len(segPath2.Points) {
		// Check if points are actually different
		allSame := true
		minLen := len(segPath1.Points)
		if len(segPath2.Points) < minLen {
			minLen = len(segPath2.Points)
		}
		for i := 0; i < minLen; i++ {
			if segPath1.Points[i] != segPath2.Points[i] {
				allSame = false
				break
			}
		}
		if allSame && len(segPath1.Points) > 0 {
			t.Error("Different dash offsets should produce different output")
		}
	}
}

func TestDashVertexConverter_Close(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Close panicked: %v", r)
		}
	}()
	segPath := &SegmentedPath{}
	dash := []float64{5, 5}
	dasher := NewDashConverter(dash, 0, segPath)
	dasher.MoveTo(0, 0)
	dasher.LineTo(10, 10)
	dasher.Close()
}

func TestDashVertexConverter_End(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("End panicked: %v", r)
		}
	}()
	segPath := &SegmentedPath{}
	dash := []float64{5, 5}
	dasher := NewDashConverter(dash, 0, segPath)
	dasher.MoveTo(0, 0)
	dasher.LineTo(10, 10)
	dasher.End()
}

func TestDashVertexConverter_MoveTo(t *testing.T) {
	segPath := &SegmentedPath{}
	dash := []float64{5, 5}
	dasher := NewDashConverter(dash, 0, segPath)
	
	dasher.MoveTo(10, 20)
	// Check that position is set correctly
	if dasher.x != 10 || dasher.y != 20 {
		t.Errorf("MoveTo should set position to (10, 20), got (%f, %f)", dasher.x, dasher.y)
	}
	// Check that distance is reset to dashOffset
	if dasher.distance != dasher.dashOffset {
		t.Error("MoveTo should reset distance to dashOffset")
	}
	// Check that currentDash is reset
	if dasher.currentDash != 0 {
		t.Error("MoveTo should reset currentDash to 0")
	}
}

// dashRecorder records the start and the end of each dash.
type dashRecorder struct {
	dashes [][4]float64
	x, y   float64 // start of the current dash
	closed int
}

func (r *dashRecorder) MoveTo(x, y float64) { r.x, r.y = x, y }
func (r *dashRecorder) LineTo(x, y float64) {
	if x == r.x && y == r.y {
		return
	}
	if n := len(r.dashes); n > 0 && r.dashes[n-1][0] == r.x && r.dashes[n-1][1] == r.y {
		r.dashes = r.dashes[:n-1]
	}
	r.dashes = append(r.dashes, [4]float64{r.x, r.y, x, y})
}
func (r *dashRecorder) LineJoin() {}
func (r *dashRecorder) Close()    { r.closed++ }
func (r *dashRecorder) End()      {}

// Test related to issue #95: lines that are shorter than a dash, as in a flattened curve
func TestDashVertexConverter_ShortLines(t *testing.T) {
	tests := []struct {
		name   string
		offset float64
		want   [][4]float64
	}{
		{"no offset", 0, [][4]float64{{0, 0, 10, 0}, {15, 0, 25, 0}}},
		{"offset", 2, [][4]float64{{0, 0, 8, 0}, {13, 0, 23, 0}, {28, 0, 29, 0}}},
		{"negative offset in the gap", -2, [][4]float64{{2, 0, 12, 0}, {17, 0, 27, 0}}},
		{"negative offset in the dash", -22, [][4]float64{{0, 0, 2, 0}, {7, 0, 17, 0}, {22, 0, 29, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, step := range []float64{1, 3, 7, 12, 29} {
				r := &dashRecorder{}
				dasher := NewDashConverter([]float64{10, 5}, tt.offset, r)
				dasher.MoveTo(0, 0)
				dasher.LineTo(0, 0)
				for x := step; x < 29; x += step {
					dasher.LineTo(x, 0)
				}
				dasher.LineTo(29, 0)
				dasher.End()

				if !reflect.DeepEqual(r.dashes, tt.want) {
					t.Errorf("lines of length %v: dashes = %v, want %v", step, r.dashes, tt.want)
				}
			}
		})
	}
}

func TestDashVertexConverter_CloseOnlyWithoutDashes(t *testing.T) {
	tests := []struct {
		name string
		dash []float64
		want int
	}{
		{"path shorter than the first dash", []float64{50, 5}, 1},
		{"path split into dashes", []float64{15, 5}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &dashRecorder{}
			dasher := NewDashConverter(tt.dash, 0, r)
			dasher.MoveTo(0, 20)
			dasher.LineTo(100, 20) // an earlier subpath with dashes
			dasher.MoveTo(0, 0)
			dasher.LineTo(10, 0)
			dasher.LineTo(10, 10)
			dasher.LineTo(0, 10)
			dasher.LineTo(0, 0)
			dasher.Close()
			dasher.End()

			if r.closed != tt.want {
				t.Errorf("Close was passed on %d times, want %d", r.closed, tt.want)
			}
		})
	}
}

// An offset is reduced to one length of the pattern. Following it dash by dash
// takes too long when it is huge, and never ends when it is infinite.
func TestDashVertexConverter_ExtremeOffsets(t *testing.T) {
	noOffset := [][4]float64{{0, 0, 10, 0}, {15, 0, 25, 0}}
	tests := []struct {
		name   string
		offset float64
		want   [][4]float64
	}{
		{"huge", 15e17, noOffset},
		{"huge negative", -15e17, noOffset},
		{"huge, in the dash", 15*(1<<48) + 2, [][4]float64{{0, 0, 8, 0}, {13, 0, 23, 0}, {28, 0, 29, 0}}},
		{"huge negative, in the gap", -15*(1<<48) - 2, [][4]float64{{2, 0, 12, 0}, {17, 0, 27, 0}}},
		{"infinite", math.Inf(1), noOffset},
		{"negative infinite", math.Inf(-1), noOffset},
		{"not a number", math.NaN(), noOffset},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &dashRecorder{}
			dasher := NewDashConverter([]float64{10, 5}, tt.offset, r)
			dasher.MoveTo(0, 0)
			dasher.LineTo(29, 0)
			dasher.End()

			if !reflect.DeepEqual(r.dashes, tt.want) {
				t.Errorf("dashes = %v, want %v", r.dashes, tt.want)
			}
		})
	}
}

// A pattern without length would never reach the end of the line.
func TestDashVertexConverter_PatternWithoutLength(t *testing.T) {
	for _, dash := range [][]float64{{}, {0}, {0, 0}} {
		for _, offset := range []float64{0, 3, -3, math.Inf(-1)} {
			r := &dashRecorder{}
			dasher := NewDashConverter(dash, offset, r)
			dasher.MoveTo(0, 0)
			dasher.LineTo(10, 0)
			dasher.LineTo(10, 10)
			dasher.Close()
			dasher.End()

			// dashRecorder does not follow a solid line past a corner
			want := [][4]float64{{0, 0, 10, 10}}
			if !reflect.DeepEqual(r.dashes, want) || r.closed != 1 {
				t.Errorf("dash %v, offset %v: dashes = %v, closed %d times, want a solid closed line", dash, offset, r.dashes, r.closed)
			}
		}
	}
}
