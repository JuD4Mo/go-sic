package render

import (
	_ "embed"
	"image"
	"image/color"
	"math"

	"github.com/JuD4Mo/go-sic/internal/brand"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed pigment.kage
var pigmentSrc []byte

var pigmentShader *ebiten.Shader

// Glaze multiplies pigment into what is below, like a transparent watercolour
// layer: out = dst · mix(1, pigment, a).
var Glaze = ebiten.Blend{
	BlendFactorSourceRGB:        ebiten.BlendFactorDestinationColor,
	BlendFactorSourceAlpha:      ebiten.BlendFactorZero,
	BlendFactorDestinationRGB:   ebiten.BlendFactorOneMinusSourceAlpha,
	BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB:           ebiten.BlendOperationAdd,
	BlendOperationAlpha:         ebiten.BlendOperationAdd,
}

// Painter lays brand shapes onto an image as watercolour. It reuses one mask
// the size of the target. Paint once into a cache, never per frame.
type Painter struct {
	mask *ebiten.Image
}

// Paint draws shapes (in layout units) onto dst, scaled by s and offset by
// ox, oy device pixels. glaze multiplies into dst (opaque grounds); without
// it pigments are composited normally (for transparent targets like icons).
func (p *Painter) Paint(dst *ebiten.Image, shapes []brand.Shape, s, ox, oy float64, glaze bool) {
	// dst may be a sub-image (a clip): coordinates stay those of its parent,
	// so the mask spans up to the clip's far corner.
	b := dst.Bounds()
	if p.mask == nil || p.mask.Bounds().Dx() < b.Max.X || p.mask.Bounds().Dy() < b.Max.Y {
		if p.mask != nil {
			p.mask.Deallocate()
		}
		p.mask = ebiten.NewImage(b.Max.X, b.Max.Y)
	}
	for _, sh := range shapes {
		x0, y0, x1, y1 := brand.Bounds(sh.Poly)
		pad := 12 * s
		bx0, by0 := math.Max(x0*s+ox-pad, float64(b.Min.X)), math.Max(y0*s+oy-pad, float64(b.Min.Y))
		bx1, by1 := math.Min(x1*s+ox+pad, float64(b.Max.X)), math.Min(y1*s+oy+pad, float64(b.Max.Y))
		if bx1 <= bx0 || by1 <= by0 {
			continue
		}
		p.mask.Clear()
		var path vector.Path
		for i, pt := range sh.Poly {
			x, y := float32(pt.X*s+ox), float32(pt.Y*s+oy)
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		path.Close()
		fo := &vector.DrawPathOptions{AntiAlias: true}
		fo.ColorScale.ScaleWithColor(color.White)
		vector.FillPath(p.mask, &path, &vector.FillOptions{}, fo)

		v := func(x, y float64) ebiten.Vertex {
			return ebiten.Vertex{DstX: float32(x), DstY: float32(y), SrcX: float32(x), SrcY: float32(y), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
		}
		vs := []ebiten.Vertex{v(bx0, by0), v(bx1, by0), v(bx0, by1), v(bx1, by1)}
		op := &ebiten.DrawTrianglesShaderOptions{}
		op.Images[0] = p.mask
		if glaze {
			op.Blend = Glaze
		}
		c := sh.Color
		op.Uniforms = map[string]any{
			"Color": []float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(sh.Opacity)},
			"Seed":  float32(sh.Seed*3.7 + 1), "Scale": float32(s), "Body": body(sh.Solid),
		}
		dst.DrawTrianglesShader(vs, []uint16{0, 1, 2, 1, 2, 3}, pigmentShader, op)
	}
}

// Dispose frees the mask.
func (p *Painter) Dispose() {
	if p.mask != nil {
		p.mask.Deallocate()
		p.mask = nil
	}
}

// PaintLayers draws a composition: each layer covers what is below unless
// it glazes, and a clipped layer lands only inside its rectangle.
func (p *Painter) PaintLayers(dst *ebiten.Image, layers []brand.Layer, s, ox, oy float64) {
	for _, l := range layers {
		target := dst
		if l.Clip != nil {
			c := l.Clip
			r := image.Rect(int(c[0]*s+ox), int(c[1]*s+oy), int(c[2]*s+ox), int(c[3]*s+oy)).Intersect(dst.Bounds())
			if r.Empty() {
				continue
			}
			target = dst.SubImage(r).(*ebiten.Image)
		}
		p.Paint(target, []brand.Shape{l.Shape}, s, ox, oy, l.Glaze)
	}
}

func body(solid bool) float32 {
	if solid {
		return 1
	}
	return 0
}
