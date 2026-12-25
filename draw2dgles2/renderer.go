// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 11/02/2026 by Copilot

package draw2dgles2

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"

	gl "github.com/go-gl/gl/v3.1/gles2"
	"github.com/llgcode/draw2d"
	"github.com/llgcode/draw2d/draw2dgles2/internal/tessellate"
)

const (
	colorVertexSize   = 6       // floats per vertex: x, y, r, g, b, a
	textureVertexSize = 4       // floats per vertex: x, y, u, v
	maxVertices       = 1 << 16 // limit of the 16-bit indices of OpenGL ES 2.0
)

// renderer batches triangles and sends them to OpenGL. All its colors have
// premultiplied alpha, like the ones of the image/color package.
type renderer struct {
	width, height  int
	program        uint32
	textureProgram uint32
	vao, vbo, ebo  uint32

	vertices []float32
	indices  []uint16
}

func newRenderer(width, height int) (*renderer, error) {
	version, err := parseVersion(gl.GoStr(gl.GetString(gl.VERSION)))
	if err != nil {
		return nil, err
	}
	vertexHeader, fragmentHeader := vertexHeaderCore, fragmentHeaderCore
	if version.es {
		vertexHeader, fragmentHeader = vertexHeaderES, fragmentHeaderES
	}

	r := &renderer{width: width, height: height}
	if r.program, err = createProgram(vertexHeader+vertexShader, fragmentHeader+fragmentShader); err != nil {
		return nil, fmt.Errorf("draw2dgles2: color program: %w", err)
	}
	if r.textureProgram, err = createProgram(vertexHeader+textureVertexShader, fragmentHeader+textureFragmentShader); err != nil {
		gl.DeleteProgram(r.program)
		return nil, fmt.Errorf("draw2dgles2: texture program: %w", err)
	}

	// A vertex array object is required by the OpenGL core profiles
	if version.hasVertexArrays() {
		gl.GenVertexArrays(1, &r.vao)
	}
	gl.GenBuffers(1, &r.vbo)
	gl.GenBuffers(1, &r.ebo)

	// Orthographic projection: (0, 0) is the top left corner, (width, height) the bottom right one
	projection := [16]float32{
		2 / float32(width), 0, 0, 0,
		0, -2 / float32(height), 0, 0,
		0, 0, -1, 0,
		-1, 1, 0, 1,
	}
	for _, program := range []uint32{r.program, r.textureProgram} {
		gl.UseProgram(program)
		gl.UniformMatrix4fv(gl.GetUniformLocation(program, gl.Str("projection\x00")), 1, false, &projection[0])
	}
	gl.UseProgram(0)
	return r, nil
}

// addTrapezoids adds trapezoids of a single color to the batch
func (r *renderer) addTrapezoids(trapezoids []tessellate.Trapezoid, c color.Color) {
	r32, g32, b32, a32 := c.RGBA()
	red, green, blue, alpha := float32(r32)/0xffff, float32(g32)/0xffff, float32(b32)/0xffff, float32(a32)/0xffff
	for _, t := range trapezoids {
		first := len(r.vertices) / colorVertexSize
		if first+4 > maxVertices {
			r.flush()
			first = 0
		}
		r.vertices = append(r.vertices,
			float32(t.LeftTop), float32(t.Top), red, green, blue, alpha,
			float32(t.RightTop), float32(t.Top), red, green, blue, alpha,
			float32(t.RightBottom), float32(t.Bottom), red, green, blue, alpha,
			float32(t.LeftBottom), float32(t.Bottom), red, green, blue, alpha,
		)
		i := uint16(first)
		r.indices = append(r.indices, i, i+1, i+2, i, i+2, i+3)
	}
}

// flush draws the batch and empties it
func (r *renderer) flush() {
	if len(r.indices) == 0 {
		return
	}
	r.draw(r.program, r.vertices, r.indices, colorVertexSize, "color\x00")
	r.vertices = r.vertices[:0]
	r.indices = r.indices[:0]
}

// draw draws triangles. A vertex is its position followed by the given attribute.
func (r *renderer) draw(program uint32, vertices []float32, indices []uint16, vertexSize int32, attribute string) {
	gl.Disable(gl.DEPTH_TEST)
	gl.Disable(gl.CULL_FACE)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)

	gl.UseProgram(program)
	if r.vao != 0 {
		gl.BindVertexArray(r.vao)
	}
	gl.BindBuffer(gl.ARRAY_BUFFER, r.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, gl.Ptr(vertices), gl.STREAM_DRAW)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, r.ebo)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(indices)*2, gl.Ptr(indices), gl.STREAM_DRAW)

	position := uint32(gl.GetAttribLocation(program, gl.Str("position\x00")))
	other := uint32(gl.GetAttribLocation(program, gl.Str(attribute)))
	gl.EnableVertexAttribArray(position)
	gl.VertexAttribPointer(position, 2, gl.FLOAT, false, vertexSize*4, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(other)
	gl.VertexAttribPointer(other, vertexSize-2, gl.FLOAT, false, vertexSize*4, gl.PtrOffset(2*4))

	gl.DrawElements(gl.TRIANGLES, int32(len(indices)), gl.UNSIGNED_SHORT, gl.PtrOffset(0))

	gl.DisableVertexAttribArray(position)
	gl.DisableVertexAttribArray(other)
	if r.vao != 0 {
		gl.BindVertexArray(0)
	}
	gl.BindBuffer(gl.ARRAY_BUFFER, 0)
	gl.UseProgram(0)
}

// drawImage draws an image over what is already there
func (r *renderer) drawImage(img image.Image, tr draw2d.Matrix) error {
	b := img.Bounds()
	if b.Empty() {
		return nil
	}
	var maxSize int32
	gl.GetIntegerv(gl.MAX_TEXTURE_SIZE, &maxSize)
	if b.Dx() > int(maxSize) || b.Dy() > int(maxSize) {
		return fmt.Errorf("image of %dx%d is larger than the maximum texture size %d", b.Dx(), b.Dy(), maxSize)
	}
	// Keep the drawing order
	r.flush()

	// The rows of a texture must be contiguous
	rgba, ok := img.(*image.RGBA)
	if !ok || rgba.Stride != 4*b.Dx() {
		rgba = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	}

	var texture uint32
	gl.GenTextures(1, &texture)
	defer gl.DeleteTextures(1, &texture)
	gl.ActiveTexture(gl.TEXTURE0)
	gl.BindTexture(gl.TEXTURE_2D, texture)
	defer gl.BindTexture(gl.TEXTURE_2D, 0)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(b.Dx()), int32(b.Dy()), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(rgba.Pix))

	// The sampler uniform is 0 by default, which is the active texture unit
	vertices := make([]float32, 0, 4*textureVertexSize)
	for _, corner := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
		x, y := tr.TransformPoint(float64(b.Min.X+corner[0]*b.Dx()), float64(b.Min.Y+corner[1]*b.Dy()))
		vertices = append(vertices, float32(x), float32(y), float32(corner[0]), float32(corner[1]))
	}
	r.draw(r.textureProgram, vertices, []uint16{0, 1, 2, 0, 2, 3}, textureVertexSize, "texCoord\x00")
	return nil
}

// clearRect replaces a rectangle with a color
func (r *renderer) clearRect(rect image.Rectangle, c color.Color) {
	r.flush()
	rect = rect.Intersect(image.Rect(0, 0, r.width, r.height))
	if rect.Empty() {
		return
	}
	// The scissor box is in pixels of the framebuffer, from its bottom left corner
	var viewport [4]int32
	gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
	x0, x1 := rect.Min.X*int(viewport[2])/r.width, rect.Max.X*int(viewport[2])/r.width
	y0, y1 := (r.height-rect.Max.Y)*int(viewport[3])/r.height, (r.height-rect.Min.Y)*int(viewport[3])/r.height

	red, green, blue, alpha := c.RGBA()
	gl.Enable(gl.SCISSOR_TEST)
	gl.Scissor(viewport[0]+int32(x0), viewport[1]+int32(y0), int32(x1-x0), int32(y1-y0))
	gl.ClearColor(float32(red)/0xffff, float32(green)/0xffff, float32(blue)/0xffff, float32(alpha)/0xffff)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Disable(gl.SCISSOR_TEST)
}

func (r *renderer) destroy() {
	if r.vao != 0 {
		gl.DeleteVertexArrays(1, &r.vao)
	}
	gl.DeleteBuffers(1, &r.vbo)
	gl.DeleteBuffers(1, &r.ebo)
	gl.DeleteProgram(r.program)
	gl.DeleteProgram(r.textureProgram)
}

func createProgram(vertexSource, fragmentSource string) (uint32, error) {
	vertex, err := compileShader(vertexSource, gl.VERTEX_SHADER)
	if err != nil {
		return 0, err
	}
	defer gl.DeleteShader(vertex)
	fragment, err := compileShader(fragmentSource, gl.FRAGMENT_SHADER)
	if err != nil {
		return 0, err
	}
	defer gl.DeleteShader(fragment)

	program := gl.CreateProgram()
	gl.AttachShader(program, vertex)
	gl.AttachShader(program, fragment)
	gl.LinkProgram(program)

	var status int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		defer gl.DeleteProgram(program)
		return 0, errors.New("link: " + infoLog(program, gl.GetProgramiv, gl.GetProgramInfoLog))
	}
	return program, nil
}

func compileShader(source string, shaderType uint32) (uint32, error) {
	shader := gl.CreateShader(shaderType)
	csources, free := gl.Strs(source + "\x00")
	gl.ShaderSource(shader, 1, csources, nil)
	free()
	gl.CompileShader(shader)

	var status int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		defer gl.DeleteShader(shader)
		return 0, errors.New("compile: " + infoLog(shader, gl.GetShaderiv, gl.GetShaderInfoLog))
	}
	return shader, nil
}

func infoLog(object uint32, getiv func(uint32, uint32, *int32), getLog func(uint32, int32, *int32, *uint8)) string {
	var length int32
	getiv(object, gl.INFO_LOG_LENGTH, &length)
	log := make([]byte, length+1)
	getLog(object, length+1, nil, &log[0])
	return strings.TrimRight(string(log), "\x00\n")
}
