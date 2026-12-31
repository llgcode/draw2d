// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 31/12/2026 by draw2d contributors

package draw2dimg

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/golang/freetype/truetype"
	"github.com/llgcode/draw2d"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// Test related to issue #93: SetFont had no effect
func TestSetFont(t *testing.T) {
	regular, mono := parseFont(t, goregular.TTF), parseFont(t, gomono.TTF)
	cache := draw2d.NewFolderFontCache(t.TempDir())
	regularData, monoData := draw2d.FontData{Name: "regular"}, draw2d.FontData{Name: "mono"}
	cache.Store(regularData, regular)
	cache.Store(monoData, mono)

	useFont := func(font *truetype.Font) func(gc *GraphicContext) {
		return func(gc *GraphicContext) { gc.SetFont(font) }
	}
	useData := func(fontData draw2d.FontData) func(gc *GraphicContext) {
		return func(gc *GraphicContext) { gc.SetFontData(fontData) }
	}

	// The same text is drawn with one font after the other by the same context,
	// so this also checks that they don't share their glyphs.
	draw := func(use ...func(gc *GraphicContext)) ([]byte, []float64) {
		img := image.NewRGBA(image.Rect(0, 0, 200, 240))
		gc := NewGraphicContext(img)
		gc.FontCache = cache
		gc.SetFontSize(20)
		gc.SetFillColor(color.Black)
		gc.SetStrokeColor(color.Black)
		var sizes []float64
		for i, use := range use {
			use(gc)
			y := float64(i * 80)
			left, top, right, bottom := gc.GetStringBounds("Hill")
			sizes = append(sizes, left, top, right, bottom,
				gc.FillStringAt("Hill", 10, y+30),
				gc.StrokeStringAt("Hill", 10, y+60),
				gc.CreateStringPath("Hill", 100, y+30))
			gc.Fill()
		}
		return img.Pix, sizes
	}

	want, wantSizes := draw(useData(regularData), useData(monoData), useData(regularData))
	got, gotSizes := draw(useFont(regular), useFont(mono), useData(regularData))
	for i := range wantSizes {
		if gotSizes[i] != wantSizes[i] {
			t.Errorf("sizes with SetFont = %v, want %v", gotSizes, wantSizes)
			break
		}
	}
	if !bytes.Equal(got, want) {
		t.Error("SetFont and SetFontData should draw the same text")
	}
}

func parseFont(t *testing.T, ttf []byte) *truetype.Font {
	t.Helper()
	font, err := truetype.Parse(ttf)
	if err != nil {
		t.Fatal(err)
	}
	return font
}
