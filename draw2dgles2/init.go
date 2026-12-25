// Copyright 2010 The draw2d Authors. All rights reserved.

package draw2dgles2

import (
	"fmt"
	"strings"
	"unsafe"

	gl "github.com/go-gl/gl/v3.1/gles2"
)

// requiredFunctions are the OpenGL functions that this package always calls
var requiredFunctions = []string{
	"glActiveTexture", "glAttachShader", "glBindBuffer", "glBindTexture", "glBlendFunc",
	"glBufferData", "glClear", "glClearColor", "glCompileShader", "glCreateProgram",
	"glCreateShader", "glDeleteBuffers", "glDeleteProgram", "glDeleteShader",
	"glDeleteTextures", "glDisable", "glDisableVertexAttribArray", "glDrawElements",
	"glEnable", "glEnableVertexAttribArray", "glGenBuffers", "glGenTextures",
	"glGetAttribLocation", "glGetIntegerv", "glGetProgramInfoLog", "glGetProgramiv",
	"glGetShaderInfoLog", "glGetShaderiv", "glGetString", "glGetUniformLocation",
	"glLinkProgram", "glScissor", "glShaderSource", "glTexImage2D", "glTexParameteri",
	"glUniformMatrix4fv", "glUseProgram", "glVertexAttribPointer",
}

// missingFunction gives an address to the functions that the driver does not have
var missingFunction byte

// Init loads the functions of OpenGL. Call it once, with a current OpenGL context,
// before NewGraphicContext. The argument returns the address of an OpenGL function, or
// nil if there is none: use the GetProcAddress function of GLFW, for example.
//
// It replaces gl.Init of github.com/go-gl/gl/v3.1/gles2, which fails if any function of
// OpenGL ES 3.1 is missing, as on macOS. After Init, do not call with that package a
// function that the driver does not have: the program would crash.
func Init(getProcAddress func(name string) unsafe.Pointer) error {
	for _, name := range requiredFunctions {
		if getProcAddress(name) == nil {
			return fmt.Errorf("draw2dgles2: the OpenGL function %s is missing", name)
		}
	}
	return gl.InitWithProcAddrFunc(func(name string) unsafe.Pointer {
		if p := getProcAddress(name); p != nil {
			return p
		}
		return unsafe.Pointer(&missingFunction)
	})
}

// glVersion describes the current OpenGL context
type glVersion struct {
	es           bool
	major, minor int
}

// parseVersion reads the GL_VERSION string of a context
func parseVersion(s string) (glVersion, error) {
	var v glVersion
	number := s
	if strings.HasPrefix(s, "OpenGL ES ") {
		v.es = true
		number = strings.TrimPrefix(s, "OpenGL ES ")
	}
	if _, err := fmt.Sscanf(number, "%d.%d", &v.major, &v.minor); err != nil {
		return v, fmt.Errorf("draw2dgles2: unknown OpenGL version %q", s)
	}
	if v.es && v.major < 2 || !v.es && (v.major < 3 || v.major == 3 && v.minor < 2) {
		return v, fmt.Errorf("draw2dgles2: OpenGL 3.2 or OpenGL ES 2.0 is needed, the context is %q", s)
	}
	return v, nil
}

// hasVertexArrays tells if the context has vertex array objects
func (v glVersion) hasVertexArrays() bool {
	return !v.es || v.major >= 3
}
