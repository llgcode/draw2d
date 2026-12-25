// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 11/02/2026 by Copilot

package draw2dgles2

import (
	"image"
	"image/color"
	"log"
	"math"

	"github.com/golang/freetype/truetype"
	"github.com/llgcode/draw2d"
	"github.com/llgcode/draw2d/draw2dbase"
	"github.com/llgcode/draw2d/draw2dgles2/internal/tessellate"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// GraphicContext implements the draw2d.GraphicContext interface using OpenGL ES 2
type GraphicContext struct {
	*draw2dbase.StackGraphicContext
	renderer   *renderer
	FontCache  draw2d.FontCache
	glyphCache draw2dbase.GlyphCache
	glyphBuf   *truetype.GlyphBuf
	DPI        int
}

// NewGraphicContext creates a GraphicContext that draws in the current OpenGL context.
// Init must have been called.
// The point (width, height) is the bottom right corner of the viewport.
func NewGraphicContext(width, height int) (*GraphicContext, error) {
	renderer, err := newRenderer(width, height)
	if err != nil {
		return nil, err
	}
	return &GraphicContext{
		StackGraphicContext: draw2dbase.NewStackGraphicContext(),
		renderer:            renderer,
		FontCache:           draw2d.GetGlobalFontCache(),
		glyphCache:          draw2dbase.NewGlyphCache(),
		glyphBuf:            &truetype.GlyphBuf{},
		DPI:                 92,
	}, nil
}

// Flush sends what was drawn to OpenGL. Call it at the end of each frame.
func (gc *GraphicContext) Flush() {
	gc.renderer.flush()
}

// Destroy releases the OpenGL resources
func (gc *GraphicContext) Destroy() {
	gc.renderer.destroy()
}

// Clear fills the canvas with the current fill color, as draw2dimg does
func (gc *GraphicContext) Clear() {
	gc.ClearRect(0, 0, gc.renderer.width, gc.renderer.height)
}

// ClearRect fills the rectangle with the current fill color, as draw2dimg does
func (gc *GraphicContext) ClearRect(x1, y1, x2, y2 int) {
	gc.renderer.clearRect(image.Rect(x1, y1, x2, y2), gc.Current.FillColor)
}

// DrawImage draws the image with the current transformation. The image is sent to
// OpenGL at each call.
func (gc *GraphicContext) DrawImage(img image.Image) {
	if err := gc.renderer.drawImage(img, gc.Current.Tr); err != nil {
		log.Println("draw2dgles2: DrawImage:", err)
	}
}

// Stroke strokes the paths with the color specified by SetStrokeColor
func (gc *GraphicContext) Stroke(paths ...*draw2d.Path) {
	paths = append(paths, gc.Current.Path)
	stroke := &contourBuilder{}
	gc.flatten(paths, gc.liner(stroke))
	gc.paint(stroke, true, gc.Current.StrokeColor)
	gc.Current.Path.Clear()
}

// Fill fills the paths with the color specified by SetFillColor
func (gc *GraphicContext) Fill(paths ...*draw2d.Path) {
	paths = append(paths, gc.Current.Path)
	fill := &contourBuilder{}
	gc.flatten(paths, draw2dbase.Transformer{Tr: gc.Current.Tr, Flattener: fill})
	gc.paint(fill, gc.Current.FillRule == draw2d.FillRuleWinding, gc.Current.FillColor)
	gc.Current.Path.Clear()
}

// FillStroke first fills the paths and then strokes them
func (gc *GraphicContext) FillStroke(paths ...*draw2d.Path) {
	paths = append(paths, gc.Current.Path)
	fill, stroke := &contourBuilder{}, &contourBuilder{}
	gc.flatten(paths, draw2dbase.DemuxFlattener{Flatteners: []draw2dbase.Flattener{
		draw2dbase.Transformer{Tr: gc.Current.Tr, Flattener: fill},
		gc.liner(stroke),
	}})
	gc.paint(fill, gc.Current.FillRule == draw2d.FillRuleWinding, gc.Current.FillColor)
	gc.paint(stroke, true, gc.Current.StrokeColor)
	gc.Current.Path.Clear()
}

func (gc *GraphicContext) flatten(paths []*draw2d.Path, flattener draw2dbase.Flattener) {
	for _, p := range paths {
		draw2dbase.Flatten(p, flattener, gc.Current.Tr.GetScale())
	}
}

// liner returns a flattener that sends the outline of the line to stroke
func (gc *GraphicContext) liner(stroke *contourBuilder) draw2dbase.Flattener {
	stroker := draw2dbase.NewLineStroker(gc.Current.Cap, gc.Current.Join, draw2dbase.Transformer{Tr: gc.Current.Tr, Flattener: stroke})
	stroker.HalfLineWidth = gc.Current.LineWidth / 2
	if len(gc.Current.Dash) > 0 {
		return draw2dbase.NewDashConverter(gc.Current.Dash, gc.Current.DashOffset, stroker)
	}
	return stroker
}

func (gc *GraphicContext) paint(area *contourBuilder, nonZero bool, c color.Color) {
	gc.renderer.addTrapezoids(tessellate.Tessellate(area.contours, nonZero), c)
}

// contourBuilder is a draw2dbase.Flattener that collects the contours of an area.
// The tessellation closes them.
type contourBuilder struct {
	contours [][]tessellate.Point
}

func (b *contourBuilder) MoveTo(x, y float64) {
	b.contours = append(b.contours, []tessellate.Point{{X: x, Y: y}})
}

func (b *contourBuilder) LineTo(x, y float64) {
	if len(b.contours) == 0 {
		b.MoveTo(x, y)
		return
	}
	last := &b.contours[len(b.contours)-1]
	*last = append(*last, tessellate.Point{X: x, Y: y})
}

func (b *contourBuilder) LineJoin() {}
func (b *contourBuilder) Close()    {}
func (b *contourBuilder) End()      {}

func (gc *GraphicContext) loadCurrentFont() (*truetype.Font, error) {
	font, err := gc.FontCache.Load(gc.Current.FontData)
	if err != nil {
		font, err = gc.FontCache.Load(draw2dbase.DefaultFontData)
	}
	if font != nil {
		gc.SetFont(font)
		gc.SetFontSize(gc.Current.FontSize)
	}
	return font, err
}

func (gc *GraphicContext) SetFont(font *truetype.Font) {
	gc.Current.Font = font
}

func (gc *GraphicContext) SetFontSize(fontSize float64) {
	gc.Current.FontSize = fontSize
	gc.recalc()
}

func (gc *GraphicContext) SetDPI(dpi int) {
	gc.DPI = dpi
	gc.recalc()
}

func (gc *GraphicContext) GetDPI() int {
	return gc.DPI
}

func (gc *GraphicContext) recalc() {
	gc.Current.Scale = gc.Current.FontSize * float64(gc.DPI) * (64.0 / 72.0)
}

// FillString draws filled text
func (gc *GraphicContext) FillString(text string) float64 {
	return gc.FillStringAt(text, 0, 0)
}

// FillStringAt draws filled text at a specific position
func (gc *GraphicContext) FillStringAt(text string, x, y float64) float64 {
	_, err := gc.loadCurrentFont()
	if err != nil {
		log.Println(err)
		return 0.0
	}

	startx := x
	prev, hasPrev := truetype.Index(0), false
	fontName := gc.GetFontName()

	f := gc.Current.Font
	for _, r := range text {
		index := f.Index(r)
		if hasPrev {
			x += fUnitsToFloat64(f.Kern(fixed.Int26_6(gc.Current.Scale), prev, index))
		}
		glyph := gc.glyphCache.Fetch(gc, fontName, r)

		x += glyph.Fill(gc, x, y)

		prev, hasPrev = index, true
	}
	return x - startx
}

// StrokeString draws stroked text
func (gc *GraphicContext) StrokeString(text string) float64 {
	return gc.StrokeStringAt(text, 0, 0)
}

// StrokeStringAt draws stroked text at a specific position
func (gc *GraphicContext) StrokeStringAt(text string, x, y float64) float64 {
	_, err := gc.loadCurrentFont()
	if err != nil {
		log.Println(err)
		return 0.0
	}

	startx := x
	prev, hasPrev := truetype.Index(0), false
	fontName := gc.GetFontName()

	f := gc.Current.Font
	for _, r := range text {
		index := f.Index(r)
		if hasPrev {
			x += fUnitsToFloat64(f.Kern(fixed.Int26_6(gc.Current.Scale), prev, index))
		}
		glyph := gc.glyphCache.Fetch(gc, fontName, r)
		x += glyph.Stroke(gc, x, y)
		prev, hasPrev = index, true
	}
	return x - startx
}

// GetStringBounds returns string bounding box
func (gc *GraphicContext) GetStringBounds(s string) (left, top, right, bottom float64) {
	f, err := gc.loadCurrentFont()
	if err != nil {
		log.Println(err)
		return 0, 0, 0, 0
	}

	top, left, bottom, right = 10e6, 10e6, -10e6, -10e6
	cursor := 0.0
	prev, hasPrev := truetype.Index(0), false
	for _, rune := range s {
		index := f.Index(rune)
		if hasPrev {
			cursor += fUnitsToFloat64(f.Kern(fixed.Int26_6(gc.Current.Scale), prev, index))
		}
		if err := gc.glyphBuf.Load(gc.Current.Font, fixed.Int26_6(gc.Current.Scale), index, font.HintingNone); err != nil {
			log.Println(err)
			return 0, 0, 0, 0
		}
		e0 := 0
		for _, e1 := range gc.glyphBuf.Ends {
			ps := gc.glyphBuf.Points[e0:e1]
			for _, p := range ps {
				x, y := pointToF64Point(p)
				top = math.Min(top, y)
				bottom = math.Max(bottom, y)
				left = math.Min(left, x+cursor)
				right = math.Max(right, x+cursor)
			}
			e0 = e1
		}
		cursor += fUnitsToFloat64(f.HMetric(fixed.Int26_6(gc.Current.Scale), index).AdvanceWidth)
		prev, hasPrev = index, true
	}
	return left, top, right, bottom
}

// CreateStringPath creates a path from string
func (gc *GraphicContext) CreateStringPath(s string, x, y float64) float64 {
	f, err := gc.loadCurrentFont()
	if err != nil {
		log.Println(err)
		return 0.0
	}
	startx := x
	prev, hasPrev := truetype.Index(0), false
	for _, rune := range s {
		index := f.Index(rune)
		if hasPrev {
			x += fUnitsToFloat64(f.Kern(fixed.Int26_6(gc.Current.Scale), prev, index))
		}
		err := gc.drawGlyph(index, x, y)
		if err != nil {
			log.Println(err)
			return startx - x
		}
		x += fUnitsToFloat64(f.HMetric(fixed.Int26_6(gc.Current.Scale), index).AdvanceWidth)
		prev, hasPrev = index, true
	}
	return x - startx
}

func (gc *GraphicContext) drawGlyph(glyph truetype.Index, dx, dy float64) error {
	if err := gc.glyphBuf.Load(gc.Current.Font, fixed.Int26_6(gc.Current.Scale), glyph, font.HintingNone); err != nil {
		return err
	}
	e0 := 0
	for _, e1 := range gc.glyphBuf.Ends {
		drawContour(gc, gc.glyphBuf.Points[e0:e1], dx, dy)
		e0 = e1
	}
	return nil
}

func pointToF64Point(p truetype.Point) (x, y float64) {
	return fUnitsToFloat64(p.X), -fUnitsToFloat64(p.Y)
}

func drawContour(path draw2d.PathBuilder, ps []truetype.Point, dx, dy float64) {
	if len(ps) == 0 {
		return
	}
	startX, startY := pointToF64Point(ps[0])
	var others []truetype.Point
	if ps[0].Flags&0x01 != 0 {
		others = ps[1:]
	} else {
		lastX, lastY := pointToF64Point(ps[len(ps)-1])
		if ps[len(ps)-1].Flags&0x01 != 0 {
			startX, startY = lastX, lastY
			others = ps[:len(ps)-1]
		} else {
			startX = (startX + lastX) / 2
			startY = (startY + lastY) / 2
			others = ps
		}
	}
	path.MoveTo(startX+dx, startY+dy)
	q0X, q0Y, on0 := startX, startY, true
	for _, p := range others {
		qX, qY := pointToF64Point(p)
		on := p.Flags&0x01 != 0
		if on {
			if on0 {
				path.LineTo(qX+dx, qY+dy)
			} else {
				path.QuadCurveTo(q0X+dx, q0Y+dy, qX+dx, qY+dy)
			}
		} else {
			if on0 {
				// No-op.
			} else {
				midX := (q0X + qX) / 2
				midY := (q0Y + qY) / 2
				path.QuadCurveTo(q0X+dx, q0Y+dy, midX+dx, midY+dy)
			}
		}
		q0X, q0Y, on0 = qX, qY, on
	}
	// Close the curve.
	if on0 {
		path.LineTo(startX+dx, startY+dy)
	} else {
		path.QuadCurveTo(q0X+dx, q0Y+dy, startX+dx, startY+dy)
	}
}

func fUnitsToFloat64(x fixed.Int26_6) float64 {
	scaled := x << 2
	return float64(scaled/256) + float64(scaled%256)/256.0
}

// Make sure the interface is satisfied at compile time
var _ draw2d.GraphicContext = (*GraphicContext)(nil)
