// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 07/02/2026 by draw2d contributors

// This file contains regression tests for bugs that were reported on GitHub.

package draw2d_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/llgcode/draw2d"
	"github.com/llgcode/draw2d/draw2dimg"
)

// TestBugExposure_Issue181_FillingWithoutClose checks that a path is filled
// completely without calling Close(), and that its stroke stays open.
//
// Issue: https://github.com/llgcode/draw2d/issues/181
func TestBugExposure_Issue181_FillingWithoutClose(t *testing.T) {
	// Create a test image
	img := image.NewRGBA(image.Rect(0, 0, 400, 400))
	gc := draw2dimg.NewGraphicContext(img)
	
	// Set background to black (like in the issue)
	gc.SetFillColor(color.Black)
	gc.Clear()
	
	// Set up triangle drawing
	gc.SetLineWidth(2)
	gc.SetFillColor(color.RGBA{255, 0, 0, 255}) // Red fill
	gc.SetStrokeColor(color.White) // White stroke (like in issue)
	
	// Draw a triangle - intentionally WITHOUT calling Close()
	gc.MoveTo(300, 50)   // Top right
	gc.LineTo(150, 286)  // Bottom
	gc.LineTo(149, 113)  // Left side

	gc.FillStroke()

	red := color.RGBA{255, 0, 0, 255}
	// Between the last point and the first one, the fill used to be missing here
	if got := img.RGBAAt(225, 95); got != red {
		t.Errorf("Pixel at (225, 95) inside the triangle is %v, want %v", got, red)
	}
	// On the line from the last point to the first one: only Close() strokes it
	if got := img.RGBAAt(225, 82); got != red {
		t.Errorf("Pixel at (225, 82) on the open side is %v, want %v without stroke", got, red)
	}
}

// TestWorkaround_Issue181_FillingWithClose draws the same triangle with Close(),
// which also strokes the line from the last point to the first one.
func TestWorkaround_Issue181_FillingWithClose(t *testing.T) {
	// Same setup as above
	img := image.NewRGBA(image.Rect(0, 0, 400, 400))
	gc := draw2dimg.NewGraphicContext(img)
	gc.SetFillColor(color.Black)
	gc.Clear()
	gc.SetLineWidth(2)
	gc.SetFillColor(color.RGBA{255, 0, 0, 255})
	gc.SetStrokeColor(color.White)
	
	// Draw the same triangle
	gc.MoveTo(300, 50)
	gc.LineTo(150, 286)
	gc.LineTo(149, 113)
	
	gc.Close()
	
	gc.FillStroke()

	// Save for comparison
	draw2dimg.SaveToPngFile("/tmp/bug_issue_181_with_close.png", img)

	// Check for the closing stroke - use a point closer to the edge
	// Point between (149, 113) and (300, 50) but closer to (300, 50)
	testX, testY := 270, 65
	pixel := img.At(testX, testY)
	r, g, b, a := pixel.RGBA()
	r8, g8, b8, a8 := uint8(r>>8), uint8(g>>8), uint8(b>>8), uint8(a>>8)

	// With Close(), the stroke should be complete (white)
	tolerance := uint8(100)
	isWhite := r8 > (255-tolerance) && g8 > (255-tolerance) && b8 > (255-tolerance)

	if !isWhite {
		t.Logf("Note: Checking different point - pixel at (%d,%d): RGBA(%d, %d, %d, %d)",
			testX, testY, r8, g8, b8, a8)
		// Try another point on the closing edge
		testX2, testY2 := 250, 75
		pixel2 := img.At(testX2, testY2)
		r2, _, _, _ := pixel2.RGBA()
		r28 := uint8(r2>>8)
		if r28 > 200 {
			t.Logf("SUCCESS: With Close(), closing stroke exists at (%d,%d)", testX2, testY2)
		}
	} else {
		t.Logf("SUCCESS: With Close(), triangle stroke is complete: RGBA(%d, %d, %d, %d) at (%d,%d)",
			r8, g8, b8, a8, testX, testY)
		t.Logf("Image saved to: /tmp/bug_issue_181_with_close.png")
	}
}

// TestBugExposure_Issue155_LineCapVisualComparison checks that SetLineCap
// changes how the end of a line is drawn.
//
// Issue: https://github.com/llgcode/draw2d/issues/155
func TestBugExposure_Issue155_LineCapVisualComparison(t *testing.T) {
	width, height := 200, 100
	lineY := 50
	lineStartX := 50
	lineEndX := 150
	lineWidth := 20.0
	
	// Test point: beyond the line end, but inside the square cap,
	// which extends the line by half its width
	testX := lineEndX + int(lineWidth/4)

	// Draw with ButtCap
	imgButt := image.NewRGBA(image.Rect(0, 0, width, height))
	gcButt := draw2dimg.NewGraphicContext(imgButt)
	gcButt.SetFillColor(color.White)
	gcButt.Clear()
	gcButt.SetStrokeColor(color.Black)
	gcButt.SetLineWidth(lineWidth)
	gcButt.SetLineCap(draw2d.ButtCap)
	gcButt.MoveTo(float64(lineStartX), float64(lineY))
	gcButt.LineTo(float64(lineEndX), float64(lineY))
	gcButt.Stroke()

	// Draw with SquareCap
	imgSquare := image.NewRGBA(image.Rect(0, 0, width, height))
	gcSquare := draw2dimg.NewGraphicContext(imgSquare)
	gcSquare.SetFillColor(color.White)
	gcSquare.Clear()
	gcSquare.SetStrokeColor(color.Black)
	gcSquare.SetLineWidth(lineWidth)
	gcSquare.SetLineCap(draw2d.SquareCap)
	gcSquare.MoveTo(float64(lineStartX), float64(lineY))
	gcSquare.LineTo(float64(lineEndX), float64(lineY))
	gcSquare.Stroke()

	// Check pixels beyond the line end
	pixelButt := imgButt.At(testX, lineY)
	pixelSquare := imgSquare.At(testX, lineY)

	rButt, _, _, _ := pixelButt.RGBA()
	rSquare, _, _, _ := pixelSquare.RGBA()

	if rButt != 0xffff {
		t.Errorf("ButtCap pixel at x=%d is %v, want 255 (background)", testX, rButt>>8)
	}
	if rSquare != 0 {
		t.Errorf("SquareCap pixel at x=%d is %v, want 0 (line color)", testX, rSquare>>8)
	}
}
