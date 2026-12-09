// Package render draws a core.Grid on the GPU: glyphs come from an atlas
// texture and every cell is one textured, tinted quad. Thousands of cells
// cost one draw call.
package render

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Atlas is a texture holding each glyph of a ramp, white on transparent,
// in fixed-size monospace cells.
type Atlas struct {
	Img          *ebiten.Image
	CellW, CellH float64
	Size         float64
	chars        string
	rects        []image.Rectangle // per ramp index
}

const atlasPerRow = 16

// CellAspect returns cell height / width for a face source, independent of size.
func CellAspect(src *text.GoTextFaceSource) float64 {
	w, h := cellSize(src, 100)
	return h / w
}

// Advance100 is the glyph advance at a 100 px font size; advance scales
// linearly, so size = 100 * wantedAdvance / Advance100.
func Advance100(src *text.GoTextFaceSource) float64 {
	w, _ := cellSize(src, 100)
	return w
}

func cellSize(src *text.GoTextFaceSource, size float64) (w, h float64) {
	face := &text.GoTextFace{Source: src, Size: size}
	w = text.Advance("M", face)
	m := face.Metrics()
	h = m.HAscent + m.HDescent
	return w, h
}

// NewAtlas rasterises chars at size pixels.
func NewAtlas(src *text.GoTextFaceSource, size float64, chars []rune) *Atlas {
	cw, ch := cellSize(src, size)
	cols := min(len(chars), atlasPerRow)
	rows := (len(chars) + atlasPerRow - 1) / atlasPerRow
	// One pixel of padding around each cell keeps linear filtering from
	// bleeding a neighbour's edge into a glyph.
	pw, ph := int(math.Ceil(cw))+2, int(math.Ceil(ch))+2
	img := ebiten.NewImage(max(cols*pw, 1), max(rows*ph, 1))

	face := &text.GoTextFace{Source: src, Size: size}
	a := &Atlas{Img: img, CellW: cw, CellH: ch, Size: size, chars: string(chars),
		rects: make([]image.Rectangle, len(chars))}
	for i, r := range chars {
		x, y := (i%atlasPerRow)*pw+1, (i/atlasPerRow)*ph+1
		a.rects[i] = image.Rect(x, y, x+int(math.Ceil(cw)), y+int(math.Ceil(ch)))
		if r == ' ' {
			continue
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(x), float64(y))
		op.ColorScale.ScaleWithColor(color.White)
		text.Draw(img, string(r), face, op)
	}
	return a
}

// Matches reports whether the atlas already holds chars at size.
func (a *Atlas) Matches(chars []rune, size float64) bool {
	return a != nil && a.chars == string(chars) && a.Size == size
}

// Dispose frees the GPU texture.
func (a *Atlas) Dispose() {
	if a != nil && a.Img != nil {
		a.Img.Deallocate()
	}
}
