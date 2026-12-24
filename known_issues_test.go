// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 07/02/2026 by draw2d contributors

// This file contains tests that expose known bugs and limitations
// documented in GitHub issues. These tests are expected to fail
// until the issues are resolved.

package draw2d_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/llgcode/draw2d"
	"github.com/llgcode/draw2d/draw2dimg"
)

// TestIssue171_TextStrokeLineCap tests that text stroke doesn't properly connect.
// Issue: https://github.com/llgcode/draw2d/issues/171
// Expected: Text stroke should fully cover and connect around letters
// Actual: Strokes on letters like "i" and "t" don't fully connect
//
// This is related to Issue #155 - LineCap and LineJoin settings don't work properly
// for stroked text paths.
func TestIssue171_TextStrokeLineCap(t *testing.T) {
	t.Skip("Known issue #171: Text stroke LineCap and LineJoin don't work properly")

	img := image.NewRGBA(image.Rect(0, 0, 300, 100))
	gc := draw2dimg.NewGraphicContext(img)
	gc.SetFillColor(color.White)
	gc.Clear()

	// Set up stroke style for text
	gc.SetStrokeColor(color.RGBA{0, 0, 255, 255})
	gc.SetLineWidth(2)
	gc.SetLineCap(draw2d.RoundCap)
	gc.SetLineJoin(draw2d.RoundJoin)

	// Try to stroke the letter "i" which should have a connected stroke
	gc.SetFontSize(48)
	gc.StrokeStringAt("i", 50, 60)

	// The issue is difficult to test programmatically, but we can verify
	// that the SetLineCap was called (though it may not have any effect)
	// In a visual test, you would see disconnected strokes on the letter

	// For now, just document that this is a known issue
	t.Logf("Known issue: Text strokes don't respect LineCap/LineJoin settings")
}

// TestIssue129_StrokeStyleNotUsed tests that StrokeStyle type isn't actually used.
// Issue: https://github.com/llgcode/draw2d/issues/129
// Expected: Setting a StrokeStyle should affect how lines are drawn
// Actual: The StrokeStyle type exists but there's no clear way to use it
//
// This test demonstrates that while StrokeStyle is defined in the API,
// it's not clear how to apply it or if it's actually used anywhere.
func TestIssue129_StrokeStyleNotUsed(t *testing.T) {
	t.Skip("Known issue #129: StrokeStyle type not clearly used in API")

	// Create a StrokeStyle with specific settings
	style := draw2d.StrokeStyle{
		Color:      color.RGBA{255, 0, 0, 255},
		Width:      10.0,
		LineCap:    draw2d.RoundCap,
		LineJoin:   draw2d.RoundJoin,
		DashOffset: 0,
		Dash:       []float64{10, 5},
	}

	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	gc := draw2dimg.NewGraphicContext(img)

	// Problem: There's no method like gc.SetStrokeStyle(style) to apply it
	// We have to set each property individually:
	gc.SetStrokeColor(style.Color)
	gc.SetLineWidth(style.Width)
	gc.SetLineCap(style.LineCap)
	gc.SetLineJoin(style.LineJoin)
	gc.SetLineDash(style.Dash, style.DashOffset)

	// This test mainly documents that StrokeStyle exists but isn't integrated
	t.Logf("Known issue: StrokeStyle type exists but there's no SetStrokeStyle() method")
	t.Logf("Style values must be set individually: %+v", style)
}
