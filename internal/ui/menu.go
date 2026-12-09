package ui

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// menuItem is one line of a context menu; an empty label is a divider.
type menuItem struct {
	label, keys string
	run         func()
	on          bool // shows a check
}

// menu is the open context menu, if any.
type menu struct {
	open  bool
	x, y  float64
	items []menuItem
}

func (a *App) stageMenu(x, y float64) {
	items := []menuItem{
		{label: "Copiar texto", keys: "Ctrl C", run: func() { a.copy(false) }},
		{label: "Copiar ANSI", keys: "Ctrl Mayús C", run: func() { a.copy(true) }},
		{label: "Exportar PNG…", keys: "Ctrl E", run: func() { a.export("png") }},
		{},
		{label: "Encajar en la vista", keys: "Ctrl 0", run: a.view.reset},
		{label: "Tamaño real de celda", keys: "", run: a.actualSize},
		{},
		{label: "Cuadrícula de celdas", keys: "G", on: a.showGrid, run: func() { a.showGrid = !a.showGrid }},
		{label: "Comparar con el original", keys: "C", on: a.tool == toolCompare, run: func() { a.toggleTool(toolCompare) }},
		{label: "Modo lienzo", keys: "F", run: func() { a.setFocus(true) }},
	}
	a.menu = menu{open: true, x: x, y: y, items: items}
}

const (
	menuW     = 264.0
	menuRowH  = 32.0
	menuSepH  = 11.0
	menuPadV  = 6.0
	tooltipIn = 0.55 // seconds of hover before a tooltip shows
)

func (m *menu) size(s float64) (w, h float64) {
	h = 2 * menuPadV
	for _, it := range m.items {
		if it.label == "" {
			h += menuSepH
		} else {
			h += menuRowH
		}
	}
	return menuW * s, h * s
}

// place keeps the menu inside the window.
func (a *App) menuRect() (x, y, w, h float64) {
	w, h = a.menu.size(a.s)
	x = min(a.menu.x, float64(a.w)-w-8*a.s)
	y = min(a.menu.y, float64(a.h)-h-8*a.s)
	return
}

// handleMenu runs the menu's input. It returns true while the menu owns the
// pointer, so nothing underneath reacts.
func (a *App) handleMenu() bool {
	if !a.menu.open {
		return false
	}
	x, y, w, h := a.menuRect()
	in := &a.in
	inside := in.x >= x && in.x < x+w && in.y >= y && in.y < y+h
	if (in.pressed || in.right) && !inside {
		a.menu.open = false
		return true
	}
	if !inside {
		return true
	}
	a.in.pointer = true
	if in.pressed {
		iy := y + menuPadV*a.s
		for _, it := range a.menu.items {
			rh := menuRowH * a.s
			if it.label == "" {
				iy += menuSepH * a.s
				continue
			}
			if in.y >= iy && in.y < iy+rh {
				a.menu.open = false
				if it.run != nil {
					it.run()
				}
				break
			}
			iy += rh
		}
	}
	return true
}

func (a *App) drawMenu(u *ui) {
	if !a.menu.open {
		return
	}
	s := a.s
	x, y, w, h := a.menuRect()
	u.shadow(x, y, w, h, 10*s, 0.10)
	u.box(x, y, w, h, 10*s, Raised, Border)
	iy := y + menuPadV*s
	for _, it := range a.menu.items {
		if it.label == "" {
			u.rect(x+10*s, iy+menuSepH*s/2, w-20*s, 1*s, Border)
			iy += menuSepH * s
			continue
		}
		rh := menuRowH * s
		hov := a.in.x >= x && a.in.x < x+w && a.in.y >= iy && a.in.y < iy+rh
		if hov {
			u.box(x+5*s, iy, w-10*s, rh, 7*s, AccentWash, nil)
		}
		if it.on {
			u.icon("check", x+12*s, iy+(rh-16*s)/2, 16*s, Accent)
		}
		u.textMid(it.label, u.t.Label, x+36*s, iy+rh/2, Text, text.AlignStart)
		if it.keys != "" {
			u.textMid(it.keys, u.t.Status, x+w-14*s, iy+rh/2, TextMuted, text.AlignEnd)
		}
		iy += rh
	}
}

// drawTip shows the hovered control's tooltip after a short rest.
func (a *App) drawTip(u *ui) {
	if a.tip == "" || a.tipT < tooltipIn || a.in.down || a.menu.open {
		return
	}
	s := a.s
	tip := L(a.tip)
	tw, _ := text.Measure(tip, a.t.Small, 0)
	w, h := tw+22*s, 30*s
	x := min(a.in.x+14*s, float64(a.w)-w-8*s)
	y := a.in.y + 22*s
	if y+h > float64(a.h)-4*s {
		y = a.in.y - h - 10*s
	}
	u.shadow(x, y, w, h, 8*s, 0.10)
	u.box(x, y, w, h, 8*s, Charcoal, nil)
	u.textMid(tip, a.t.Small, x+11*s, y+h/2, Raised, text.AlignStart)
}
