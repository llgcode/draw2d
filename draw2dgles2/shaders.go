// Copyright 2010 The draw2d Authors. All rights reserved.
// created: 11/02/2026 by Copilot

package draw2dgles2

// The shaders are written in GLSL ES 1.00, the version of OpenGL ES 2.0

// vertexShader and fragmentShader draw shapes, with a color for each vertex
const vertexShader = `#version 100

attribute vec2 position;
attribute vec4 color;

uniform mat4 projection;

varying vec4 v_color;

void main() {
    gl_Position = projection * vec4(position, 0.0, 1.0);
    v_color = color;
}
`

const fragmentShader = `#version 100
precision mediump float;

varying vec4 v_color;

void main() {
    gl_FragColor = v_color;
}
`

// textureVertexShader and textureFragmentShader draw images
const textureVertexShader = `#version 100

attribute vec2 position;
attribute vec2 texCoord;

uniform mat4 projection;

varying vec2 v_texCoord;

void main() {
    gl_Position = projection * vec4(position, 0.0, 1.0);
    v_texCoord = texCoord;
}
`

const textureFragmentShader = `#version 100
precision mediump float;

varying vec2 v_texCoord;

uniform sampler2D tex;

void main() {
    gl_FragColor = texture2D(tex, v_texCoord);
}
`
