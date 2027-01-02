// Copyright 2015 The draw2d Authors. All rights reserved.
// created: 31/12/2026 by draw2d contributors

package draw2dsvg

import (
	"testing"

	"github.com/golang/freetype/truetype"
	"github.com/llgcode/draw2d"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// Test related to issue #93: SetFont had no effect
func TestSetFont(t *testing.T) {
	tests := []struct {
		name  string
		mode  FontMode
		names [2]string // expected font families
	}{
		{"path", PathFontMode, [2]string{}},
		{"system", SysFontMode, [2]string{"Go", "Go"}},
		{"embedded", SvgFontMode, [2]string{"Go Regular", "Go Bold"}},
	}
	ttfs := [2][]byte{goregular.TTF, gobold.TTF}
	datas := [2]draw2d.FontData{{Name: "regular"}, {Name: "bold"}}
	cache := draw2d.NewFolderFontCache(t.TempDir())
	var fonts [2]*truetype.Font
	for i, ttf := range ttfs {
		font, err := truetype.Parse(ttf)
		if err != nil {
			t.Fatal(err)
		}
		fonts[i] = font
		cache.Store(datas[i], font)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newContext := func() (*Svg, *GraphicContext) {
				svg := NewSvg()
				svg.FontMode = tt.mode
				gc := NewGraphicContext(svg)
				gc.FontCache = cache
				gc.SetFontSize(20)
				return svg, gc
			}
			wantSvg, wantGc := newContext()
			gotSvg, gotGc := newContext()
			for i := range fonts {
				wantGc.SetFontData(datas[i])
				gotGc.SetFont(fonts[i])
				want, got := wantGc.FillStringAt("Hill", 10, 40), gotGc.FillStringAt("Hill", 10, 40)
				if got != want {
					t.Errorf("font %d: width = %v, want %v", i, got, want)
				}
				if tt.mode == PathFontMode {
					if gotSvg.Groups[i].Paths[0].Desc != wantSvg.Groups[i].Paths[0].Desc {
						t.Errorf("font %d: SetFont and SetFontData should draw the same path", i)
					}
					continue
				}
				if family := gotSvg.Groups[i].Texts[0].FontFamily; family != tt.names[i] {
					t.Errorf("font %d: text family = %q, want %q", i, family, tt.names[i])
				}
			}
			if len(gotSvg.Fonts) != len(wantSvg.Fonts) {
				t.Fatalf("%d embedded fonts, want %d", len(gotSvg.Fonts), len(wantSvg.Fonts))
			}
			for i, font := range gotSvg.Fonts {
				if font.Face.Family != tt.names[i] {
					t.Errorf("embedded font %d: family = %q, want %q", i, font.Face.Family, tt.names[i])
				}
				for j, glyph := range font.Glyphs {
					if *glyph != *wantSvg.Fonts[i].Glyphs[j] {
						t.Errorf("embedded font %d: wrong glyph %d", i, j)
					}
				}
			}
		})
	}
}
