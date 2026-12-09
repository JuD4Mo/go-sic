// Package sample paints a small procedural composition so a first visit has
// something to transform: ribbons of wash, a low sun and a leaf, in the
// Go(sic) palette. No third-party imagery is involved.
package sample

import (
	"image"
	"math"
	"runtime"
	"sync"
)

type rgb struct{ r, g, b float64 }

func hex(v uint32) rgb {
	return rgb{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}
}

var (
	paper      = hex(0xF5F2E6)
	moss       = hex(0x78864A)
	teal       = hex(0x278F92)
	terracotta = hex(0xC77A50)
	lime       = hex(0xB6CA70)
	coral      = hex(0xD99B98)
	ochre      = hex(0xDAB452)
	ink        = hex(0x294B59)
	forest     = hex(0x28573C)
)

// Painting returns a w×h picture.
func Painting(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	var wg sync.WaitGroup
	rows := make(chan int, h)
	for y := range h {
		rows <- y
	}
	close(rows)
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for y := range rows {
				for x := range w {
					c := shade(float64(x)/float64(w), float64(y)/float64(h), float64(w)/float64(h))
					o := img.PixOffset(x, y)
					img.Pix[o] = uint8(clamp(c.r) * 255)
					img.Pix[o+1] = uint8(clamp(c.g) * 255)
					img.Pix[o+2] = uint8(clamp(c.b) * 255)
					img.Pix[o+3] = 255
				}
			}
		})
	}
	wg.Wait()
	return img
}

// glaze lays a transparent wash of c over base with strength a, the way
// watercolour layers darken rather than cover.
func glaze(base, c rgb, a float64) rgb {
	a = clamp(a)
	return rgb{
		base.r * (1 - a + a*c.r),
		base.g * (1 - a + a*c.g),
		base.b * (1 - a + a*c.b),
	}
}

func shade(u, v, aspect float64) rgb {
	x := u * aspect
	col := paper
	n := fbm(x*3, v*3)

	// Low sun, upper right, with a soft bled edge.
	if d := math.Hypot(x-aspect*0.72, v-0.3); d < 0.2 {
		col = glaze(col, ochre, 0.85*smooth(0.2, 0.15+0.03*n, d))
		col = glaze(col, terracotta, 0.6*smooth(0.13, 0.04, d))
	}

	// Three ribbons of wash crossing the sheet like a slow phrase.
	ribbons := []struct {
		c           rgb
		y, amp, fr  float64
		width, dens float64
	}{
		{teal, 0.62, 0.09, 2.1, 0.07, 0.75},
		{moss, 0.72, 0.07, 1.6, 0.09, 0.8},
		{coral, 0.55, 0.12, 2.7, 0.035, 0.7},
		{lime, 0.82, 0.05, 3.3, 0.06, 0.65},
		{ink, 0.9, 0.04, 1.2, 0.05, 0.9},
	}
	for i, r := range ribbons {
		center := r.y + r.amp*math.Sin(x*r.fr+float64(i)*1.7) + 0.03*(n-0.5)
		d := math.Abs(v - center)
		edge := r.width * (0.75 + 0.5*fbm(x*6+float64(i)*9, v*2))
		col = glaze(col, r.c, r.dens*smooth(edge, edge*0.55, d))
	}

	// A leaf on a stem, upper left: pointed tips, soft belly.
	lx, ly := (x-aspect*0.24)/0.22, (v-0.3)/0.22
	ca, sa := math.Cos(-0.6), math.Sin(-0.6)
	px, py := lx*ca-ly*sa, lx*sa+ly*ca
	if px > -1 && px < 1 {
		half := 0.38 * math.Pow(1-px*px, 0.8) * (1 + 0.15*math.Sin(px*3))
		if d := math.Abs(py) - half; d < 0.02 {
			col = glaze(col, forest, 0.78*smooth(0.02, -0.04, d))
			if math.Abs(py) < 0.012 { // midrib
				col = glaze(col, lime, 0.6)
			}
		}
	}
	if px <= -1 && px > -1.5 && math.Abs(py+0.08*(px+1)) < 0.015 {
		col = glaze(col, forest, 0.7)
	}

	// Granulation: pigment settles in the paper's tooth.
	g := fbm(x*60, v*60)
	return glaze(col, rgb{0.9, 0.88, 0.82}, 0.08*g)
}

func smooth(e0, e1, x float64) float64 {
	t := clamp((x - e0) / (e1 - e0))
	return t * t * (3 - 2*t)
}

func clamp(v float64) float64 { return math.Min(math.Max(v, 0), 1) }

func hash(x, y float64) float64 {
	return frac(math.Sin(x*127.1+y*311.7) * 43758.5453)
}

func frac(v float64) float64 { return v - math.Floor(v) }

func noise(x, y float64) float64 {
	xi, yi := math.Floor(x), math.Floor(y)
	fx, fy := x-xi, y-yi
	ux, uy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	a, b := hash(xi, yi), hash(xi+1, yi)
	c, d := hash(xi, yi+1), hash(xi+1, yi+1)
	return (a*(1-ux)+b*ux)*(1-uy) + (c*(1-ux)+d*ux)*uy
}

func fbm(x, y float64) float64 {
	v, amp := 0.0, 0.5
	for range 4 {
		v += amp * noise(x, y)
		x, y = x*2.03+17, y*2.03+9
		amp *= 0.5
	}
	return v
}
