package ui

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// maxSheetSide bounds the glyph sheet texture while zoomed in.
const maxSheetSide = 8192

// maxZoom is how far one can lean into the work.
const maxZoom = 12.0

// view is how the artboard sits on the stage: zoom around the stage centre
// plus a pan offset. Direct manipulation is immediate; only programmatic
// moves (fit, wheel steps) ease, and briefly.
type view struct {
	zoom, panX, panY    float64 // shown
	tZoom, tPanX, tPanY float64 // targets
	compose             float64 // zoom the glyph sheet is composed for
	still               float64 // seconds since the zoom target last moved
	dragging            bool
	lastX, lastY        float64
}

func (v *view) reset() { v.tZoom, v.tPanX, v.tPanY = 1, 0, 0 }

func newView() view { return view{zoom: 1, tZoom: 1, compose: 1} }

// artboard returns where the work lands on screen at the current view: the
// artboard rectangle and, inside it, the grid (work) rectangle.
func (a *App) artboard() (px, py, pw, ph, gx, gy, gw, gh float64) {
	sx, sy, sw, sh := a.stage()
	ww, wh, pad := a.fitWork()
	z := a.view.zoom
	pw, ph = (ww+2*pad)*z, (wh+2*pad)*z
	cx, cy := sx+sw/2+a.view.panX, sy+sh/2+a.view.panY
	px, py = cx-pw/2, cy-ph/2
	return px, py, pw, ph, px + pad*z, py + pad*z, ww * z, wh * z
}

// fitWork sizes the work (and its margin) to fit the stage at zoom 1.
func (a *App) fitWork() (ww, wh, pad float64) {
	_, _, sw, sh := a.stage()
	if a.pic == nil || sw <= 0 || sh <= 0 {
		return 0, 0, 0
	}
	room := 0.05 * min(sw, sh)
	aw, ah := sw-2*room, sh-2*room
	r := a.workAspect()
	m := min(max(a.settings.Margin, 0), 0.3) * min(1, r)
	scale := min(aw/(1+2*m), ah/(r+2*m))
	return scale, r * scale, m * scale
}

// handleView turns the wheel over the stage into zoom and, when drag is set
// (the move tool or a held space), drags into pan. It runs after the
// controls, so a drag that began on a control is never stolen.
func (a *App) handleView(drag bool) {
	v := &a.view
	sx, sy, sw, sh := a.stage()
	in := &a.in
	over := in.over(sx, sy, sw, sh) && a.pic != nil

	if over && a.active == "" && in.wheel != 0 {
		a.zoomAt(math.Pow(1.2, in.wheel), in.x, in.y)
	}
	if drag && over && in.pressed && a.active == "" {
		if in.double {
			v.reset()
		} else {
			a.active, v.dragging = "view", true
			v.lastX, v.lastY = in.x, in.y
		}
	}
	if v.dragging {
		if !in.down {
			v.dragging = false
		} else {
			dx, dy := in.x-v.lastX, in.y-v.lastY
			v.tPanX += dx
			v.tPanY += dy
			v.lastX, v.lastY = in.x, in.y
		}
	}
	if v.tZoom <= 1.0001 && !v.dragging {
		v.tPanX, v.tPanY = 0, 0
	}
	// Never lose the work: keep part of it on the stage.
	ww, wh, _ := a.fitWork()
	lx, ly := (ww*v.tZoom+sw)/2*0.9, (wh*v.tZoom+sh)/2*0.9
	v.tPanX = min(max(v.tPanX, -lx), lx)
	v.tPanY = min(max(v.tPanY, -ly), ly)

	if v.dragging {
		// The hand moves the work 1:1, this very frame.
		v.panX, v.panY, v.zoom = v.tPanX, v.tPanY, v.tZoom
	} else {
		k := ease(a.dt, 36) // settles in ~0.1 s: felt, never waited for
		v.panX += (v.tPanX - v.panX) * k
		v.panY += (v.tPanY - v.panY) * k
		v.zoom += (v.tZoom - v.zoom) * k
		if math.Abs(v.zoom-v.tZoom) < 0.002 {
			v.zoom = v.tZoom
		}
		if math.Abs(v.panX-v.tPanX) < 0.3 && math.Abs(v.panY-v.tPanY) < 0.3 {
			v.panX, v.panY = v.tPanX, v.tPanY
		}
	}
	// Recompose the glyph sheet for a new zoom only once the wheel rests:
	// meanwhile the existing sheet is scaled, which costs nothing.
	if v.tZoom != v.compose {
		v.still += a.dt
		if v.still > 0.15 {
			v.compose = v.tZoom
			v.still = 0
		}
	} else {
		v.still = 0
	}
	if drag && (over && a.active == "" || v.dragging) {
		ebiten.SetCursorShape(ebiten.CursorShapeMove)
	}
}

// zoomAt multiplies the zoom by f keeping the point (mx, my) still.
func (a *App) zoomAt(f, mx, my float64) {
	v := &a.view
	sx, sy, sw, sh := a.stage()
	nz := min(max(v.tZoom*f, 1), maxZoom)
	f = nz / v.tZoom
	cx, cy := sx+sw/2, sy+sh/2
	dx, dy := mx-(cx+v.tPanX), my-(cy+v.tPanY)
	v.tPanX = mx - dx*f - cx
	v.tPanY = my - dy*f - cy
	v.tZoom = nz
	v.still = 0
}

func (a *App) zoomCentre(f float64) {
	sx, sy, sw, sh := a.stage()
	a.zoomAt(f, sx+sw/2, sy+sh/2)
}
