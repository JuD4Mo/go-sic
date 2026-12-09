package render

import (
	"image"
	"image/color"
	"math"

	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// StyleAspect is the cell height / width a style draws with. Halftone dots
// sit on a square grid; glyphs and braille keep the typeface's tall cell.
func StyleAspect(style core.Style, src *text.GoTextFaceSource) float64 {
	if style == core.StyleDots {
		return 1
	}
	return CellAspect(src)
}

// AtlasFor builds the atlas a grid needs: typed glyphs, or drawn ink dots.
func AtlasFor(g core.Grid, src *text.GoTextFaceSource, size float64) *Atlas {
	switch g.Style {
	case core.StyleDots:
		return newDotAtlas(src, size)
	case core.StyleBraille:
		return newBrailleAtlas(src, size)
	default:
		return NewAtlas(src, size, g.Chars)
	}
}

// AtlasKey identifies an atlas so it is rebuilt only when it must be.
func AtlasKey(g core.Grid, size float64) string {
	switch g.Style {
	case core.StyleDots, core.StyleBraille:
		return string(g.Style)
	default:
		return string(g.Style) + ":" + string(g.Chars)
	}
}

// inkDot fills a not-quite-round dot: a brush touch, not a compass circle.
func inkDot(dst *ebiten.Image, cx, cy, r float64, seed int) {
	if r <= 0.15 {
		return
	}
	var p vector.Path
	const n = 18
	for i := range n {
		a := float64(i) / n * 2 * math.Pi
		wob := 1 + 0.07*math.Sin(a*3+float64(seed)*1.7) + 0.04*math.Sin(a*5+float64(seed)*0.9)
		x, y := cx+math.Cos(a)*r*wob, cy+math.Sin(a)*r*wob
		if i == 0 {
			p.MoveTo(float32(x), float32(y))
		} else {
			p.LineTo(float32(x), float32(y))
		}
	}
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(color.White)
	vector.FillPath(dst, &p, &vector.FillOptions{}, op)
}

func newDotAtlas(src *text.GoTextFaceSource, size float64) *Atlas {
	cw, _ := cellSize(src, size)
	ch := cw // square cells
	levels := core.DotLevels
	pw, ph := int(math.Ceil(cw))+2, int(math.Ceil(ch))+2
	cols := min(levels, atlasPerRow)
	rows := (levels + atlasPerRow - 1) / atlasPerRow
	img := ebiten.NewImage(cols*pw, rows*ph)
	a := &Atlas{Img: img, CellW: cw, CellH: ch, Size: size, chars: string(core.StyleDots),
		rects: make([]image.Rectangle, levels)}
	rmax := cw * 0.62 // a little overlap at full density reads as a solid wash
	for i := range levels {
		x, y := (i%atlasPerRow)*pw+1, (i/atlasPerRow)*ph+1
		a.rects[i] = image.Rect(x, y, x+int(math.Ceil(cw)), y+int(math.Ceil(ch)))
		density := 1 - float64(i)/float64(levels-1)
		r := math.Min(math.Sqrt(density)*rmax, cw*0.5-0.5)
		inkDot(img, float64(x)+cw/2, float64(y)+ch/2, r, i)
	}
	return a
}

func newBrailleAtlas(src *text.GoTextFaceSource, size float64) *Atlas {
	cw, ch := cellSize(src, size)
	pw, ph := int(math.Ceil(cw))+2, int(math.Ceil(ch))+2
	img := ebiten.NewImage(atlasPerRow*pw, (256/atlasPerRow)*ph)
	a := &Atlas{Img: img, CellW: cw, CellH: ch, Size: size, chars: string(core.StyleBraille),
		rects: make([]image.Rectangle, 256)}
	// Dot pitch from the cell: two columns, four rows, centred.
	dx, dy := cw/2, ch/4
	r := math.Min(dx, dy) * 0.36
	bits := [4][2]int{{0, 3}, {1, 4}, {2, 5}, {6, 7}}
	for i := range 256 {
		x, y := (i%atlasPerRow)*pw+1, (i/atlasPerRow)*ph+1
		a.rects[i] = image.Rect(x, y, x+int(math.Ceil(cw)), y+int(math.Ceil(ch)))
		for sy := range 4 {
			for sx := range 2 {
				if i&(1<<bits[sy][sx]) != 0 {
					inkDot(img, float64(x)+dx*(float64(sx)+0.5), float64(y)+dy*(float64(sy)+0.5), r, i+sy*2+sx)
				}
			}
		}
	}
	return a
}
