// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 11/02/2026 by Copilot

package draw2dgles2

// The shaders are written once for GLSL ES 1.00, the version of OpenGL ES 2.0, and for
// GLSL 1.50, the version of OpenGL 3.2. The drivers of macOS do not accept the first one.
// A header defines what differs: ATTRIBUTE, VARYING, TEXTURE and FRAG_COLOR.

const (
	vertexHeaderES = `#version 100
#define ATTRIBUTE attribute
#define VARYING varying
`
	fragmentHeaderES = `#version 100
precision mediump float;
#define VARYING varying
#define TEXTURE texture2D
#define FRAG_COLOR gl_FragColor
`
	vertexHeaderCore = `#version 150
#define ATTRIBUTE in
#define VARYING out
`
	fragmentHeaderCore = `#version 150
#define VARYING in
#define TEXTURE texture
#define FRAG_COLOR fragColor
out vec4 fragColor;
`
)

// vertexShader and fragmentShader draw shapes, with a color for each vertex
const vertexShader = `
ATTRIBUTE vec2 position;
ATTRIBUTE vec4 color;

uniform mat4 projection;

VARYING vec4 v_color;

void main() {
    gl_Position = projection * vec4(position, 0.0, 1.0);
    v_color = color;
}
`

const fragmentShader = `
VARYING vec4 v_color;

void main() {
    FRAG_COLOR = v_color;
}
`

// textureVertexShader and textureFragmentShader draw images
const textureVertexShader = `
ATTRIBUTE vec2 position;
ATTRIBUTE vec2 texCoord;

uniform mat4 projection;

VARYING vec2 v_texCoord;

void main() {
    gl_Position = projection * vec4(position, 0.0, 1.0);
    v_texCoord = texCoord;
}
`

const textureFragmentShader = `
VARYING vec2 v_texCoord;

uniform sampler2D tex;

void main() {
    FRAG_COLOR = TEXTURE(tex, v_texCoord);
}
`
