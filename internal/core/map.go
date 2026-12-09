package core

import (
	"math"
	"slices"
)

// tone maps a sampled luminance to ink density for the given settings.
type tone struct {
	lo, span float64
	contrast float64
	gamma    float64
	bright   float64
	invert   bool
}

func newTone(c Cells, s Settings) tone {
	lo, hi := float32(0), float32(1)
	if s.AutoLevels && len(c.Lum) > 0 {
		lo, hi = levels(c.Lum)
	}
	span := float64(hi - lo)
	if span < 1e-4 {
		span = 1
	}
	g := s.Gamma
	if g <= 0 {
		g = 1
	}
	return tone{lo: float64(lo), span: span, contrast: max(1+s.Contrast*1.5, 0),
		gamma: g, bright: s.Brightness, invert: s.Invert}
}

// density: dark picture areas take dense ink (or the reverse when inverted).
func (t tone) density(lum float32) float64 {
	l := (float64(lum) - t.lo) / t.span
	l = (l-0.5)*t.contrast + 0.5 + t.bright
	l = math.Pow(clamp01(l), 1/t.gamma)
	if t.invert {
		return l
	}
	return 1 - l
}

// Map applies tone, style and colour settings to sampled cells. fine holds
// the same picture sampled at 2×4 per cell and is only read for braille.
func Map(c Cells, fine Cells, s Settings) Grid {
	n := c.Cols * c.Rows
	g := Grid{Cols: c.Cols, Rows: c.Rows, Style: s.Style,
		Index: make([]int, n), Density: make([]float32, n),
		R: make([]float32, n), G: make([]float32, n), B: make([]float32, n)}
	if n == 0 {
		g.Chars = []rune{' '}
		return g
	}
	t := newTone(c, s)
	d := make([]float64, n)
	for i := range n {
		d[i] = t.density(c.Lum[i])
		g.Density[i] = float32(d[i])
	}

	switch s.Style {
	case StyleBraille:
		mapBraille(&g, fine, t, s.Dither)
	case StyleDots:
		g.Chars = dotChars()
		g.Blank = DotLevels - 1
		quantize(d, c.Cols, c.Rows, DotLevels, s.Dither, g.Index)
	default:
		g.Style = StyleGlyphs
		chars := s.Chars()
		quantize(d, c.Cols, c.Rows, len(chars), s.Dither, g.Index)
		g.Chars = chars
		g.Blank = slices.Index(chars, ' ')
		if s.Edges {
			traceEdges(&g, d, c.Aspect, s.EdgeAmount)
		}
	}
	colour(&g, c, s)
	return g
}

// quantize turns densities into level indices (0 = densest) with the chosen
// dither, writing into out.
func quantize(d []float64, w, h, levels int, method Dither, out []int) {
	last := float64(levels - 1)
	if levels < 2 {
		clear(out)
		return
	}
	switch method {
	case DitherBayer:
		for y := range h {
			for x := range w {
				i := y*w + x
				v := (1 - d[i]) * last
				out[i] = int(min(max(math.Floor(v+bayer4[y%4][x%4]), 0), last))
			}
		}
	case DitherFloyd, DitherAtkinson:
		buf := make([]float64, len(d))
		for i, v := range d {
			buf[i] = (1 - v) * last
		}
		for y := range h {
			// Serpentine scan keeps the error from streaking one way.
			ltr := y%2 == 0
			for k := range w {
				x := k
				if !ltr {
					x = w - 1 - k
				}
				i := y*w + x
				q := min(max(math.Round(buf[i]), 0), last)
				out[i] = int(q)
				e := buf[i] - q
				dx := 1
				if !ltr {
					dx = -1
				}
				add := func(xx, yy int, f float64) {
					if xx >= 0 && xx < w && yy < h {
						buf[yy*w+xx] += e * f
					}
				}
				if method == DitherFloyd {
					add(x+dx, y, 7.0/16)
					add(x-dx, y+1, 3.0/16)
					add(x, y+1, 5.0/16)
					add(x+dx, y+1, 1.0/16)
				} else {
					// Atkinson spreads only 3/4 of the error: crisper, airier.
					add(x+dx, y, 1.0/8)
					add(x+2*dx, y, 1.0/8)
					add(x-dx, y+1, 1.0/8)
					add(x, y+1, 1.0/8)
					add(x+dx, y+1, 1.0/8)
					add(x, y+2, 1.0/8)
				}
			}
		}
	default:
		for i, v := range d {
			out[i] = int(math.Round((1 - v) * last))
		}
	}
}

// bayer4 thresholds, centred so the average shift is zero.
var bayer4 = func() [4][4]float64 {
	m := [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}
	for y := range 4 {
		for x := range 4 {
			m[y][x] = (m[y][x] + 0.5) / 16
		}
	}
	return m
}()

// Edge strokes, in the order traceEdges indexes them.
var edgeRunes = []rune{'-', '\\', '|', '/'}

// traceEdges replaces cells on strong contours with a stroke that follows the
// contour's direction. Strokes are appended to the glyph set if missing.
func traceEdges(g *Grid, d []float64, aspect, amount float64) {
	if aspect <= 0 {
		aspect = 2
	}
	idx := make([]int, len(edgeRunes))
	for k, r := range edgeRunes {
		if j := slices.Index(g.Chars, r); j >= 0 {
			idx[k] = j
		} else {
			g.Chars = append(g.Chars, r)
			idx[k] = len(g.Chars) - 1
		}
	}
	w, h := g.Cols, g.Rows
	at := func(x, y int) float64 {
		return d[min(max(y, 0), h-1)*w+min(max(x, 0), w-1)]
	}
	thr := 0.6 - 0.52*clamp01(amount)
	for y := range h {
		for x := range w {
			gx := (at(x+1, y-1) + 2*at(x+1, y) + at(x+1, y+1)) - (at(x-1, y-1) + 2*at(x-1, y) + at(x-1, y+1))
			gy := (at(x-1, y+1) + 2*at(x, y+1) + at(x+1, y+1)) - (at(x-1, y-1) + 2*at(x, y-1) + at(x+1, y-1))
			gy /= aspect // a row step is taller than a column step
			mag := math.Hypot(gx, gy) / 4
			if mag < thr {
				continue
			}
			// The contour runs across the gradient.
			a := math.Atan2(gx, -gy)
			if a < 0 {
				a += math.Pi
			}
			k := int(math.Round(a/(math.Pi/4))) % 4
			i := y*w + x
			g.Index[i] = idx[k]
			g.Density[i] = float32(max(float64(g.Density[i]), min(mag*1.5, 1)))
		}
	}
}

func dotChars() []rune {
	dc := []rune(DotChars)
	out := make([]rune, DotLevels)
	for i := range DotLevels {
		out[i] = dc[i*(len(dc)-1)/(DotLevels-1)]
	}
	return out
}

// braille dot bit for sub-cell (x 0..1, y 0..3), Unicode order.
var brailleBit = [4][2]int{{0, 3}, {1, 4}, {2, 5}, {6, 7}}

func mapBraille(g *Grid, fine Cells, t tone, method Dither) {
	runes := make([]rune, 256)
	for i := range runes {
		runes[i] = rune(0x2800 + i)
	}
	g.Chars, g.Blank = runes, 0
	if fine.Cols != g.Cols*2 || fine.Rows != g.Rows*4 {
		return // no fine sample: every cell stays blank
	}
	fd := make([]float64, len(fine.Lum))
	for i, l := range fine.Lum {
		fd[i] = t.density(l)
	}
	if method == DitherNone {
		method = DitherFloyd // a hard threshold looks like a stencil, not ink
	}
	on := make([]int, len(fd))
	quantize(fd, fine.Cols, fine.Rows, 2, method, on) // 0 = ink, 1 = paper
	for cy := range g.Rows {
		for cx := range g.Cols {
			bits := 0
			for sy := range 4 {
				for sx := range 2 {
					if on[(cy*4+sy)*fine.Cols+cx*2+sx] == 0 {
						bits |= 1 << brailleBit[sy][sx]
					}
				}
			}
			g.Index[cy*g.Cols+cx] = bits
		}
	}
}

func colour(g *Grid, c Cells, s Settings) {
	inkR, inkG, inkB := hexRGB(s.Ink)
	sat := max(s.Saturation, 0)
	for i := range g.Index {
		if s.Color != ColorSource {
			g.R[i], g.G[i], g.B[i] = inkR, inkG, inkB
			continue
		}
		if sat == 1 { // exact: the picture's own colour
			g.R[i], g.G[i], g.B[i] = c.R[i], c.G[i], c.B[i]
			continue
		}
		r, gg, b := float64(c.R[i]), float64(c.G[i]), float64(c.B[i])
		y := 0.2126*r + 0.7152*gg + 0.0722*b
		g.R[i] = float32(clamp01(y + (r-y)*sat))
		g.G[i] = float32(clamp01(y + (gg-y)*sat))
		g.B[i] = float32(clamp01(y + (b-y)*sat))
	}
}
