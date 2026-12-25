// Copyright 2010 The draw2d Authors. All rights reserved.

package tessellate

import (
	"math"
	"math/rand"
	"testing"
)

func rect(x0, y0, x1, y1 float64) []Point {
	return []Point{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

func reversed(contour []Point) []Point {
	r := make([]Point, len(contour))
	for i, p := range contour {
		r[len(contour)-1-i] = p
	}
	return r
}

func area(trapezoids []Trapezoid) float64 {
	sum := 0.0
	for _, t := range trapezoids {
		sum += (t.RightTop - t.LeftTop + t.RightBottom - t.LeftBottom) / 2 * (t.Bottom - t.Top)
	}
	return sum
}

func TestTessellate_Area(t *testing.T) {
	// The five branches of a star, whose center has a winding number of 2
	var star []Point
	for i := 0; i < 5; i++ {
		sin, cos := math.Sincos(float64(i) * 4 * math.Pi / 5)
		star = append(star, Point{100 * sin, -100 * cos})
	}
	r := 100 * math.Cos(2*math.Pi/5) / math.Cos(math.Pi/5) // radius of the inner pentagon
	pentagon := 2.5 * r * r * math.Sin(2*math.Pi/5)
	outline := 5 * 100 * r * math.Sin(math.Pi/5)

	outer, inner := rect(0, 0, 10, 10), rect(3, 3, 7, 7)
	tests := []struct {
		name             string
		contours         [][]Point
		evenOdd, nonZero float64
	}{
		{"empty", nil, 0, 0},
		{"line", [][]Point{{{0, 0}, {10, 10}}}, 0, 0},
		{"rectangle", [][]Point{outer}, 100, 100},
		{"concave", [][]Point{{{0, 0}, {10, 0}, {10, 10}, {5, 5}, {0, 10}}}, 75, 75},
		{"hole", [][]Point{outer, reversed(inner)}, 84, 84},
		{"same direction", [][]Point{outer, inner}, 84, 100},
		{"overlap", [][]Point{rect(0, 0, 10, 10), rect(5, 5, 15, 15)}, 150, 175},
		{"side by side", [][]Point{rect(0, 0, 5, 10), rect(5, 0, 10, 10)}, 100, 100},
		{"figure eight", [][]Point{{{0, 0}, {10, 10}, {10, 0}, {0, 10}}}, 50, 50},
		{"star", [][]Point{star}, outline - pentagon, outline},
		{"not finite", [][]Point{{{0, 0}, {math.NaN(), 1}, {1, 2}}, outer}, 100, 100},
	}
	for _, test := range tests {
		if got := area(Tessellate(test.contours, false)); math.Abs(got-test.evenOdd) > 1e-6 {
			t.Errorf("%s, even-odd: area = %v, want %v", test.name, got, test.evenOdd)
		}
		if got := area(Tessellate(test.contours, true)); math.Abs(got-test.nonZero) > 1e-6 {
			t.Errorf("%s, non-zero: area = %v, want %v", test.name, got, test.nonZero)
		}
	}
}

// windingAt returns the winding number of the contours around p
func windingAt(contours [][]Point, p Point) int {
	winding := 0
	for _, c := range contours {
		for i, a := range c {
			b := c[(i+1)%len(c)]
			if (a.Y <= p.Y) == (b.Y <= p.Y) {
				continue
			}
			if a.X+(b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y) < p.X {
				if a.Y < b.Y {
					winding++
				} else {
					winding--
				}
			}
		}
	}
	return winding
}

// Each point must be covered exactly once if it is inside, and never otherwise
func TestTessellate_RandomPoints(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	random := func() Point { return Point{rnd.Float64() * 100, rnd.Float64() * 100} }
	for i := 0; i < 200; i++ {
		contours := make([][]Point, 1+rnd.Intn(3))
		for c := range contours {
			for n := 3 + rnd.Intn(10); n > 0; n-- {
				contours[c] = append(contours[c], random())
			}
		}
		for _, nonZero := range []bool{false, true} {
			trapezoids := Tessellate(contours, nonZero)
			wrong := 0
			for j := 0; j < 200; j++ {
				p := random()
				winding := windingAt(contours, p)
				want := 0
				if nonZero && winding != 0 || !nonZero && winding%2 != 0 {
					want = 1
				}
				got := 0
				for _, z := range trapezoids {
					if p.Y < z.Top || p.Y >= z.Bottom {
						continue
					}
					f := (p.Y - z.Top) / (z.Bottom - z.Top)
					if p.X >= z.LeftTop+f*(z.LeftBottom-z.LeftTop) && p.X < z.RightTop+f*(z.RightBottom-z.RightTop) {
						got++
					}
				}
				if got != want {
					wrong++
				}
			}
			if wrong > 0 {
				t.Errorf("contours %d, nonZero %v: %d of 200 points are wrong", i, nonZero, wrong)
			}
		}
	}
}

func TestTessellate_KeepsLongTrapezoids(t *testing.T) {
	// The small rectangle must not cut the large one
	got := Tessellate([][]Point{rect(0, 0, 10, 100), rect(20, 40, 30, 60)}, true)
	if len(got) != 2 {
		t.Errorf("got %d trapezoids, want 2: %v", len(got), got)
	}
}
