package core

import (
	"image"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// Cells holds a picture averaged down to one sample per cell. It only
// changes when the picture or the column count changes; every tone or colour
// tweak re-maps these samples, which costs microseconds, not a resample.
type Cells struct {
	Cols, Rows int
	Lum        []float32 // 0 = black, 1 = white
	R, G, B    []float32 // 0..1, straight (not premultiplied) colour
	// Aspect is a cell's height over its width on screen; edge directions
	// need it to read slopes as the eye sees them. 0 means 2.
	Aspect float64
}

// RowsFor returns how many glyph rows keep the picture's proportions when
// each cell is cellW×cellH pixels.
func RowsFor(imgW, imgH, cols int, cellW, cellH float64) int {
	if imgW <= 0 || imgH <= 0 || cols <= 0 || cellW <= 0 || cellH <= 0 {
		return 0
	}
	rows := int(math.Round(float64(cols) * float64(imgH) / float64(imgW) * cellW / cellH))
	return max(rows, 1)
}

// Sample box-averages img into cols×rows cells, in parallel by row.
// Transparent pixels count as bare paper (white).
func Sample(img *image.NRGBA, cols, rows int) Cells {
	n := cols * rows
	c := Cells{Cols: cols, Rows: rows,
		Lum: make([]float32, n), R: make([]float32, n), G: make([]float32, n), B: make([]float32, n)}
	if n == 0 {
		return c
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	workers := min(runtime.GOMAXPROCS(0), rows)
	var wg sync.WaitGroup
	next := make(chan int, rows)
	for y := range rows {
		next <- y
	}
	close(next)
	for range workers {
		wg.Go(func() {
			for cy := range next {
				y0 := b.Min.Y + cy*h/rows
				y1 := max(b.Min.Y+(cy+1)*h/rows, y0+1)
				for cx := range cols {
					x0 := b.Min.X + cx*w/cols
					x1 := max(b.Min.X+(cx+1)*w/cols, x0+1)
					var sr, sg, sb, cnt float64
					for y := y0; y < y1 && y < b.Max.Y; y++ {
						off := img.PixOffset(x0, y)
						for x := x0; x < x1 && x < b.Max.X; x++ {
							p := img.Pix[off : off+4 : off+4]
							a := float64(p[3]) / 255
							// Composite over white paper.
							sr += float64(p[0])/255*a + (1 - a)
							sg += float64(p[1])/255*a + (1 - a)
							sb += float64(p[2])/255*a + (1 - a)
							cnt++
							off += 4
						}
					}
					i := cy*cols + cx
					if cnt == 0 {
						c.R[i], c.G[i], c.B[i], c.Lum[i] = 1, 1, 1, 1
						continue
					}
					r, g, bl := sr/cnt, sg/cnt, sb/cnt
					c.R[i], c.G[i], c.B[i] = float32(r), float32(g), float32(bl)
					c.Lum[i] = float32(0.2126*r + 0.7152*g + 0.0722*bl)
				}
			}
		})
	}
	wg.Wait()
	return c
}

// Grid is the finished composition: one glyph and one colour per cell.
type Grid struct {
	Cols, Rows int
	Style      Style
	// Chars is the glyph set Index points into. For glyphs it is the ramp
	// (densest first) plus contour strokes; for dots, stand-ins per size; for
	// braille, all 256 patterns indexed by their dot bits.
	Chars   []rune
	Blank   int       // index of the empty glyph, drawn as nothing
	Index   []int     // per cell
	Density []float32 // per cell, 0 (paper) .. 1 (full ink), after tone
	R, G, B []float32 // per cell colour, 0..1
}

// Glyph returns the rune at cell (x, y).
func (g Grid) Glyph(x, y int) rune { return g.Chars[g.Index[y*g.Cols+x]] }

// Text returns the grid as plain text, one line per row, trailing blanks trimmed.
func (g Grid) Text() string {
	var sb strings.Builder
	sb.Grow((g.Cols + 1) * g.Rows * 2)
	line := make([]rune, g.Cols)
	blank := " "
	if g.Blank >= 0 && g.Blank < len(g.Chars) {
		blank += string(g.Chars[g.Blank])
	}
	for y := range g.Rows {
		for x := range g.Cols {
			line[x] = g.Glyph(x, y)
		}
		sb.WriteString(strings.TrimRight(string(line), blank))
		sb.WriteByte('\n')
	}
	return sb.String()
}

// levels returns the 1st and 99th percentile, ignoring stray outliers.
func levels(l []float32) (lo, hi float32) {
	s := slices.Clone(l)
	slices.Sort(s)
	return s[len(s)/100], s[len(s)-1-len(s)/100]
}

func clamp01(v float64) float64 { return math.Min(math.Max(v, 0), 1) }

// hexRGB parses "#RRGGBB"; anything else is charcoal.
func hexRGB(h string) (r, g, b float32) {
	h = strings.TrimPrefix(h, "#")
	if len(h) != 6 {
		return 0x29 / 255.0, 0x28 / 255.0, 0x24 / 255.0
	}
	var v [3]float32
	for i := range 3 {
		var x int
		for _, ch := range h[i*2 : i*2+2] {
			x <<= 4
			switch {
			case ch >= '0' && ch <= '9':
				x |= int(ch - '0')
			case ch >= 'a' && ch <= 'f':
				x |= int(ch-'a') + 10
			case ch >= 'A' && ch <= 'F':
				x |= int(ch-'A') + 10
			}
		}
		v[i] = float32(x) / 255
	}
	return v[0], v[1], v[2]
}

// HexRGB exposes hex parsing to the renderer.
func HexRGB(h string) (r, g, b float32) { return hexRGB(h) }
