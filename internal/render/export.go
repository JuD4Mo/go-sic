package render

import (
	"fmt"
	"image"
	"math"

	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// MaxExportSide bounds the longest side of an exported raster. GPUs commonly
// allow 16384; staying below leaves room for the atlas and driver overhead.
const MaxExportSide = 12000

// Raster renders g about width pixels wide on paper, with a margin, and reads
// it back. It must run on the game loop's goroutine (inside Update or Draw).
func Raster(g core.Grid, s core.Settings, src *text.GoTextFaceSource, width int, grain float32) (*image.RGBA, error) {
	if g.Cols == 0 || g.Rows == 0 {
		return nil, fmt.Errorf("nothing to export")
	}
	aspect := StyleAspect(g.Style, src)
	cw := float64(width) / float64(g.Cols)
	if h := cw * aspect * float64(g.Rows); h > MaxExportSide {
		cw *= MaxExportSide / h
	}
	if float64(g.Cols)*cw > MaxExportSide {
		cw = MaxExportSide / float64(g.Cols)
	}
	// Font size giving that advance: advance scales linearly with size.
	size := 100 * cw / Advance100(src)
	a := AtlasFor(g, src, size)
	defer a.Dispose()

	gw := math.Ceil(float64(g.Cols) * a.CellW)
	gh := math.Ceil(float64(g.Rows) * a.CellH)
	pad := math.Round(min(max(s.Margin, 0), 0.3) * min(gw, gh))
	w, h := int(gw+2*pad), int(gh+2*pad)
	img := ebiten.NewImage(w, h)
	defer img.Deallocate()

	// The ground is exactly the chosen background, or nothing at all.
	scale := float32(w) / 1600
	switch {
	case s.Transparent:
	case s.PaperTexture:
		DrawPaper(img, 0, 0, float32(w), float32(h), Paper{
			Color: Ground(s), Seed: 7, Grain: grain, Edge: 4 * scale, Scale: scale,
		})
	default:
		img.Fill(Ground(s))
	}
	var wash Wash
	defer wash.Dispose()
	wash.Draw(img, g, s, pad, pad, gw, gh, 1, float64(scale))
	var verts []ebiten.Vertex
	var idx []uint32
	DrawGrid(img, g, s, a, pad, pad, 1, 1, &verts, &idx)

	out := image.NewRGBA(image.Rect(0, 0, w, h))
	img.ReadPixels(out.Pix)
	return out, nil
}
