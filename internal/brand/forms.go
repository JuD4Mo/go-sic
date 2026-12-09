package brand

import "math"

// The forms below are the identity's vocabulary after the botanical phase:
// solid masses with ambiguous silhouettes, crescents whose horns turn from
// pointed to round, lenses, broad bands, discs. They are meant to be placed
// by hand into compositions, not scattered.

// Blob is a closed mass around c: a circle of radius r whose edge swells
// and recedes in a few slow lobes. squash flattens it along angle rot.
func Blob(c Pt, r float64, lobes []float64, phase, squash, rot float64) []Pt {
	const n = 160
	out := make([]Pt, 0, n)
	for i := range n {
		t := float64(i) / n * 2 * math.Pi
		k := 1.0
		for j, a := range lobes {
			f := float64(j + 2)
			k += a * math.Sin(f*t+phase*(1+float64(j)*0.7))
		}
		p := Pt{math.Cos(t) * r * k, math.Sin(t) * r * k * squash}
		out = append(out, c.add(p.rot(rot)))
	}
	return out
}

// Disc is a circle.
func Disc(c Pt, r float64) []Pt { return Blob(c, r, nil, 0, 1, 0) }

// Crescent is a moon of radius r around c, its back facing angle dir. bite
// (0..1) is how deep the inner curve cuts: the horns end in points, the
// back stays round.
func Crescent(c Pt, r, dir, bite float64) []Pt {
	const n = 80
	out := make([]Pt, 0, 2*n+2)
	// Outer back: a half circle.
	for i := 0; i <= n; i++ {
		t := -math.Pi/2 + math.Pi*float64(i)/n
		out = append(out, Pt{math.Cos(t) * r, math.Sin(t) * r})
	}
	// Inner curve: a half ellipse back between the horns.
	k := 1 - 2*bite
	for i := n; i >= 0; i-- {
		t := -math.Pi/2 + math.Pi*float64(i)/n
		out = append(out, Pt{math.Cos(t) * r * k, math.Sin(t) * r})
	}
	for i := range out {
		out[i] = c.add(out[i].rot(dir))
	}
	return out
}

// Lens is a pointed oval from a to b, width w at its widest; swell moves the
// widest point toward b (positive) or a (negative).
func Lens(a, b Pt, w, swell float64) []Pt {
	return stroke(72, func(t float64) Pt { return lerp(a, b, t) }, func(t float64) float64 {
		u := math.Pow(t, math.Exp(-swell))
		return w / 2 * math.Sin(math.Pi*u)
	})
}

// Band is a broad current along a cubic spine with rounded, not pointed,
// ends: width holds, then eases off over the last tenth.
func Band(spine [4]Pt, width float64) []Pt {
	return stroke(96, func(t float64) Pt { return cubic(spine, t) }, func(t float64) float64 {
		e := math.Min(1, math.Min(t, 1-t)*10)
		return width / 2 * math.Sqrt(math.Max(e, 0)) * (0.92 + 0.08*math.Sin(t*5))
	})
}

// Line is a thin pen line along a spine, swelling slightly at its middle.
func Line(spine [4]Pt, width float64) []Pt {
	return stroke(96, func(t float64) Pt { return cubic(spine, t) }, func(t float64) float64 {
		return width / 2 * (0.4 + 0.6*math.Pow(math.Sin(math.Pi*t), 0.5))
	})
}

// Layer is one step of a composition: a shape, and optionally a clip
// rectangle (in layout units) that limits where it lands — drawing a shape
// again inside a clip is how two forms weave over and under each other.
type Layer struct {
	Shape
	Clip  *[4]float64 // x0, y0, x1, y1; nil for none
	Glaze bool        // multiply into what is below instead of covering it
}

// Hero is the welcome composition in a 1000×1000 box. A sun made of
// characters sits half hidden behind a dark mass; a terracotta crescent
// cups the mass; a teal current runs over the mass and under the crescent,
// so the three forms interlace; a coral lens glazes the current; a lime
// seed, a deep red note and one pen line keep the rhythm. Composed, not
// generated. It returns the pigment layers and the outline of the glyph sun,
// which the app fills with type (drawn before the layers).
func Hero() (layers []Layer, sun []Pt) {
	mass := Blob(Pt{575, 560}, 270, []float64{0.07, 0.05, 0.025}, 0.6, 0.92, -0.35)
	current := Band([4]Pt{{40, 560}, {300, 700}, {620, 900}, {1060, 700}}, 112)
	crescent := Crescent(Pt{330, 420}, 225, math.Pi*1.12, 0.36)
	layers = []Layer{
		{Shape: Shape{Poly: mass, Color: InkBlue, Opacity: 1, Seed: 2, Solid: true}},
		// Over the mass...
		{Shape: Shape{Poly: current, Color: Teal, Opacity: 1, Seed: 4, Solid: true}},
		// ...and under the crescent.
		{Shape: Shape{Poly: crescent, Color: Terracotta, Opacity: 1, Seed: 3, Solid: true}},
		{Shape: Shape{Poly: Lens(Pt{690, 990}, Pt{975, 640}, 150, 0.4), Color: Coral, Opacity: 0.9, Seed: 5}, Glaze: true},
		{Shape: Shape{Poly: Drop(Pt{880, 880}, 40, -math.Pi*0.3), Color: Lime, Opacity: 1, Seed: 6, Solid: true}},
		{Shape: Shape{Poly: Disc(Pt{842, 640}, 30), Color: DeepRed, Opacity: 1, Seed: 7, Solid: true}},
		{Shape: Shape{Poly: Line([4]Pt{{140, 140}, {420, 60}, {640, 150}, {960, 60}}, 7), Color: Charcoal, Opacity: 1, Seed: 8, Solid: true}},
	}
	return layers, Disc(Pt{770, 285}, 170)
}

// Inside reports whether p is inside the closed polygon poly.
func Inside(poly []Pt, p Pt) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

// EdgeDistance is the distance from p to the polygon's outline.
func EdgeDistance(poly []Pt, p Pt) float64 {
	d := math.Inf(1)
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[j], poly[i]
		ab := b.sub(a)
		t := math.Max(0, math.Min(1, (p.sub(a).X*ab.X+p.sub(a).Y*ab.Y)/(ab.X*ab.X+ab.Y*ab.Y)))
		q := a.add(ab.mul(t))
		d = math.Min(d, math.Hypot(p.X-q.X, p.Y-q.Y))
	}
	return d
}
