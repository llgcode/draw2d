// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 11/02/2026 by Copilot

// Package draw2dgles2 provides a graphic context that draws vector graphics, text
// and images with OpenGL, using shaders.
// It works with OpenGL 3.2 and OpenGL ES 2.0, or later versions.
//
// Paths are cut into triangles by the CPU, collected, and drawn together when Flush
// is called, so call Flush at the end of each frame:
//
//	err := draw2dgles2.Init(glfw.GetProcAddress)
//	...
//	gc, err := draw2dgles2.NewGraphicContext(width, height)
//	...
//	gc.SetFillColor(color.White)
//	gc.Clear()
//	... // draw with gc
//	gc.Flush()
//
// Edges are antialiased only if the framebuffer is multisampled.
//
// Drawing changes the OpenGL state: it sets the blending function and disables the
// depth test and face culling.
package draw2dgles2
