// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 29/12/2026 by draw2d contributors

package draw2dpdf_test

import (
	"bytes"
	"image"
	"image/color"
	"regexp"
	"strings"
	"testing"

	"github.com/jung-kurt/gofpdf"
	"github.com/llgcode/draw2d/draw2dkit"
	"github.com/llgcode/draw2d/draw2dpdf"
)

var (
	alphaState = regexp.MustCompile(`(\d+) 0 obj\n<</Type /ExtGState /ca (\S+)`)
	alphaName  = regexp.MustCompile(`/(GS\d+) (\d+) 0 R`)
)

// paintedPdf draws in a pdf and returns what the pages show, read from the
// operators in their content: fill, stroke, text or image, the color and the
// alpha.
func paintedPdf(t *testing.T, draw func(gc *draw2dpdf.GraphicContext, pdf *gofpdf.Fpdf)) string {
	t.Helper()
	pdf := draw2dpdf.NewPdf("P", "mm", "A4")
	pdf.SetCompression(false)
	pdf.SetFont("Helvetica", "", 20)
	draw(draw2dpdf.NewGraphicContext(pdf), pdf)
	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		t.Fatal(err)
	}

	alphas := map[string]string{} // by object number and by name
	for _, m := range alphaState.FindAllStringSubmatch(out.String(), -1) {
		alphas[m[1]] = m[2]
	}
	for _, m := range alphaName.FindAllStringSubmatch(out.String(), -1) {
		alphas[m[1]] = alphas[m[2]]
	}

	type state struct{ fill, stroke, alpha string }
	var s state
	var saved []state
	var painted []string
	content, _, _ := strings.Cut(out.String(), "\nxref\n")
	for _, line := range strings.Split(content, "\n") {
		var values []string
		for _, f := range strings.Fields(strings.ReplaceAll(line, ")Tj", ") Tj")) {
			switch f {
			case "stream": // a page starts opaque
				s, saved = state{alpha: "1.000"}, nil
			case "q":
				saved = append(saved, s)
			case "Q":
				s, saved = saved[len(saved)-1], saved[:len(saved)-1]
			case "g", "rg":
				s.fill = strings.Join(values, " ")
			case "G", "RG":
				s.stroke = strings.Join(values, " ")
			case "gs":
				s.alpha = alphas[strings.TrimPrefix(values[0], "/")]
			case "f", "f*":
				painted = append(painted, "fill "+s.fill+" alpha "+s.alpha)
			case "S":
				painted = append(painted, "stroke "+s.stroke+" alpha "+s.alpha)
			case "Tj":
				painted = append(painted, "text "+s.fill+" alpha "+s.alpha)
			case "Do":
				painted = append(painted, "image alpha "+s.alpha)
			default:
				values = append(values, f)
				continue
			}
			values = nil
		}
	}
	return strings.Join(painted, "\n")
}

func TestTranslucentColors(t *testing.T) {
	red := color.NRGBA{255, 0, 0, 51}
	rectangle := func(gc *draw2dpdf.GraphicContext) {
		draw2dkit.Rectangle(gc, 10, 10, 50, 50)
	}
	fill := func(gc *draw2dpdf.GraphicContext, c color.Color) {
		gc.SetFillColor(c)
		rectangle(gc)
		gc.Fill()
	}

	tests := []struct {
		name string
		draw func(gc *draw2dpdf.GraphicContext, pdf *gofpdf.Fpdf)
		want []string
	}{
		{"fill", func(gc *draw2dpdf.GraphicContext, _ *gofpdf.Fpdf) {
			fill(gc, red)
			fill(gc, color.RGBA{51, 0, 0, 51})
			fill(gc, color.Black)
		}, []string{
			"fill 1.000 0.000 0.000 alpha 0.200",
			"fill 1.000 0.000 0.000 alpha 0.200",
			"fill 0.000 alpha 1.000",
		}},
		// Test related to issue #150: more red than alpha is not a valid color
		{"invalid color", func(gc *draw2dpdf.GraphicContext, _ *gofpdf.Fpdf) {
			fill(gc, color.RGBA{255, 51, 0, 51})
		}, []string{
			"fill 1.000 0.200 0.000 alpha 0.200",
		}},
		{"fill and stroke", func(gc *draw2dpdf.GraphicContext, _ *gofpdf.Fpdf) {
			gc.SetFillColor(red)
			gc.SetStrokeColor(color.NRGBA{0, 0, 255, 51})
			rectangle(gc)
			gc.FillStroke()
		}, []string{
			"fill 1.000 0.000 0.000 alpha 0.200",
			"stroke 0.000 0.000 1.000 alpha 0.200",
		}},
		{"translucent stroke only", func(gc *draw2dpdf.GraphicContext, _ *gofpdf.Fpdf) {
			gc.SetFillColor(color.Black)
			gc.SetStrokeColor(red)
			rectangle(gc)
			gc.FillStroke()
			gc.FillStringAt("opaque", 10, 100)
		}, []string{
			"fill 0.000 alpha 1.000",
			"stroke 1.000 0.000 0.000 alpha 0.200",
			"text 0.000 alpha 1.000",
		}},
		{"text", func(gc *draw2dpdf.GraphicContext, _ *gofpdf.Fpdf) {
			fill(gc, red)
			gc.SetFillColor(color.Black)
			gc.FillStringAt("opaque", 10, 100)
			gc.SetFillColor(red)
			gc.FillStringAt("translucent", 10, 120)
		}, []string{
			"fill 1.000 0.000 0.000 alpha 0.200",
			"text 0.000 alpha 1.000",
			"text 1.000 0.000 0.000 alpha 0.200",
		}},
		{"image", func(gc *draw2dpdf.GraphicContext, _ *gofpdf.Fpdf) {
			fill(gc, red)
			gc.DrawImage(image.NewRGBA(image.Rect(0, 0, 10, 10)))
		}, []string{
			"fill 1.000 0.000 0.000 alpha 0.200",
			"image alpha 1.000",
		}},
		{"restore", func(gc *draw2dpdf.GraphicContext, _ *gofpdf.Fpdf) {
			fill(gc, color.Black)
			gc.Save()
			fill(gc, red)
			gc.Restore()
			fill(gc, red)
			gc.Save()
			fill(gc, color.Black)
			gc.Restore()
			fill(gc, color.Black)
		}, []string{
			"fill 0.000 alpha 1.000",
			"fill 1.000 0.000 0.000 alpha 0.200",
			"fill 1.000 0.000 0.000 alpha 0.200",
			"fill 0.000 alpha 1.000",
			"fill 0.000 alpha 1.000",
		}},
		{"alpha set on the pdf before Restore", func(gc *draw2dpdf.GraphicContext, pdf *gofpdf.Fpdf) {
			gc.SetFillColor(color.Black)
			gc.Save()
			pdf.SetAlpha(0.2, "Normal")
			gc.FillStringAt("inside", 10, 100)
			gc.Restore()
			fill(gc, red)
			fill(gc, color.Black)
			gc.FillStringAt("after", 10, 120)
		}, []string{
			"text 0.000 alpha 0.200",
			"fill 1.000 0.000 0.000 alpha 0.200",
			"fill 0.000 alpha 1.000",
			"text 0.000 alpha 1.000",
		}},
		{"alpha set on the pdf before a new page", func(gc *draw2dpdf.GraphicContext, pdf *gofpdf.Fpdf) {
			pdf.SetAlpha(0.2, "Normal")
			pdf.AddPage()
			fill(gc, color.Black)
			gc.FillStringAt("after", 10, 120)
		}, []string{
			"fill 0.000 alpha 1.000",
			"text 0.000 alpha 1.000",
		}},
		{"new page", func(gc *draw2dpdf.GraphicContext, pdf *gofpdf.Fpdf) {
			fill(gc, red)
			pdf.AddPage()
			fill(gc, red)
		}, []string{
			"fill 1.000 0.000 0.000 alpha 0.200",
			"fill 1.000 0.000 0.000 alpha 0.200",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := paintedPdf(t, tt.draw), strings.Join(tt.want, "\n"); got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
		})
	}
}
