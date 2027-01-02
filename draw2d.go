// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 13/12/2010 by Laurent Le Goff

// Package draw2d is a 2D vector graphics library. The same drawing code can
// produce images, pdf documents, svg files or OpenGL graphics.
//
// # Features
//
// Operations in draw2d include stroking and filling lines, arcs and Bézier
// curves, with line caps, line joins and dashes, drawing images and text
// rendering with truetype fonts. All drawing operations can be transformed
// by affine transformations (scale, rotation, translation).
//
// Package draw2d follows the conventions of the [HTML Canvas 2D Context] for
// coordinate system, angles, etc.
//
// # Backends
//
// Package draw2d defines the [GraphicContext] interface. Each backend has its
// own package, which provides a graphic context:
//
//   - [github.com/llgcode/draw2d/draw2dimg] draws on images
//   - [github.com/llgcode/draw2d/draw2dpdf] draws on pdf documents
//   - [github.com/llgcode/draw2d/draw2dsvg] draws on svg files
//   - [github.com/llgcode/draw2d/draw2dgl] draws with OpenGL 2.1 and its
//     fixed-function pipeline
//   - [github.com/llgcode/draw2d/draw2dgles2] draws with shaders, on
//     OpenGL 3.2 or OpenGL ES 2.0
//
// The images, pdf and svg backends are written in pure Go. The OpenGL
// backends need cgo.
//
// Package [github.com/llgcode/draw2d/draw2dkit] adds helpers to draw
// rectangles, rounded rectangles, circles and ellipses with any of them.
//
// # Installation
//
// To add draw2d to your module, or to update it, run:
//
//	go get github.com/llgcode/draw2d@latest
//
// Then run "go mod tidy" each time you import another package of draw2d, to
// add what it depends on.
//
// # Quick Start
//
// The following program draws a simple shape and saves it to an image file:
//
//	package main
//
//	import (
//		"image"
//		"image/color"
//		"log"
//
//		"github.com/llgcode/draw2d"
//		"github.com/llgcode/draw2d/draw2dimg"
//	)
//
//	// draw works with the graphic context of any backend
//	func draw(gc draw2d.GraphicContext) {
//		// Set some properties
//		gc.SetFillColor(color.RGBA{0x44, 0xff, 0x44, 0xff})
//		gc.SetStrokeColor(color.RGBA{0x44, 0x44, 0x44, 0xff})
//		gc.SetLineWidth(5)
//
//		// Draw a closed shape
//		gc.BeginPath()    // Start a new path
//		gc.MoveTo(10, 10) // Move to the first point of the path
//		gc.LineTo(100, 50)
//		gc.QuadCurveTo(100, 10, 10, 10)
//		gc.Close()
//		gc.FillStroke()
//	}
//
//	func main() {
//		// Initialize the graphic context on an RGBA image
//		dest := image.NewRGBA(image.Rect(0, 0, 297, 210))
//		draw(draw2dimg.NewGraphicContext(dest))
//
//		// Save to file
//		if err := draw2dimg.SaveToPngFile("hello.png", dest); err != nil {
//			log.Fatal(err)
//		}
//	}
//
// There are more examples in the [samples] folder.
//
// # Text
//
// Fonts are loaded from the folder given to [SetFontFolder]. The name of the
// font file is made from the [FontData] by [FontFileName], unless
// [SetFontNamer] sets another function. The pdf backend also needs a .json and
// a .z file for each font, made by the makefont command of gofpdf.
//
// # Acknowledgments
//
// Laurent Le Goff wrote this library, inspired by Postscript and the HTML5
// canvas. He implemented the image and OpenGL backends with the [freetype-go]
// package. He also created a pure Go [Postscript interpreter], which can read
// Postscript files and draw them to a draw2d graphic context. Stani Michiels
// implemented the pdf backend with the [gofpdf] package. Drahoslav Bednář
// implemented the svg backend.
//
// draw2d is released under the BSD license.
//
// [HTML Canvas 2D Context]: https://html.spec.whatwg.org/multipage/canvas.html
// [samples]: https://github.com/llgcode/draw2d/tree/master/samples
// [freetype-go]: https://github.com/golang/freetype
// [Postscript interpreter]: https://github.com/llgcode/ps
// [gofpdf]: https://github.com/jung-kurt/gofpdf
package draw2d

import "image/color"

// FillRule defines the type for fill rules
type FillRule int

const (
	// FillRuleEvenOdd determines the "insideness" of a point in the shape
	// by drawing a ray from that point to infinity in any direction
	// and counting the number of path segments from the given shape that the ray crosses.
	// If this number is odd, the point is inside; if even, the point is outside.
	FillRuleEvenOdd FillRule = iota
	// FillRuleWinding determines the "insideness" of a point in the shape
	// by drawing a ray from that point to infinity in any direction
	// and then examining the places where a segment of the shape crosses the ray.
	// Starting with a count of zero, add one each time a path segment crosses
	// the ray from left to right and subtract one each time
	// a path segment crosses the ray from right to left. After counting the crossings,
	// if the result is zero then the point is outside the path. Otherwise, it is inside.
	FillRuleWinding
)

// LineCap is the style of line extremities
type LineCap int

const (
	// RoundCap defines a rounded shape at the end of the line
	RoundCap LineCap = iota
	// ButtCap defines a squared shape exactly at the end of the line
	ButtCap
	// SquareCap defines a squared shape at the end of the line
	SquareCap
)

func (cap LineCap) String() string {
	return map[LineCap]string{
		RoundCap:  "round",
		ButtCap:   "cap",
		SquareCap: "square",
	}[cap]
}

// LineJoin is the style of segments joint
type LineJoin int

const (
	// BevelJoin represents cut segments joint
	BevelJoin LineJoin = iota
	// RoundJoin represents rounded segments joint
	RoundJoin
	// MiterJoin represents peaker segments joint
	MiterJoin
)

func (join LineJoin) String() string {
	return map[LineJoin]string{
		RoundJoin: "round",
		BevelJoin: "bevel",
		MiterJoin: "miter",
	}[join]
}

// StrokeStyle keeps stroke style attributes
// that is used by the Stroke method of a Drawer
type StrokeStyle struct {
	// Color defines the color of stroke
	Color color.Color
	// Line width
	Width float64
	// Line cap style rounded, butt or square
	LineCap LineCap
	// Line join style bevel, round or miter
	LineJoin LineJoin
	// offset of the first dash
	DashOffset float64
	// array represented dash length pair values are plain dash and impair are space between dash
	// if empty display plain line
	Dash []float64
}

// SolidFillStyle define style attributes for a solid fill style
type SolidFillStyle struct {
	// Color defines the line color
	Color color.Color
	// FillRule defines the file rule to used
	FillRule FillRule
}

// Valign Vertical Alignment of the text
type Valign int

const (
	// ValignTop top align text
	ValignTop Valign = iota
	// ValignCenter centered text
	ValignCenter
	// ValignBottom bottom aligned text
	ValignBottom
	// ValignBaseline align text with the baseline of the font
	ValignBaseline
)

// Halign Horizontal Alignment of the text
type Halign int

const (
	// HalignLeft Horizontally align to left
	HalignLeft = iota
	// HalignCenter Horizontally align to center
	HalignCenter
	// HalignRight Horizontally align to right
	HalignRight
)

// TextStyle describe text property
type TextStyle struct {
	// Color defines the color of text
	Color color.Color
	// Size font size
	Size float64
	// The font to use
	Font FontData
	// Horizontal Alignment of the text
	Halign Halign
	// Vertical Alignment of the text
	Valign Valign
}

// ScalingPolicy is a constant to define how to scale an image
type ScalingPolicy int

const (
	// ScalingNone no scaling applied
	ScalingNone ScalingPolicy = iota
	// ScalingStretch the image is stretched so that its width and height are exactly the given width and height
	ScalingStretch
	// ScalingWidth the image is scaled so that its width is exactly the given width
	ScalingWidth
	// ScalingHeight the image is scaled so that its height is exactly the given height
	ScalingHeight
	// ScalingFit the image is scaled to the largest scale that allow the image to fit within a rectangle width x height
	ScalingFit
	// ScalingSameArea the image is scaled so that its area is exactly the area of the given rectangle width x height
	ScalingSameArea
	// ScalingFill the image is scaled to the smallest scale that allow the image to fully cover a rectangle width x height
	ScalingFill
)

// ImageScaling style attributes used to display the image
type ImageScaling struct {
	// Horizontal Alignment of the image
	Halign Halign
	// Vertical Alignment of the image
	Valign Valign
	// Width Height used by scaling policy
	Width, Height float64
	// ScalingPolicy defines the scaling policy to applied to the image
	ScalingPolicy ScalingPolicy
}
