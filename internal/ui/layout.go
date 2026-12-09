package ui

import (
	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/JuD4Mo/go-sic/internal/render"
)

// Layout units; multiply by the device scale a.s.
const (
	topH      = 56.0  // top bar: identity, file, view, export
	toolW     = 56.0  // tool rail
	statusH   = 30.0  // status bar
	panelMin  = 300.0 // inspector width limits
	panelMax  = 560.0
	panelDef  = 352.0
	panelPadX = 22.0 // inspector inner margin
)

// panelW is the inspector's current width in device pixels.
func (a *App) panelW() float64 {
	if a.panelL == 0 {
		a.panelL = panelDef
	}
	return a.panelL * a.s
}

// panelX is where the inspector begins.
func (a *App) panelX() float64 { return float64(a.w) - a.panelW() }

// stage is the workspace the artboard lives in. In focus mode it takes the
// whole window: the work alone.
func (a *App) stage() (x, y, w, h float64) {
	if a.focus {
		return 0, 0, float64(a.w), float64(a.h)
	}
	x, y = toolW*a.s, topH*a.s
	return x, y, a.panelX() - x, float64(a.h) - y - statusH*a.s
}

// workAspect is the work's height over width: rows of cells over columns.
func (a *App) workAspect() float64 {
	if a.pic == nil {
		return 1
	}
	aspect := render.StyleAspect(a.settings.Style, a.faces.Mono)
	b := a.pic.full.Bounds()
	rows := core.RowsFor(b.Dx(), b.Dy(), a.settings.Cols, 1, aspect)
	return float64(rows) * aspect / float64(a.settings.Cols)
}

func hexRGB(h string) (r, g, b uint8) {
	fr, fg, fb := core.HexRGB(h)
	return uint8(fr*255 + 0.5), uint8(fg*255 + 0.5), uint8(fb*255 + 0.5)
}
