package render

import (
	_ "embed"
	"fmt"
	"image/color"
	"math"

	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/hajimehoshi/ebiten/v2"
)

var (
	//go:embed paper.kage
	paperSrc []byte
	//go:embed wash.kage
	washSrc []byte

	paperShader, washShader *ebiten.Shader
)

// Init compiles the shaders. Call once, from the game loop's goroutine.
func Init() error {
	var err error
	if paperShader, err = ebiten.NewShader(paperSrc); err != nil {
		return fmt.Errorf("paper: %w", err)
	}
	if washShader, err = ebiten.NewShader(washSrc); err != nil {
		return fmt.Errorf("wash: %w", err)
	}
	if pigmentShader, err = ebiten.NewShader(pigmentSrc); err != nil {
		return fmt.Errorf("pigment: %w", err)
	}
	return nil
}

// Paper describes how a sheet of paper is drawn.
type Paper struct {
	Color color.Color
	Seed  float32
	Grain float32 // 0..1
	Edge  float32 // deckle width in device pixels, 0 for a clean edge
	Scale float32 // device pixels per layout pixel
}

// DrawPaper fills the rectangle x, y, w, h of dst with textured paper.
func DrawPaper(dst *ebiten.Image, x, y, w, h float32, p Paper) {
	r, g, b, a := p.Color.RGBA()
	cr, cg, cb, ca := float32(r)/0xffff, float32(g)/0xffff, float32(b)/0xffff, float32(a)/0xffff
	if ca > 0 { // shader wants straight colour; RGBA() is premultiplied
		cr, cg, cb = cr/ca, cg/ca, cb/ca
	}
	v := func(dx, dy, sx, sy float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: dx, DstY: dy, SrcX: sx, SrcY: sy, ColorR: cr, ColorG: cg, ColorB: cb, ColorA: ca}
	}
	vs := []ebiten.Vertex{v(x, y, 0, 0), v(x+w, y, w, 0), v(x, y+h, 0, h), v(x+w, y+h, w, h)}
	op := &ebiten.DrawTrianglesShaderOptions{}
	scale := p.Scale
	if scale <= 0 {
		scale = 1
	}
	op.Uniforms = map[string]any{
		"Seed": p.Seed, "Size": []float32{w, h}, "Edge": p.Edge, "Grain": p.Grain, "Scale": scale,
	}
	dst.DrawTrianglesShader(vs, []uint16{0, 1, 2, 1, 2, 3}, paperShader, op)
}

// Canvas renders grids into a transparent sheet of glyphs, reusing its
// vertex buffers and texture between frames.
type Canvas struct {
	sheet *ebiten.Image
	verts []ebiten.Vertex
	idx   []uint32
	wash  Wash
}

// Sheet returns the last rendered glyph sheet.
func (c *Canvas) Sheet() *ebiten.Image { return c.sheet }

// Render draws g with atlas into the canvas sheet. reveal runs 0..1 to fade
// glyphs in, each cell on its own beat; pass 1 for a settled image.
func (c *Canvas) Render(g core.Grid, s core.Settings, a *Atlas, reveal float64) *ebiten.Image {
	w := int(math.Ceil(float64(g.Cols) * a.CellW))
	h := int(math.Ceil(float64(g.Rows) * a.CellH))
	if c.sheet == nil || c.sheet.Bounds().Dx() != w || c.sheet.Bounds().Dy() != h {
		if c.sheet != nil {
			c.sheet.Deallocate()
		}
		c.sheet = ebiten.NewImage(max(w, 1), max(h, 1))
	}
	c.sheet.Clear()
	c.wash.Draw(c.sheet, g, s, 0, 0, float64(w), float64(h), reveal, 1)
	DrawGrid(c.sheet, g, s, a, 0, 0, 1, reveal, &c.verts, &c.idx)
	return c.sheet
}

// DrawGrid emits one quad per inked cell into dst, with the grid's top-left
// at ox, oy. scale stretches the atlas cell size; verts and idx are reusable.
func DrawGrid(dst *ebiten.Image, g core.Grid, s core.Settings, a *Atlas, ox, oy, scale, reveal float64,
	verts *[]ebiten.Vertex, idx *[]uint32) {
	vs, is := (*verts)[:0], (*idx)[:0]
	cw, ch := a.CellW*scale, a.CellH*scale
	blank := g.Blank
	paperR, paperG, paperB := core.HexRGB(s.Paper)
	pigment := min(max(s.Pigment, 0), 1)

	for y := range g.Rows {
		for x := range g.Cols {
			i := y*g.Cols + x
			gi := g.Index[i]
			if gi == blank {
				continue
			}
			alpha := 1.0
			// Pigment density drifts in soft patches, like a wash drying unevenly.
			alpha -= pigment * 0.45 * valueNoise(float64(x)*0.11, float64(y)*0.21)
			if reveal < 1 {
				delay := 0.6 * (hash2(x, y)*0.55 + float64(y)/float64(g.Rows)*0.45)
				alpha *= smoothstep(delay, delay+0.35, reveal)
				if alpha <= 0 {
					continue
				}
			}
			r, gg, b := g.R[i], g.G[i], g.B[i]
			if s.Invert && s.Color == core.ColorInk {
				r, gg, b = paperR, paperG, paperB
			}
			src := a.rects[gi]
			fx, fy := ox+float64(x)*cw, oy+float64(y)*ch
			x0, y0 := float32(fx), float32(fy)
			x1, y1 := float32(fx+float64(src.Dx())*scale), float32(fy+float64(src.Dy())*scale)
			sx0, sy0, sx1, sy1 := float32(src.Min.X), float32(src.Min.Y), float32(src.Max.X), float32(src.Max.Y)
			base := uint32(len(vs))
			al := float32(alpha)
			vs = append(vs,
				ebiten.Vertex{DstX: x0, DstY: y0, SrcX: sx0, SrcY: sy0, ColorR: r, ColorG: gg, ColorB: b, ColorA: al},
				ebiten.Vertex{DstX: x1, DstY: y0, SrcX: sx1, SrcY: sy0, ColorR: r, ColorG: gg, ColorB: b, ColorA: al},
				ebiten.Vertex{DstX: x0, DstY: y1, SrcX: sx0, SrcY: sy1, ColorR: r, ColorG: gg, ColorB: b, ColorA: al},
				ebiten.Vertex{DstX: x1, DstY: y1, SrcX: sx1, SrcY: sy1, ColorR: r, ColorG: gg, ColorB: b, ColorA: al},
			)
			is = append(is, base, base+1, base+2, base+1, base+2, base+3)
		}
	}
	*verts, *idx = vs, is
	if len(is) == 0 {
		return
	}
	op := &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear}
	dst.DrawTriangles32(vs, is, a.Img, op)
}

func smoothstep(e0, e1, x float64) float64 {
	t := min(max((x-e0)/(e1-e0), 0), 1)
	return t * t * (3 - 2*t)
}

func hash2(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return float64(h^(h>>16)) / float64(math.MaxUint32)
}

func valueNoise(x, y float64) float64 {
	xi, yi := math.Floor(x), math.Floor(y)
	fx, fy := x-xi, y-yi
	ux, uy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	a := hash2(int(xi), int(yi))
	b := hash2(int(xi)+1, int(yi))
	c := hash2(int(xi), int(yi)+1)
	d := hash2(int(xi)+1, int(yi)+1)
	return (a*(1-ux)+b*ux)*(1-uy) + (c*(1-ux)+d*ux)*uy
}
