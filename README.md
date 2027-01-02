draw2d
======
[![Go](https://github.com/llgcode/draw2d/actions/workflows/go.yml/badge.svg?branch=master)](https://github.com/llgcode/draw2d/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/llgcode/draw2d.svg)](https://pkg.go.dev/github.com/llgcode/draw2d)
[![BuyMeaBeer](https://img.shields.io/badge/buy_me-a_beer-orange)](https://www.buymeacoffee.com/llgcoffee)

Package draw2d is a [Go](https://go.dev) 2D vector graphics library. The same drawing code can produce images, PDF documents, SVG files or OpenGL graphics.

[![geometry](output/samples/geometry.png)](resource/image/geometry.pdf) [![postscript](output/samples/postscript.png)](resource/image/postscript.pdf)

Click on an image above to get the PDF, generated with exactly the same draw2d code. The first image is the output of [samples/geometry](samples/geometry/geometry.go). The second one is the output of [samples/postscript](samples/postscript/postscript.go), which draws a PostScript file with the [ps](https://github.com/llgcode/ps) package.

Features
--------

- Stroke and fill lines, arcs and Bézier curves, with line caps, line joins and dashes
- Draw images, and text with TrueType fonts
- Apply affine transformations (scale, rotation, translation) to all drawing operations

Package draw2d follows the conventions of the [HTML Canvas 2D Context](https://html.spec.whatwg.org/multipage/canvas.html) for the coordinate system, angles, etc.

Each output has its own package, which provides a `GraphicContext`:

| Package | Output | Notes |
| --- | --- | --- |
| [draw2dimg](draw2dimg) | images | pure Go |
| [draw2dpdf](draw2dpdf) | PDF documents | pure Go |
| [draw2dsvg](draw2dsvg) | SVG files | pure Go |
| [draw2dgl](draw2dgl) | OpenGL | for a program that already uses OpenGL 2.1; smooth edges without multisampling, but no images; needs cgo |
| [draw2dgles2](draw2dgles2) | OpenGL | for a new program, either a 2D application or 2D over a 3D scene, with OpenGL 3.2 or OpenGL ES 2.0; faster on large drawings; needs cgo |

[draw2dkit](draw2dkit) adds helpers to draw rectangles, rounded rectangles, circles and ellipses with any of them.

Installation
------------

draw2d needs Go 1.25 or later. In the folder of your module, run:

```
go get github.com/llgcode/draw2d@latest
```

Then run `go mod tidy` each time you import another package of draw2d, to add what it depends on.

Quick Start
-----------

The following program draws a simple shape and saves it to an image file:

```go
package main

import (
	"image"
	"image/color"
	"log"

	"github.com/llgcode/draw2d"
	"github.com/llgcode/draw2d/draw2dimg"
)

// draw works with the graphic context of any output
func draw(gc draw2d.GraphicContext) {
	// Set some properties
	gc.SetFillColor(color.RGBA{0x44, 0xff, 0x44, 0xff})
	gc.SetStrokeColor(color.RGBA{0x44, 0x44, 0x44, 0xff})
	gc.SetLineWidth(5)

	// Draw a closed shape
	gc.BeginPath()    // Start a new path
	gc.MoveTo(10, 10) // Move to the first point of the path
	gc.LineTo(100, 50)
	gc.QuadCurveTo(100, 10, 10, 10)
	gc.Close()
	gc.FillStroke()
}

func main() {
	// Initialize the graphic context on an RGBA image
	dest := image.NewRGBA(image.Rect(0, 0, 297, 210))
	draw(draw2dimg.NewGraphicContext(dest))

	// Save to file
	if err := draw2dimg.SaveToPngFile("hello.png", dest); err != nil {
		log.Fatal(err)
	}
}
```

To save the same drawing to a PDF document, import `github.com/llgcode/draw2d/draw2dpdf` and replace the body of `main` by:

```go
	// Initialize the graphic context on an A4 page in landscape, in millimeters
	dest := draw2dpdf.NewPdf("L", "mm", "A4")
	draw(draw2dpdf.NewGraphicContext(dest))

	// Save to file
	if err := draw2dpdf.SaveToPdfFile("hello.pdf", dest); err != nil {
		log.Fatal(err)
	}
```

For an SVG file, import `github.com/llgcode/draw2d/draw2dsvg` and use:

```go
	// Initialize the graphic context on an SVG document
	dest := draw2dsvg.NewSvg()
	dest.Width, dest.Height = "297", "210"
	draw(draw2dsvg.NewGraphicContext(dest))

	// Save to file
	if err := draw2dsvg.SaveToSvgFile("hello.svg", dest); err != nil {
		log.Fatal(err)
	}
```

For OpenGL, see the [README of draw2dgles2](draw2dgles2/README.md). There are more examples in the [samples](samples) folder.

Text
----

draw2d loads TrueType fonts from a folder. Set it before you create the graphic context, then choose a font and draw:

```go
	draw2d.SetFontFolder("resource/font")

	// ... create the graphic context gc ...

	// Use the font file luximbi.ttf
	gc.SetFontData(draw2d.FontData{
		Name:   "luxi",
		Family: draw2d.FontFamilyMono,
		Style:  draw2d.FontStyleBold | draw2d.FontStyleItalic,
	})
	gc.SetFontSize(14)
	gc.SetFillColor(color.Black)
	gc.FillStringAt("Hello World", 8, 52)
```

The name of the file is made of the font name, the family (`s` for sans, `r` for serif, `m` for mono), `b` for bold or `r` for regular, and `i` for italic. Call `draw2d.SetFontNamer` if your files are named in another way. The folder [resource/font](resource/font) of this repository contains the Luxi fonts.

With draw2dpdf, each font also needs a `.json` and a `.z` file next to its `.ttf` file. Generate them with the [makefont](https://github.com/jung-kurt/gofpdf/tree/master/makefont) command of gofpdf.

Testing
-------

The samples are also run as tests, which write their results to the [output](output) folder. From the root folder of the repository, run:

```
go test ./...
```

This also builds the OpenGL packages and samples, which need a C compiler and, on Linux, the OpenGL and X11 headers. On Debian and Ubuntu, install them with `apt install gcc libgl1-mesa-dev xorg-dev`. To test without OpenGL, run:

```
go test . ./draw2dbase ./draw2dimg ./draw2dkit ./draw2dpdf ./draw2dsvg
```

Acknowledgments
---------------

[Laurent Le Goff](https://github.com/llgcode) wrote this library, inspired by PostScript and the HTML5 canvas. He implemented the image and OpenGL backends with the [freetype-go](https://github.com/golang/freetype) package. He also created a pure Go [PostScript interpreter](https://github.com/llgcode/ps), which can read PostScript files and draw them to a draw2d graphic context. [Stani Michiels](https://github.com/stanim) implemented the PDF backend with the [gofpdf](https://github.com/jung-kurt/gofpdf) package. Drahoslav Bednář implemented the SVG backend.

Packages using draw2d
---------------------

- [ps](https://github.com/llgcode/ps): PostScript interpreter written in Go
- [karta](https://github.com/peterhellberg/karta): drawing Voronoi diagrams
- [chart](https://github.com/vdobler/chart): basic charts in Go
- [sdfx](https://github.com/deadsy/sdfx): a simple CAD package
- [gotree](https://github.com/evolbioinfo/gotree): command line tools to manipulate phylogenetic trees

See [pkg.go.dev](https://pkg.go.dev/github.com/llgcode/draw2d/draw2dimg?tab=importedby) for more of them.

References
----------

- [Anti-Grain Geometry](https://agg.sourceforge.net/antigrain.com/)
- [freetype-go](https://github.com/golang/freetype)

License
-------

draw2d is released under the BSD license, see [LICENSE](LICENSE).
