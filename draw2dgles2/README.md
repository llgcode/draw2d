# draw2dgles2

`draw2dgles2` draws draw2d graphics with OpenGL, using vertex buffers and shaders. Unlike `draw2dgl`, it does not need the fixed-function pipeline of OpenGL 2.1. It works with OpenGL 3.2 and OpenGL ES 2.0, or later versions.

## Usage

Create the OpenGL context first, with GLFW for example. On macOS, ask for a core profile. Then:

```go
if err := draw2dgles2.Init(glfw.GetProcAddress); err != nil {
	panic(err)
}
gc, err := draw2dgles2.NewGraphicContext(800, 600)
if err != nil {
	panic(err)
}
defer gc.Destroy()

// For each frame
gc.SetFillColor(color.White)
gc.Clear()

gc.SetFillColor(color.RGBA{255, 0, 0, 255})
draw2dkit.Rectangle(gc, 100, 100, 300, 300)
gc.Fill()

gc.Flush() // sends the drawing to OpenGL
// ... swap the buffers of the window ...
```

See [samples/helloworldgles2](../samples/helloworldgles2) for a complete program.

The point (0, 0) is the top left corner, and the size given to `NewGraphicContext` is the bottom right corner of the viewport. As with `draw2dimg`, `Clear` and `ClearRect` use the current fill color.

## How it works

1. Curves are flattened, and strokes are turned into outlines, by `draw2dbase`.
2. `internal/tessellate` cuts the inside of the contours into trapezoids that do not overlap. It follows the fill rule, so holes stay empty, and a translucent stroke that crosses itself keeps a uniform color.
3. The trapezoids are collected, as two triangles each, until `Flush`, `Clear`, `ClearRect` or `DrawImage`, or until the 16-bit indices are used up.

Text is drawn as paths. `DrawImage` draws a textured rectangle.

## OpenGL state

Drawing sets the blending function for colors with premultiplied alpha, and disables the depth test and face culling. Set them again if your program draws with OpenGL too.

## Limitations

- Edges are antialiased only if the framebuffer is multisampled, for example with `glfw.WindowHint(glfw.Samples, 4)`.
- Each call to `DrawImage` sends the image to OpenGL again.
- The size is fixed: create a new `GraphicContext` to change it.
