package ui

import (
	"fmt"
	"image"
	"io/fs"
	"math"
	"time"

	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/JuD4Mo/go-sic/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Layout renders at device resolution so glyphs stay crisp on HiDPI screens.
func (a *App) Layout(ow, oh int) (int, int) {
	s := ebiten.Monitor().DeviceScaleFactor()
	if s != a.s || a.t == nil {
		a.s = s
		a.t = newType(a.faces, s)
		a.invalidateFrame()
	}
	w, h := int(float64(ow)*s), int(float64(oh)*s)
	if w != a.w || h != a.h {
		a.w, a.h = w, h
		a.invalidateFrame()
		a.sheetDirty = true
	}
	return w, h
}

func (a *App) invalidateFrame() {
	if a.bg != nil {
		a.bg.Deallocate()
		a.bg = nil
	}
	a.layerOK = false
}

func (a *App) setFocus(on bool) {
	if a.focus != on {
		a.focus = on
		a.invalidateFrame()
	}
}

func (a *App) toggleTool(t string) {
	if a.tool == t && t != toolMove {
		a.tool = toolMove
		return
	}
	a.tool = t
}

func (a *App) undo() {
	if s, ok := a.hist.Undo(a.settings); ok {
		a.applySettings(s, "Deshecho")
	}
}

func (a *App) redo() {
	if s, ok := a.hist.Redo(a.settings); ok {
		a.applySettings(s, "Rehecho")
	}
}

// actualSize zooms so one glyph cell is drawn at the font's natural size.
func (a *App) actualSize() {
	ww, _, _ := a.fitWork()
	if ww <= 0 {
		return
	}
	natural := float64(a.settings.Cols) * render.Advance100(a.faces.Mono) / 100 * 14 * a.s
	a.view.tZoom = min(max(natural/ww, 1), maxZoom)
	a.view.tPanX, a.view.tPanY = 0, 0
}

func (a *App) Update() error {
	// One update per displayed frame (TPS follows FPS), so timing is real
	// time: a drag tracks the hand at the monitor's own refresh rate.
	now := time.Now()
	dt := 1.0 / 60
	if !a.lastTick.IsZero() {
		dt = min(now.Sub(a.lastTick).Seconds(), 0.1)
	}
	a.lastTick, a.dt = now, dt
	if a.perf != nil {
		a.perf.begin()
	}
	for {
		select {
		case f := <-a.events:
			f()
			continue
		default:
		}
		break
	}
	if !a.iconSet && !a.opts.Batch() {
		setWindowIcon()
		a.iconSet = true
	}
	if files := ebiten.DroppedFiles(); files != nil {
		a.openDropped(files)
	}
	a.readInput()
	if !a.menu.open && a.edit.id == "" {
		a.keys() // typing into a field must not fire shortcuts
	}
	a.edit.seen = false

	// Controls pass: a popup first, then the chrome; note what is hovered.
	a.hot = ""
	prevTip := a.tip
	a.tip = ""
	if a.handleMenu() {
		a.in.captured = true
	}
	u := a.ui(nil, false)
	a.handleResize()
	a.topbar(u)
	a.toolbar(u)
	a.panel(u)
	if a.pic == nil && !a.focus {
		a.drawWelcome(nil, u)
	}
	if a.edit.id != "" && !a.edit.seen {
		a.edit.id = "" // its control went away (tab, fold, scroll): drop the edit
	}
	if a.tip != prevTip {
		a.tipT = 0
	}
	a.tipT += dt
	if a.stepThumbs() {
		a.layerOK = false
	}
	a.stepExamples()

	a.handleStage()
	switch {
	case a.active == "resize":
		ebiten.SetCursorShape(ebiten.CursorShapeEWResize)
	case a.in.textCursor:
		ebiten.SetCursorShape(ebiten.CursorShapeText)
	case a.in.pointer || (a.active != "" && a.active != "view"):
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	}
	if !a.in.down {
		a.active = ""
	}
	a.hist.observe(a.settings, a.active != "", dt)

	target := 0.0
	if a.tool == toolCompare && a.pic != nil {
		target = 1
	}
	a.compare += (target - a.compare) * ease(dt, 25)
	if math.Abs(target-a.compare) < 0.01 {
		a.compare = target
	}
	if a.reveal < 1 {
		a.reveal = min(a.reveal+dt/revealSecs, 1)
		a.sheetDirty = true
	}
	a.toastT += dt
	a.refresh()
	if a.opts.Batch() && a.w > 0 {
		return a.runBatch()
	}
	if a.perf != nil {
		return a.perf.step(a)
	}
	return nil
}

// handleResize lets the inspector's left edge be dragged.
func (a *App) handleResize() {
	if a.focus {
		return
	}
	s := a.s
	x := a.panelX()
	_, sy, _, sh := a.stage()
	over := a.in.over(x-4*s, sy, 8*s, sh)
	if over && a.active == "" {
		ebiten.SetCursorShape(ebiten.CursorShapeEWResize)
		a.hot = "resize"
		if a.in.pressed {
			if a.in.double {
				a.panelL = panelDef
				a.invalidateFrame()
				return
			}
			a.active = "resize"
		}
	}
	if a.active == "resize" && a.in.down {
		l := (float64(a.w) - a.in.x) / s
		l = min(max(l, panelMin), panelMax, float64(a.w)/s-toolW-360)
		if math.Abs(l-a.panelL) >= 1 {
			a.panelL = math.Round(l)
			a.invalidateFrame()
		}
	}
}

// handleStage routes pointer input over the workspace to the active tool.
// It runs after the controls, so a drag that began on a control is kept.
func (a *App) handleStage() {
	sx, sy, sw, sh := a.stage()
	in := &a.in
	over := in.over(sx, sy, sw, sh) && a.pic != nil
	if over && in.right && a.active == "" {
		a.stageMenu(in.x, in.y)
		return
	}
	a.panning = ebiten.IsKeyPressed(ebiten.KeySpace) && a.pic != nil
	tool := a.tool
	if a.panning {
		tool = toolMove
	}
	switch tool {
	case toolZoom:
		if over && in.pressed && a.active == "" {
			f := 1.6
			if ebiten.IsKeyPressed(ebiten.KeyAlt) {
				f = 1 / f
			}
			a.zoomAt(f, in.x, in.y)
			a.active = "zoom"
		}
		if over && a.active == "" {
			ebiten.SetCursorShape(ebiten.CursorShapeCrosshair)
		}
		a.handleView(false)
	case toolCompare:
		_, _, _, _, gx, _, gw, _ := a.artboard()
		if over && in.pressed && a.active == "" {
			a.active = "split"
		}
		if a.active == "split" && in.down && gw > 0 {
			a.split = min(max((in.x-gx)/gw, 0), 1)
		}
		if over && a.active == "" || a.active == "split" {
			ebiten.SetCursorShape(ebiten.CursorShapeEWResize)
		}
		a.handleView(false)
	case toolDropper:
		if over && in.pressed && a.active == "" {
			a.pick(in.x, in.y, ebiten.IsKeyPressed(ebiten.KeyShift))
			a.active = "pick"
		}
		if over && a.active == "" {
			ebiten.SetCursorShape(ebiten.CursorShapeCrosshair)
		}
		a.handleView(false)
	default:
		a.handleView(true)
	}
}

// pick takes the source colour under (x, y) as ink or, with shift, as the
// background.
func (a *App) pick(x, y float64, ground bool) {
	_, _, _, _, gx, gy, gw, gh := a.artboard()
	fx, fy := (x-gx)/gw, (y-gy)/gh
	if fx < 0 || fy < 0 || fx >= 1 || fy >= 1 {
		return
	}
	b := a.pic.full.Bounds()
	c := a.pic.full.At(b.Min.X+int(fx*float64(b.Dx())), b.Min.Y+int(fy*float64(b.Dy())))
	r, g, bl, _ := c.RGBA()
	hex := fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, bl>>8)
	if ground {
		a.settings.Paper, a.settings.Transparent = hex, false
		a.say(fmt.Sprintf(L("Fondo %s"), hex))
	} else {
		a.settings.Ink, a.settings.Color = hex, core.ColorInk
		a.say(fmt.Sprintf(L("Tinta %s"), hex))
	}
	a.gridDirty, a.sheetDirty = true, true
}

func (a *App) openDropped(files fs.FS) {
	_ = fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		f, err := files.Open(path)
		if err != nil {
			return nil
		}
		a.busy = "leyendo…"
		go func() {
			defer f.Close()
			p, err := decode(f, d.Name())
			a.events <- func() {
				a.busy = ""
				if err != nil {
					a.fail(err)
					return
				}
				a.setPicture(p)
			}
		}()
		return fs.SkipAll
	})
}

func (a *App) readInput() {
	x, y := ebiten.CursorPosition()
	in := input{x: float64(x), y: float64(y),
		down:     ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		pressed:  inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		released: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft),
		right:    inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
	}
	_, wy := ebiten.Wheel()
	in.wheel = wy
	if in.pressed {
		now := time.Now()
		in.double = now.Sub(a.lastDown) < 350*time.Millisecond
		a.lastDown = now
	}
	a.in = in
	ebiten.SetCursorShape(ebiten.CursorShapeDefault)
}

func (a *App) keys() {
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	shift := ebiten.IsKeyPressed(ebiten.KeyShift)
	just := inpututil.IsKeyJustPressed
	switch {
	case ctrl && just(ebiten.KeyO):
		a.openDialog()
	case ctrl && just(ebiten.KeyE):
		a.export("png")
	case ctrl && just(ebiten.KeyT):
		a.export("txt")
	case ctrl && just(ebiten.KeyC):
		a.copy(shift)
	case ctrl && just(ebiten.KeyV):
		a.pasteImage()
	case ctrl && !shift && just(ebiten.KeyZ):
		a.undo()
	case ctrl && (shift && just(ebiten.KeyZ) || just(ebiten.KeyY)):
		a.redo()
	case ctrl && just(ebiten.Key0):
		a.view.reset()
	case ctrl && just(ebiten.Key1):
		a.actualSize()
	case ctrl && (just(ebiten.KeyEqual) || just(ebiten.KeyKPAdd)):
		a.zoomCentre(1.25)
	case ctrl && (just(ebiten.KeyMinus) || just(ebiten.KeyKPSubtract)):
		a.zoomCentre(0.8)
	case ctrl:
	case just(ebiten.KeyF11):
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	case just(ebiten.KeyF), just(ebiten.KeyTab):
		a.setFocus(!a.focus)
	case just(ebiten.KeyEscape):
		switch {
		case a.showKeys:
			a.showKeys = false
		case a.focus:
			a.setFocus(false)
		case a.tool != toolMove:
			a.tool = toolMove
		}
	case just(ebiten.KeyV):
		a.tool = toolMove
	case just(ebiten.KeyZ):
		a.toggleTool(toolZoom)
	case just(ebiten.KeyC):
		a.toggleTool(toolCompare)
	case just(ebiten.KeyK):
		a.toggleTool(toolDropper)
	case just(ebiten.KeyF3):
		a.showPerf = !a.showPerf
	case just(ebiten.KeyG):
		a.showGrid = !a.showGrid
	case just(ebiten.KeySlash):
		a.showKeys = !a.showKeys
	case just(ebiten.KeyE):
		a.loadSample()
	case just(ebiten.KeyI):
		a.settings.Invert = !a.settings.Invert
		a.gridDirty = true
	case just(ebiten.Key1):
		a.tab = "adjust"
	case just(ebiten.Key2):
		a.tab = "presets"
	case just(ebiten.Key3):
		a.tab = "export"
	}
}

// applySettings swaps in a whole look (undo, redo, presets).
func (a *App) applySettings(s core.Settings, msg string) {
	if s.Style != a.settings.Style {
		a.cellsDirty = true
	}
	a.settings = s
	a.gridDirty, a.sheetDirty = true, true
	if msg != "" {
		a.say(msg)
	}
}

// refresh recomputes only what changed: resample → remap → redraw. Moving
// or zooming the view never reaches here except to recompose crisp glyphs
// once a zoom has settled.
func (a *App) refresh() {
	if a.w == 0 || a.pic == nil {
		return
	}
	st := a.settings.Style
	aspect := render.StyleAspect(st, a.faces.Mono)
	adv := render.Advance100(a.faces.Mono)
	cols := a.settings.Cols
	b := a.pic.full.Bounds()
	rows := core.RowsFor(b.Dx(), b.Dy(), cols, 1, aspect)
	ww, _, _ := a.fitWork()
	// Compose for the settled zoom, within what every GPU can hold.
	size := ww * a.view.compose / float64(cols) / adv * 100
	size = min(size, maxSheetSide*100/(float64(cols)*adv), maxSheetSide*100/(float64(rows)*adv*aspect)-1)
	size = math.Round(min(max(size, 4), 240)*2) / 2

	if a.cellsDirty || a.cells.Cols != cols || a.cells.Rows != rows || a.cells.Aspect != aspect {
		a.cells = core.Sample(a.pic.full, cols, rows)
		a.cells.Aspect = aspect
		a.fine = core.Cells{}
		a.cellsDirty, a.gridDirty = false, true
	}
	if st == core.StyleBraille && a.fine.Cols != cols*2 {
		a.fine = core.Sample(a.pic.full, cols*2, rows*4)
		a.gridDirty = true
	}
	if a.gridDirty {
		start := time.Now()
		a.grid = core.Map(a.cells, a.fine, a.settings)
		a.mapTime = time.Since(start)
		a.gridASCII = st == core.StyleGlyphs && core.IsASCII(string(a.grid.Chars))
		a.gridDirty, a.sheetDirty = false, true
	}
	if key := render.AtlasKey(a.grid, size); a.atlas == nil || key != a.atlasKey || a.atlas.Size != size {
		a.atlas.Dispose()
		a.atlas = render.AtlasFor(a.grid, a.faces.Mono, size)
		a.atlasKey = key
		a.sheetDirty = true
	}
	if a.sheetDirty {
		a.canvas.Render(a.grid, a.settings, a.atlas, a.reveal)
		a.sheetDirty = false
	}
}

func (a *App) ui(dst *ebiten.Image, draw bool) *ui {
	return &ui{dst: dst, draw: draw, in: &a.in, s: a.s, t: a.t, active: &a.active, hot: &a.hot, tip: &a.tip, edit: &a.edit}
}

// layerKey is everything the controls layer's pixels depend on. While it
// holds, the cached layer is reused and the chrome costs nothing to draw.
type layerKey struct {
	hot, active      string
	settings         core.Settings
	scroll           float64
	open             string
	tab, preset      string
	exportKind       string
	exportW          int
	tool             string
	zoom             int
	status           string
	grid, keys, menu bool
	lang             string
	edit             editState
}

func (a *App) currentLayerKey() layerKey {
	var open []byte
	for _, id := range []string{"conv", "tone", "color", "fx"} {
		if p, ok := a.open[id]; ok && *p {
			open = append(open, id[0])
		}
	}
	return layerKey{a.hot, a.active, a.settings, a.scroll, string(open), a.tab, a.preset, a.exportKind,
		a.exportW, a.tool, int(math.Round(a.view.zoom * 100)), a.statusText(), a.showGrid, a.showKeys, a.menu.open, Lang, a.edit}
}

func (a *App) Draw(screen *ebiten.Image) {
	if a.bg == nil {
		a.buildFrame()
	}
	screen.DrawImage(a.bg, nil)
	u := a.ui(screen, true)
	if a.pic == nil {
		if !a.focus {
			a.drawWelcome(screen, u)
		}
	} else {
		a.drawStage(screen)
	}
	a.drawLayer(screen)
	a.drawToast(u)
	if a.showKeys {
		a.drawKeys(u)
	}
	a.drawMenu(u)
	a.drawTip(u)
	if a.perf != nil {
		a.perf.end()
	}
}

// drawLayer repaints the chrome controls only when their key changed.
func (a *App) drawLayer(screen *ebiten.Image) {
	if a.focus {
		return
	}
	key := a.currentLayerKey()
	if a.layer == nil || a.layer.Bounds().Dx() != a.w || a.layer.Bounds().Dy() != a.h {
		if a.layer != nil {
			a.layer.Deallocate()
		}
		a.layer = ebiten.NewImage(a.w, a.h)
		a.layerOK = false
	}
	if !a.layerOK || key != a.layerKey {
		a.layer.Clear()
		// The inspector band is opaque so scrolled content never shows
		// through; the frame beneath carries the rest.
		u := a.ui(a.layer, true)
		u.rect(a.panelX()+1*a.s, topH*a.s, a.panelW(), float64(a.h)-(topH+statusH)*a.s, Surface)
		a.topbar(u)
		a.toolbar(u)
		a.panel(u)
		a.status(u)
		if a.hot == "resize" || a.active == "resize" {
			u.rect(a.panelX()-1*a.s, topH*a.s, 2*a.s, float64(a.h)-(topH+statusH)*a.s, Accent)
		}
		a.layerKey, a.layerOK = key, true
	}
	screen.DrawImage(a.layer, nil)
}

func (a *App) statusText() string {
	if a.focus {
		return ""
	}
	s := fmt.Sprint(a.busy, a.grid.Cols, a.grid.Rows, a.mapTime.Microseconds()/50, a.gridASCII)
	if a.showPerf {
		s += fmt.Sprintf("%.0f", ebiten.ActualFPS())
	}
	return s
}

// drawToast shows a short message above the status bar, then fades it.
func (a *App) drawToast(u *ui) {
	if a.toast == "" || a.toastT > 3.2 {
		return
	}
	s := a.s
	alpha := min(1, (3.2-a.toastT)/0.4, a.toastT/0.12)
	msg := L(a.toast)
	tw, _ := text.Measure(msg, a.t.Label, 0)
	w, h := tw+52*s, 38*s
	sx, _, sw, _ := a.stage()
	x, y := sx+(sw-w)/2, float64(a.h)-statusH*s-h-18*s
	if a.focus {
		x, y = (float64(a.w)-w)/2, float64(a.h)-h-24*s
	}
	u.shadow(x, y, w, h, h/2, 0.10*alpha)
	u.box(x, y, w, h, h/2, fade(Charcoal, alpha), nil)
	u.dot(x+20*s, y+h/2, 4*s, fade(Selected, alpha))
	u.textMid(msg, a.t.Label, x+34*s, y+h/2, fade(Raised, alpha), text.AlignStart)
}

// drawStage shows the work on its neutral artboard: exact background (or a
// checkerboard where transparent), the glyph sheet, and nothing else.
func (a *App) drawStage(screen *ebiten.Image) {
	sx, sy, sw, sh := a.stage()
	clip := screen.SubImage(image.Rect(int(sx), int(sy), int(math.Ceil(sx+sw)), int(math.Ceil(sy+sh)))).(*ebiten.Image)
	px, py, pw, ph, gx, gy, gw, gh := a.artboard()

	// A soft, low shadow lifts the artboard off the workspace.
	u := a.ui(clip, true)
	u.shadow(px, py, pw, ph, 2*a.s, 0.07)
	if a.settings.PaperTexture && !a.settings.Transparent {
		a.drawPaperPreview(clip, px, py, pw, ph)
	} else {
		render.DrawSurface(clip, float32(px), float32(py), float32(pw), float32(ph), a.settings, float32(10*a.s))
	}

	sheet := a.canvas.Sheet()
	if sheet != nil {
		shb := sheet.Bounds()
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(gw/float64(shb.Dx()), gh/float64(shb.Dy()))
		op.GeoM.Translate(gx, gy)
		clip.DrawImage(sheet, op)
	}
	if a.compare > 0.01 {
		// Compare: the original covers the work up to the split.
		if a.picImg == nil {
			a.picImg = ebiten.NewImageFromImage(a.pic.preview)
		}
		cut := gx + gw*a.split
		left := clip.SubImage(image.Rect(int(gx), int(gy), int(cut), int(math.Ceil(gy+gh)))).(*ebiten.Image)
		pb := a.picImg.Bounds()
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(gw/float64(pb.Dx()), gh/float64(pb.Dy()))
		op.GeoM.Translate(gx, gy)
		op.ColorScale.ScaleAlpha(float32(a.compare))
		left.DrawImage(a.picImg, op)
		s := a.s
		lc := fade(Raised, a.compare)
		u.rect(cut-1*s, gy, 2*s, gh, lc)
		cy := gy + gh/2
		u.dot(cut, cy, 14*s, lc)
		u.ring(cut, cy, 14*s, 1*s, fade(BorderHard, a.compare))
		u.arrow(cut-4*s, cy, -1, fade(Text, a.compare))
		u.arrow(cut+4*s, cy, 1, fade(Text, a.compare))
		for _, l := range []struct {
			label string
			x     float64
			align text.Align
		}{{"ORIGINAL", cut - 12*s, text.AlignEnd}, {"RESULTADO", cut + 12*s, text.AlignStart}} {
			tw, _ := text.Measure(l.label, a.t.Tiny, 0)
			bx := l.x
			if l.align == text.AlignEnd {
				bx -= tw + 16*s
			}
			u.box(bx, gy+12*s, tw+16*s, 22*s, 11*s, fade(Charcoal, 0.85*a.compare), nil)
			u.textMid(l.label, a.t.Tiny, bx+8*s, gy+23*s, fade(Raised, a.compare), text.AlignStart)
		}
	}
	if a.showGrid && a.grid.Cols > 0 {
		a.drawCellGrid(clip, gx, gy, gw, gh)
	}
}

// drawCellGrid outlines the cells: a guide for reading and, later, editing.
func (a *App) drawCellGrid(dst *ebiten.Image, gx, gy, gw, gh float64) {
	cw, ch := gw/float64(a.grid.Cols), gh/float64(a.grid.Rows)
	c := fade(Sky, 0.25)
	if cw < 4*a.s { // too dense to read: mark every tenth cell only
		cw *= 10
		ch *= 10
	}
	t := float32(max(a.s, 1))
	for x := gx; x <= gx+gw+0.5; x += cw {
		render.Fill(dst, float32(x), float32(gy), t, float32(gh), c)
	}
	for y := gy; y <= gy+gh+0.5; y += ch {
		render.Fill(dst, float32(gx), float32(y), float32(gw), t, c)
	}
}

// drawPaperPreview shows the optional paper texture, cached at the
// artboard's settled size.
func (a *App) drawPaperPreview(dst *ebiten.Image, px, py, pw, ph float64) {
	z := a.view.zoom
	bw, bh := pw/z, ph/z
	key := [3]float64{math.Round(bw), math.Round(bh), a.s}
	ground := render.Ground(a.settings)
	hex := fmt.Sprint(ground)
	if a.paperImg == nil || a.paperKey != key || a.paperHex != hex {
		if a.paperImg != nil {
			a.paperImg.Deallocate()
		}
		a.paperImg = ebiten.NewImage(max(int(bw), 1), max(int(bh), 1))
		render.DrawPaper(a.paperImg, 0, 0, float32(bw), float32(bh), render.Paper{
			Color: ground, Seed: 7, Grain: 1, Edge: float32(4 * a.s), Scale: float32(a.s)})
		a.paperKey, a.paperHex = key, hex
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(z, z)
	op.GeoM.Translate(px, py)
	dst.DrawImage(a.paperImg, op)
}

// drawKeys lists the shortcuts in a raised sheet over the workspace.
func (a *App) drawKeys(u *ui) {
	sx, sy, sw, sh := a.stage()
	s := a.s
	groups := []struct {
		name string
		rows [][2]string
	}{
		{"Archivo", [][2]string{{"Ctrl O", "abrir imagen"}, {"Ctrl V", "pegar imagen"}, {"E", "imagen de ejemplo"}, {"Ctrl E · Ctrl T", "exportar PNG · TXT"},
			{"Ctrl C · Ctrl Mayús C", "copiar texto · ANSI"}, {"Ctrl Z · Ctrl Y", "deshacer · rehacer"}}},
		{"Herramientas", [][2]string{{"V", "mover"}, {"Z", "zoom (Alt: alejar)"}, {"C", "comparar con el original"},
			{"K", "cuentagotas (Mayús: fondo)"}, {"espacio", "mover temporalmente"}, {"clic derecho", "menú del lienzo"}}},
		{"Vista", [][2]string{{"rueda", "zoom"}, {"Ctrl 0 · doble clic", "encajar"}, {"Ctrl 1", "tamaño real"},
			{"F · Tab", "modo lienzo"}, {"F11", "pantalla completa"}, {"G", "cuadrícula de celdas"}}},
		{"Inspector", [][2]string{{"1 · 2 · 3", "ajustes · presets · exportar"}, {"flechas", "ajuste fino del control"},
			{"doble clic", "restablecer el control"}, {"I", "invertir"}, {"? · Esc", "esta lista"}}},
	}
	colW := 330 * s
	rowH := 27 * s
	bw := 2*colW + 72*s
	bh := 0.0
	for c := range 2 {
		h := 0.0
		for g := c * 2; g < c*2+2; g++ {
			h += 40*s + float64(len(groups[g].rows))*rowH + 14*s
		}
		bh = max(bh, h)
	}
	bh += 76 * s
	bx, by := sx+(sw-bw)/2, sy+(sh-bh)/2
	u.shadow(bx, by, bw, bh, 16*s, 0.12)
	u.box(bx, by, bw, bh, 16*s, Raised, Border)
	u.text("Atajos", a.t.Hero, bx+36*s, by+22*s, Text, text.AlignStart)
	for c := range 2 {
		y := by + 76*s
		x := bx + 36*s + float64(c)*colW
		for g := c * 2; g < c*2+2; g++ {
			u.text(groups[g].name, a.t.Section, x, y, Text, text.AlignStart)
			y += 34 * s
			for _, r := range groups[g].rows {
				u.text(r[1], a.t.Label, x, y, TextSoft, text.AlignStart)
				u.text(r[0], a.t.Value, x+colW-36*s, y+2*s, Accent, text.AlignEnd)
				y += rowH
			}
			y += 20 * s
		}
	}
}

// ease is the fraction to close toward a target this frame for an
// exponential approach at the given rate (1/s), independent of frame rate.
func ease(dt, rate float64) float64 { return 1 - math.Exp(-dt*rate) }
