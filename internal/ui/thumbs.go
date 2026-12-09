package ui

import (
	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/JuD4Mo/go-sic/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	thumbCols  = 64  // preview resolution: enough to read the technique
	thumbWidth = 360 // pixels across
)

// thumbs holds one rendered preview per preset for the current picture.
// They come from the export rasteriser, so a preview is exactly what the
// preset produces, and are built one per frame so nothing stalls.
type thumbs struct {
	pic  *picture
	imgs []*ebiten.Image
}

func (t *thumbs) reset(p *picture) {
	for _, im := range t.imgs {
		if im != nil {
			im.Deallocate()
		}
	}
	*t = thumbs{pic: p, imgs: make([]*ebiten.Image, len(core.Presets))}
}

// step builds at most one missing preview. It returns true when it did work,
// so the panel knows to repaint.
func (a *App) stepThumbs() bool {
	t := &a.thumbs
	if a.pic == nil || a.tab != "presets" {
		return false
	}
	if t.pic != a.pic {
		t.reset(a.pic)
	}
	for i, p := range core.Presets {
		if t.imgs[i] != nil {
			continue
		}
		t.imgs[i] = a.renderPreview(a.pic, p, thumbCols, thumbWidth)
		return true
	}
	return false
}

// renderPreview converts pic with preset p at cols columns and rasterises it
// width pixels across, through the same path as PNG export: a preview is
// exactly what that look produces.
func (a *App) renderPreview(pic *picture, p core.Preset, cols, width int) *ebiten.Image {
	s := core.Defaults()
	s.Cols = cols
	p.Apply(&s)
	aspect := render.StyleAspect(s.Style, a.faces.Mono)
	b := pic.full.Bounds()
	rows := core.RowsFor(b.Dx(), b.Dy(), cols, 1, aspect)
	cells := core.Sample(pic.full, cols, rows)
	cells.Aspect = aspect
	var fine core.Cells
	if s.Style == core.StyleBraille {
		fine = core.Sample(pic.full, cols*2, rows*4)
	}
	img, err := render.Raster(core.Map(cells, fine, s), s, a.faces.Mono, width, 1)
	if err != nil {
		return ebiten.NewImage(1, 1)
	}
	return ebiten.NewImageFromImage(img)
}

// drawThumb fits preview i into the box, on a quiet ground while it loads.
func (a *App) drawThumb(u *ui, i int, x, y, w, h float64) {
	if !u.draw {
		return
	}
	u.box(x, y, w, h, 8*u.s, Workspace, nil)
	if i >= len(a.thumbs.imgs) || a.thumbs.imgs[i] == nil {
		return
	}
	drawCover(u, a.thumbs.imgs[i], x, y, w, h)
}
