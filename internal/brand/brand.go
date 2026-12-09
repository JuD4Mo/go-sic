// Package brand is Go(sic)'s visual identity as geometry: the symbol and the
// abstract forms the welcome composition is made of. It is pure Go (no GPU), so the
// app, the window icon and the repository's SVG all draw the same shapes.
//
// None of this ever touches the user's work: it lives outside the canvas.
package brand

import (
	"image/color"
	"math"
)

// Pt is a point in layout units.
type Pt struct{ X, Y float64 }

func (p Pt) add(q Pt) Pt         { return Pt{p.X + q.X, p.Y + q.Y} }
func (p Pt) sub(q Pt) Pt         { return Pt{p.X - q.X, p.Y - q.Y} }
func (p Pt) mul(k float64) Pt    { return Pt{p.X * k, p.Y * k} }
func (p Pt) rot(a float64) Pt    { s, c := math.Sincos(a); return Pt{p.X*c - p.Y*s, p.X*s + p.Y*c} }
func (p Pt) norm() Pt            { l := math.Hypot(p.X, p.Y); return Pt{p.X / l, p.Y / l} }
func lerp(a, b Pt, t float64) Pt { return a.add(b.sub(a).mul(t)) }
func perp(p Pt) Pt               { return Pt{-p.Y, p.X} }
func cubic(c [4]Pt, t float64) Pt {
	a, b, d := lerp(c[0], c[1], t), lerp(c[1], c[2], t), lerp(c[2], c[3], t)
	return lerp(lerp(a, b, t), lerp(b, d, t), t)
}

// Shape is one pigment deposit: a closed outline, its colour and how much
// pigment it carries.
type Shape struct {
	Poly    []Pt
	Color   color.NRGBA
	Opacity float64
	Seed    float64
	Solid   bool // opaque gouache body instead of a transparent wash
}

// Palette — pigments the identity paints with.
var (
	Ivory      = color.NRGBA{0xF5, 0xF2, 0xE6, 0xFF}
	WarmWhite  = color.NRGBA{0xFA, 0xF8, 0xF0, 0xFF}
	Moss       = color.NRGBA{0x78, 0x86, 0x4A, 0xFF}
	Teal       = color.NRGBA{0x27, 0x8F, 0x92, 0xFF}
	Terracotta = color.NRGBA{0xC7, 0x7A, 0x50, 0xFF}
	Lime       = color.NRGBA{0xB6, 0xCA, 0x70, 0xFF}
	Coral      = color.NRGBA{0xD9, 0x9B, 0x98, 0xFF}
	Ochre      = color.NRGBA{0xDA, 0xB4, 0x52, 0xFF}
	InkBlue    = color.NRGBA{0x29, 0x4B, 0x59, 0xFF}
	Sky        = color.NRGBA{0x47, 0x6B, 0xB0, 0xFF}
	Forest     = color.NRGBA{0x28, 0x57, 0x3C, 0xFF}
	DeepRed    = color.NRGBA{0xA8, 0x3D, 0x47, 0xFF}
	Charcoal   = color.NRGBA{0x29, 0x28, 0x24, 0xFF}
)

// stroke outlines a band along a spine sampled by at(t), with half-width w(t).
func stroke(n int, at func(t float64) Pt, w func(t float64) float64) []Pt {
	left := make([]Pt, 0, n+1)
	right := make([]Pt, 0, n+1)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		p := at(t)
		dt := 1.0 / float64(n)
		q := at(min(t+dt, 1))
		if t+dt > 1 {
			q = p.add(p.sub(at(t - dt)))
		}
		nrm := perp(q.sub(p).norm())
		hw := w(t)
		left = append(left, p.add(nrm.mul(hw)))
		right = append(right, p.sub(nrm.mul(hw)))
	}
	for i := len(right) - 1; i >= 0; i-- {
		left = append(left, right[i])
	}
	return left
}

// Ribbon is a flowing band — a current of water or smoke — whose width
// breathes along its length and tapers to points.
func Ribbon(spine [4]Pt, width, breath, phase float64) []Pt {
	return stroke(64, func(t float64) Pt { return cubic(spine, t) }, func(t float64) float64 {
		taper := math.Pow(math.Sin(math.Pi*t), 0.55)
		return width / 2 * taper * (1 + breath*math.Sin(t*7.3+phase)*0.5 + breath*math.Sin(t*17.1+phase*1.7)*0.18)
	})
}

// Drop is a teardrop: rounded body, pointed tip in direction dir (radians).
func Drop(c Pt, r, dir float64) []Pt {
	const n = 56
	out := make([]Pt, 0, n)
	for i := range n {
		t := float64(i) / n * 2 * math.Pi
		x := math.Sin(t) * math.Pow(math.Sin(t/2), 1.3)
		y := -math.Cos(t)
		// Local frame: tip at +y·r up; rotate so the tip points along dir.
		p := Pt{x * r, -y * r * 1.15}.rot(dir - math.Pi/2)
		out = append(out, c.add(p))
	}
	return out
}

// Arc is a brushed crescent around c from angle a0 to a1: a pen stroke
// that swells and lifts off, heavier where it begins.
func Arc(c Pt, radius, a0, a1, width, lean float64) []Pt {
	return stroke(56, func(t float64) Pt {
		a := a0 + (a1-a0)*t
		s, co := math.Sincos(a)
		return Pt{c.X + co*radius, c.Y + s*radius}
	}, func(t float64) float64 {
		press := math.Pow(math.Sin(math.Pi*t), 0.6) * (1 + lean*(0.5-t))
		return width / 2 * press
	})
}

// Symbol is Go(sic)'s mark in a 100×100 box: the parentheses of "(sic)" as
// two brush strokes cupping a drop of pigment — the hand that holds the
// material of the work and leaves it as it is.
func Symbol() []Shape {
	return []Shape{
		{Poly: Arc(Pt{74, 50}, 46, math.Pi*0.76, math.Pi*1.22, 15, 1.1), Color: Sky, Opacity: 0.92, Seed: 1},
		{Poly: Arc(Pt{27, 52}, 44, -math.Pi*0.23, math.Pi*0.21, 11, -0.9), Color: Teal, Opacity: 0.9, Seed: 2},
		{Poly: Drop(Pt{50, 57}, 15, -math.Pi*0.42), Color: Ochre, Opacity: 0.95, Seed: 3},
		{Poly: Drop(Pt{49, 62}, 8, -math.Pi*0.45), Color: DeepRed, Opacity: 0.82, Seed: 4},
	}
}

// Bounds returns the bounding box of a polygon.
func Bounds(poly []Pt) (minX, minY, maxX, maxY float64) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	for _, p := range poly {
		minX, minY = math.Min(minX, p.X), math.Min(minY, p.Y)
		maxX, maxY = math.Max(maxX, p.X), math.Max(maxY, p.Y)
	}
	return
}
