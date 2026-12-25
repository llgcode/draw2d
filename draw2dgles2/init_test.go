// Copyright 2010 The draw2d Authors. All rights reserved.

package draw2dgles2

import "testing"

func TestParseVersion(t *testing.T) {
	tests := []struct {
		s       string
		want    glVersion
		wantErr bool
	}{
		{"4.1 Metal - 89.3", glVersion{false, 4, 1}, false},
		{"3.2.0 NVIDIA 550.54", glVersion{false, 3, 2}, false},
		{"OpenGL ES 2.0 Mesa 25.2.8", glVersion{true, 2, 0}, false},
		{"OpenGL ES 3.2 Mesa 25.2.8", glVersion{true, 3, 2}, false},
		{"2.1 Metal - 89.3", glVersion{false, 2, 1}, true},
		{"3.1 Mesa 25.2.8", glVersion{false, 3, 1}, true},
		{"", glVersion{}, true},
	}
	for _, test := range tests {
		got, err := parseVersion(test.s)
		if got != test.want || (err != nil) != test.wantErr {
			t.Errorf("parseVersion(%q) = %v, %v", test.s, got, err)
		}
	}
}
