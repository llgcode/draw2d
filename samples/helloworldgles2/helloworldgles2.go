// Open an OpenGL window and display graphics using the modern OpenGL ES 2 backend
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"runtime"

	gl "github.com/go-gl/gl/v3.1/gles2"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/llgcode/draw2d"
	"github.com/llgcode/draw2d/draw2dgles2"
	"github.com/llgcode/draw2d/draw2dkit"
)

var (
	width, height     = 800, 600
	fbWidth, fbHeight int // size of the framebuffer, in pixels
	redraw            = true
	wantScreenshot    = false
)

func reshape(window *glfw.Window, w, h int) {
	// The size is in pixels, which are smaller than the units of the window on a Retina display
	gl.Viewport(0, 0, int32(w), int32(h))

	fbWidth, fbHeight = w, h
	requestRedraw()
}

func display(gc *draw2dgles2.GraphicContext) {
	// Clear screen
	gc.SetFillColor(color.White)
	gc.Clear()

	// Draw filled rectangle
	gc.SetFillColor(color.RGBA{200, 50, 50, 255})
	gc.BeginPath()
	draw2dkit.Rectangle(gc, 50, 50, 250, 250)
	gc.Fill()

	// Draw stroked rounded rectangle
	gc.SetStrokeColor(color.RGBA{50, 50, 200, 255})
	gc.SetLineWidth(5)
	gc.BeginPath()
	draw2dkit.RoundedRectangle(gc, 300, 50, 500, 250, 20, 20)
	gc.Stroke()

	// Draw filled circle
	gc.SetFillColor(color.RGBA{50, 200, 50, 255})
	gc.BeginPath()
	draw2dkit.Circle(gc, 400, 400, 80)
	gc.Fill()

	// Draw filled and stroked ellipse
	gc.SetFillColor(color.RGBA{200, 200, 50, 200})
	gc.SetStrokeColor(color.RGBA{100, 100, 100, 255})
	gc.SetLineWidth(3)
	gc.BeginPath()
	draw2dkit.Ellipse(gc, 150, 450, 100, 60)
	gc.FillStroke()

	// Flush all batched drawing commands to GPU
	gc.Flush()

	gl.Flush()
}

func init() {
	runtime.LockOSThread()
}

func main() {
	err := glfw.Init()
	if err != nil {
		panic(err)
	}
	defer glfw.Terminate()

	// Request OpenGL 3.2 core profile for modern shader support.
	// The gles2 backend uses VAO+VBO+EBO so it works in core profile.
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 2)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)
	glfw.WindowHint(glfw.Samples, 4) // Enable 4x MSAA for antialiasing

	window, err := glfw.CreateWindow(width, height, "draw2d OpenGL ES 2 Example", nil, nil)
	if err != nil {
		// Fall back to compatibility profile if core profile fails
		glfw.DefaultWindowHints()
		window, err = glfw.CreateWindow(width, height, "draw2d OpenGL ES 2 Example", nil, nil)
		if err != nil {
			panic(err)
		}
	}

	window.MakeContextCurrent()
	window.SetFramebufferSizeCallback(reshape)
	window.SetKeyCallback(onKey)

	glfw.SwapInterval(1)

	err = draw2dgles2.Init(glfw.GetProcAddress)
	if err != nil {
		panic(err)
	}

	log.Printf("OpenGL version: %s", gl.GoStr(gl.GetString(gl.VERSION)))
	log.Printf("GLSL version: %s", gl.GoStr(gl.GetString(gl.SHADING_LANGUAGE_VERSION)))

	// Create graphics context
	gc, err := draw2dgles2.NewGraphicContext(width, height)
	if err != nil {
		panic(err)
	}
	defer gc.Destroy()

	// Setup font
	gc.SetFontData(draw2d.FontData{
		Name:   "luxi",
		Family: draw2d.FontFamilyMono,
		Style:  draw2d.FontStyleBold | draw2d.FontStyleItalic,
	})

	fw, fh := window.GetFramebufferSize()
	reshape(window, fw, fh)

	for !window.ShouldClose() {
		if redraw {
			display(gc)
			if wantScreenshot {
				saveScreenshot("output/samples/helloworldgles2.png")
				wantScreenshot = false
			}
			window.SwapBuffers()
			redraw = false
		}
		// WaitEvents blocks until an event arrives, avoiding busy-wait CPU usage.
		// This is appropriate because the scene is static and only redraws on demand.
		glfw.WaitEvents()
	}
}

func onKey(w *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
	switch {
	case key == glfw.KeyEscape && action == glfw.Press,
		key == glfw.KeyQ && action == glfw.Press:
		w.SetShouldClose(true)
	case key == glfw.KeySpace && action == glfw.Press:
		requestRedraw()
	case key == glfw.KeyS && action == glfw.Press:
		wantScreenshot = true
		requestRedraw()
	}
}

// requestRedraw marks the scene as needing a redraw and wakes WaitEvents.
func requestRedraw() {
	redraw = true
	glfw.PostEmptyEvent()
}

// saveScreenshot reads back the framebuffer and saves it as PNG
func saveScreenshot(filename string) {
	width, height := fbWidth, fbHeight
	pixels := make([]uint8, width*height*4)
	gl.ReadPixels(0, 0, int32(width), int32(height), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// OpenGL reads from bottom-up, flip rows
	for y := 0; y < height; y++ {
		glY := height - 1 - y
		copy(img.Pix[y*width*4:(y+1)*width*4], pixels[glY*width*4:(glY+1)*width*4])
	}

	if err := os.MkdirAll("output/samples", 0755); err != nil {
		log.Printf("Failed to create output dir: %v", err)
		return
	}
	f, err := os.Create(filename)
	if err != nil {
		log.Printf("Failed to save screenshot: %v", err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Printf("Failed to encode PNG: %v", err)
		return
	}
	log.Printf("Screenshot saved to %s", filename)
}
