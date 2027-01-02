draw2d samples
==============

Each sample is a package with a `Draw` function that works with the graphic context of any output. The [OpenGL samples](#opengl) are programs.

Drawing a sample on an image
----------------------------

The following program draws the android sample on a PNG image:

```go
package main

import (
	"image"
	"log"

	"github.com/llgcode/draw2d/draw2dimg"
	"github.com/llgcode/draw2d/samples/android"
)

func main() {
	// Initialize the graphic context on an RGBA image
	dest := image.NewRGBA(image.Rect(0, 0, 297, 210))
	gc := draw2dimg.NewGraphicContext(dest)

	// Draw the droid
	android.Draw(gc, 65, 0)

	// Save to png
	if err := draw2dimg.SaveToPngFile("android.png", dest); err != nil {
		log.Fatal(err)
	}
}
```

Drawing a sample on a PDF document
----------------------------------

The following program draws the same sample on a PDF document:

```go
package main

import (
	"log"

	"github.com/llgcode/draw2d/draw2dpdf"
	"github.com/llgcode/draw2d/samples/android"
)

func main() {
	// Initialize the graphic context on a pdf document
	dest := draw2dpdf.NewPdf("L", "mm", "A4")
	gc := draw2dpdf.NewGraphicContext(dest)

	// Draw the droid
	android.Draw(gc, 65, 0)

	// Save to pdf
	if err := draw2dpdf.SaveToPdfFile("android.pdf", dest); err != nil {
		log.Fatal(err)
	}
}
```

Samples
-------

| Sample | Shows |
| --- | --- |
| [android](android/android.go) | an Android robot, with arcs and rounded rectangles |
| [frameimage](frameimage/frameimage.go) | an image centered, scaled and rotated in a frame |
| [geometry](geometry/geometry.go) | paths, dashes, arcs, text, fill rules and transformations |
| [gopher](gopher/gopher.go) | the left hand and ear of a gopher, converted from an SVG drawing |
| [gopher2](gopher2/gopher2.go) | a gopher, converted from an SVG drawing |
| [helloworld](helloworld/helloworld.go) | text in a rounded rectangle |
| [line](line/line.go) | vertical lines, a cleared area and an ellipse |
| [linecapjoin](linecapjoin/linecapjoin.go) | line caps and line joins |
| [postscript](postscript/postscript.go) | a PostScript file, read with the [ps](https://github.com/llgcode/ps) package |

The samples that draw text need the fonts of [resource/font](../resource/font): call `draw2d.SetFontFolder` with the path of this folder first.

[appengine](appengine) is a server for the first version of Google App Engine. It does not build with the current tools.

OpenGL
------

| Sample | Shows |
| --- | --- |
| [helloworldgl](helloworldgl/helloworldgl.go) | a rounded rectangle, with draw2dgl |
| [helloworldgles2](helloworldgles2/helloworldgles2.go) | filled and stroked shapes, with draw2dgles2 |
| [postscriptgl](postscriptgl/postscriptgl.go) | a PostScript file that rotates, with draw2dgl |

Run them from their own folder, for example:

```
cd samples/postscriptgl
go run .
```

Press Q or Escape to quit. See [Testing](../README.md#testing) for what they need to build.

Testing
-------

The samples that are not programs are also run as tests, which write their results to the [output](../output) folder. From the root folder of the repository, run:

```
go test . ./draw2dpdf ./draw2dsvg
```

The tests are in these files:

- images: `samples_test.go` and `test_test.go`
- PDF: `draw2dpdf/samples_test.go` and `draw2dpdf/test_test.go`
- SVG: `draw2dsvg/samples_test.go` and `draw2dsvg/test_test.go`
