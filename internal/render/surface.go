package render

import (
	"image/color"

	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/hajimehoshi/ebiten/v2"
)

// Ground returns the colour the work sits on: the background, or the ink
// when monochrome output is inverted.
func Ground(s core.Settings) color.NRGBA {
	h := s.Paper
	if s.Invert && s.Color == core.ColorInk {
		h = s.Ink
	}
	r, g, b := core.HexRGB(h)
	return color.NRGBA{uint8(r*255 + 0.5), uint8(g*255 + 0.5), uint8(b*255 + 0.5), 255}
}

var checker *ebiten.Image

// DrawSurface paints the neutral surface the work is shown on: its exact
// background colour, or a quiet checkerboard where it is transparent. No
// texture, no tint: what is seen is what is exported.
func DrawSurface(dst *ebiten.Image, x, y, w, h float32, s core.Settings, cell float32) {
	if !s.Transparent {
		c := Ground(s)
		fill(dst, x, y, w, h, c)
		return
	}
	if checker == nil {
		checker = ebiten.NewImage(2, 2)
		checker.WritePixels([]byte{
			0xFF, 0xFF, 0xFF, 0xFF, 0xE6, 0xE6, 0xE6, 0xFF,
			0xE6, 0xE6, 0xE6, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF,
		})
	}
	sw, sh := w/cell, h/cell
	v := func(dx, dy, sx, sy float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: dx, DstY: dy, SrcX: sx, SrcY: sy, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
	}
	vs := []ebiten.Vertex{v(x, y, 0, 0), v(x+w, y, sw, 0), v(x, y+h, 0, sh), v(x+w, y+h, sw, sh)}
	op := &ebiten.DrawTrianglesOptions{Address: ebiten.AddressRepeat, Filter: ebiten.FilterNearest}
	dst.DrawTriangles(vs, []uint16{0, 1, 2, 1, 2, 3}, checker, op)
}

var whitePix *ebiten.Image

// fill draws a solid rectangle without antialiasing or path work.
func fill(dst *ebiten.Image, x, y, w, h float32, c color.Color) {
	if whitePix == nil {
		whitePix = ebiten.NewImage(1, 1)
		whitePix.Fill(color.White)
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(h))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(whitePix, op)
}

// Fill is fill for other packages.
func Fill(dst *ebiten.Image, x, y, w, h float32, c color.Color) { fill(dst, x, y, w, h, c) }
