package ui

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/JuD4Mo/go-sic/internal/brand"
	"github.com/JuD4Mo/go-sic/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// buildFrame paints the static frame once per size: the workspace, the
// chrome surfaces and the mark. It never touches the
// artboard, and nothing here is redrawn per frame.
func (a *App) buildFrame() {
	if a.bg != nil {
		a.bg.Deallocate()
	}
	a.bg = ebiten.NewImage(a.w, a.h)
	a.bg.Fill(Workspace)
	if a.focus {
		return
	}
	s := a.s
	w, h := float64(a.w), float64(a.h)
	sx, sy, _, sh := a.stage()
	u := &ui{dst: a.bg, draw: true, in: &input{}, s: s, t: a.t}
	// Chrome surfaces.
	u.rect(0, 0, w, sy, Surface)
	u.rect(0, sy, sx, sh, Surface)
	u.rect(a.panelX(), sy, a.panelW(), sh, Surface)
	u.rect(0, h-statusH*s, w, statusH*s, Surface)
	// Hairlines where surfaces meet: quiet structure, no decoration.
	u.rect(0, sy-1*s, w, 1*s, Border)
	u.rect(sx-1*s, sy, 1*s, sh, Border)
	u.rect(a.panelX(), sy, 1*s, sh, Border)
	u.rect(0, h-statusH*s, w, 1*s, Border)

	var p render.Painter
	defer p.Dispose()
	// The mark and the name.
	p.Paint(a.bg, brand.Symbol(), 0.36*s, 16*s, 9*s, false)
	u.textMid("Go(sic)", a.t.Brand, 58*s, 22*s, Text, text.AlignStart)
	u.text("DIGITAL PRECISION · ANALOG SOUL", a.t.Tagline, 59*s, 33*s, TextMuted, text.AlignStart)
}

// topbar draws (or handles) the view, history and export controls.
func (a *App) topbar(u *ui) {
	if a.focus {
		return
	}
	s := a.s
	bs := 36 * s
	y := (topH*s - bs) / 2
	sx, _, sw, _ := a.stage()
	// View group, centred over the workspace.
	gx := sx + sw/2 - 150*s
	if u.iconButton("tb:zoomout", "zoomout", "Alejar  Ctrl −", gx, y, bs, false) {
		a.zoomCentre(0.8)
	}
	pct := fmt.Sprintf("%d %%", int(math.Round(a.view.tZoom*100)))
	if _, c := u.button("tb:fit", pct, "", ghost, gx+bs+2*s, y, 74*s); c {
		a.view.reset()
	}
	if u.iconButton("tb:zoomin", "zoomin", "Acercar  Ctrl +", gx+bs+78*s, y, bs, false) {
		a.zoomCentre(1.25)
	}
	if u.iconButton("tb:fitb", "fit", "Encajar  Ctrl 0", gx+2*bs+82*s, y, bs, false) {
		a.view.reset()
	}
	u.rect(gx+3*bs+92*s, y+8*s, 1*s, bs-16*s, Border)
	if u.iconButton("tb:grid", "grid", "Cuadrícula de celdas  G", gx+3*bs+102*s, y, bs, a.showGrid) {
		a.showGrid = !a.showGrid
	}
	if u.iconButton("tb:focus", "focus", "Modo lienzo  F", gx+4*bs+106*s, y, bs, a.focus) {
		a.setFocus(true)
	}

	// History and output, at the right edge.
	right := float64(a.w) - 16*s
	ew, _ := u.button("tb:export:m", "Exportar", "export", primary, 0, -1000, 0) // measure only
	ex := right - ew
	if _, c := u.button("tb:export", "Exportar", "export", primary, ex, y+1*s, 0); c {
		a.tab = "export"
	}
	hx := ex - 12*s - bs
	if u.iconButton("tb:help", "help", "Atajos  ?", hx, y, bs, a.showKeys) {
		a.showKeys = !a.showKeys
	}
	// Language: the current one, a click switches.
	lw := 44 * s
	hx -= lw + 6*s
	if _, c := u.button("tb:lang", strings.ToUpper(Lang), "", ghost, hx, y+1*s, lw); c {
		if Lang == "es" {
			SetLang("en")
		} else {
			SetLang("es")
		}
		a.invalidateFrame()
	}
	if u.in.over(hx, y, lw, bs) && u.tip != nil {
		*u.tip = "Idioma · Language"
	}
	hx -= bs + 6*s
	if u.iconButton("tb:redo", "redo", "Rehacer  Ctrl Y", hx, y, bs, false) {
		a.redo()
	}
	hx -= bs + 2*s
	if u.iconButton("tb:undo", "undo", "Deshacer  Ctrl Z", hx, y, bs, false) {
		a.undo()
	}
	hx -= bs + 10*s
	if u.iconButton("tb:open", "open", "Abrir imagen  Ctrl O", hx, y, bs, false) {
		a.openDialog()
	}
}

// Tools on the rail.
const (
	toolMove    = "move"
	toolZoom    = "zoom"
	toolCompare = "compare"
	toolDropper = "dropper"
)

// toolbar is the rail of tools that act on the workspace.
func (a *App) toolbar(u *ui) {
	if a.focus {
		return
	}
	s := a.s
	bs := 40 * s
	x := (toolW*s - bs) / 2
	y := topH*s + 14*s
	for _, t := range []struct{ id, icon, tip string }{
		{toolMove, "move", "Mover  V  ·  espacio para mover desde cualquier herramienta"},
		{toolZoom, "zoom", "Zoom  Z  ·  clic acerca, Alt+clic aleja"},
		{toolCompare, "compare", "Comparar  C  ·  arrastra la división"},
		{toolDropper, "dropper", "Cuentagotas  K  ·  clic: tinta, Mayús+clic: fondo"},
	} {
		if u.iconButton("tool:"+t.id, t.icon, t.tip, x, y, bs, a.tool == t.id) {
			a.toggleTool(t.id)
		}
		y += bs + 6*s
	}
}

// drawStatus writes the technical line at the bottom.
func (a *App) status(u *ui) {
	if a.focus {
		return
	}
	s := a.s
	cy := float64(a.h) - statusH*s/2
	x := 16 * s
	left := L("Sin imagen")
	if a.pic != nil {
		g := a.grid
		kind := "ASCII"
		if !a.gridASCII {
			kind = "Unicode"
		}
		name := []rune(a.pic.name)
		if len(name) > 34 {
			name = append(name[:33], '…')
		}
		left = fmt.Sprintf("%s     "+L("%d × %d celdas")+"     %s     %.2f ms", L(string(name)), g.Cols, g.Rows, kind, float64(a.mapTime.Microseconds())/1000)
	}
	if a.busy != "" {
		left = a.busy
	}
	u.textMid(left, a.t.Status, x, cy, TextMuted, text.AlignStart)
	right := fmt.Sprintf("%d %%", int(math.Round(a.view.zoom*100)))
	if a.showPerf {
		right = fmt.Sprintf("%.0f fps     ", ebiten.ActualFPS()) + right
	}
	u.textMid(right, a.t.Status, float64(a.w)-16*s, cy, TextMuted, text.AlignEnd)
}

// setWindowIcon renders the symbol at icon sizes and hands it to the window.
// It must run on the game loop (it reads pixels back from the GPU).
func setWindowIcon() {
	var icons []image.Image
	var p render.Painter
	defer p.Dispose()
	for _, n := range []int{16, 32, 48, 64, 128, 256} {
		img := ebiten.NewImage(n, n)
		p.Paint(img, brand.Symbol(), float64(n)/100, 0, 0, false)
		out := image.NewRGBA(image.Rect(0, 0, n, n))
		img.ReadPixels(out.Pix)
		img.Deallocate()
		icons = append(icons, out)
	}
	ebiten.SetWindowIcon(icons)
}
