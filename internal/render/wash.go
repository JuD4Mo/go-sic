package render

import (
	"math"

	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/hajimehoshi/ebiten/v2"
)

// Wash paints the watercolour field that sits under the glyphs: each cell's
// colour at a strength that follows its ink density, blurred by upscaling a
// one-texel-per-cell image, then bled and granulated by wash.kage.
type Wash struct {
	small, field *ebiten.Image
	pix          []byte
}

// Draw lays the wash over the rectangle ox, oy, w, h of dst. scale is device
// pixels per layout pixel, so the texture keeps its size across exports.
func (ws *Wash) Draw(dst *ebiten.Image, g core.Grid, s core.Settings, ox, oy, w, h, reveal, scale float64) {
	if s.Wash <= 0.01 || g.Cols == 0 || g.Rows == 0 {
		return
	}
	if ws.small == nil || ws.small.Bounds().Dx() != g.Cols || ws.small.Bounds().Dy() != g.Rows {
		if ws.small != nil {
			ws.small.Deallocate()
		}
		ws.small = ebiten.NewImage(g.Cols, g.Rows)
	}
	n := g.Cols * g.Rows
	if cap(ws.pix) < n*4 {
		ws.pix = make([]byte, n*4)
	}
	pix := ws.pix[:n*4]
	pr, pg, pb := core.HexRGB(s.Paper)
	strength := math.Min(s.Wash, 1) * 0.85 * smoothstep(0, 1, reveal)
	for i := range n {
		r, gg, b := g.R[i], g.G[i], g.B[i]
		if s.Invert && s.Color == core.ColorInk {
			r, gg, b = pr, pg, pb
		}
		a := float32(math.Pow(float64(g.Density[i]), 1.15) * strength)
		// WritePixels takes premultiplied alpha.
		pix[i*4] = uint8(r * a * 255)
		pix[i*4+1] = uint8(gg * a * 255)
		pix[i*4+2] = uint8(b * a * 255)
		pix[i*4+3] = uint8(a * 255)
	}
	ws.small.WritePixels(pix)

	fw, fh := max(int(math.Ceil(w)), 1), max(int(math.Ceil(h)), 1)
	if ws.field == nil || ws.field.Bounds().Dx() != fw || ws.field.Bounds().Dy() != fh {
		if ws.field != nil {
			ws.field.Deallocate()
		}
		ws.field = ebiten.NewImage(fw, fh)
	}
	ws.field.Clear()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(fw)/float64(g.Cols), float64(fh)/float64(g.Rows))
	ws.field.DrawImage(ws.small, op)

	x0, y0, x1, y1 := float32(ox), float32(oy), float32(ox+w), float32(oy+h)
	sw, sh := float32(fw), float32(fh)
	vs := []ebiten.Vertex{
		{DstX: x0, DstY: y0, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x1, DstY: y0, SrcX: sw, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x0, DstY: y1, SrcX: 0, SrcY: sh, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x1, DstY: y1, SrcX: sw, SrcY: sh, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}
	sop := &ebiten.DrawTrianglesShaderOptions{}
	sop.Images[0] = ws.field
	sop.Uniforms = map[string]any{"Scale": float32(max(scale, 0.01)), "Seed": float32(5)}
	dst.DrawTrianglesShader(vs, []uint16{0, 1, 2, 1, 2, 3}, washShader, sop)
}

// Dispose frees the wash textures.
func (ws *Wash) Dispose() {
	for _, im := range []*ebiten.Image{ws.small, ws.field} {
		if im != nil {
			im.Deallocate()
		}
	}
	ws.small, ws.field = nil, nil
}
