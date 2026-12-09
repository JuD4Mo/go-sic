package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/JuD4Mo/go-sic/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// input is the pointer state for one tick.
type input struct {
	x, y          float64
	down, pressed bool // held, went down this tick
	released      bool
	wheel         float64
	double        bool // second press within the double-click window
	right         bool // secondary button went down this tick
	pointer       bool // a widget under the cursor is clickable
	captured      bool // a popup owns the pointer this tick
	textCursor    bool // a text field is under the cursor
}

func (in *input) over(x, y, w, h float64) bool {
	return !in.captured && in.x >= x && in.x < x+w && in.y >= y && in.y < y+h
}

// ui is an immediate-mode pass: the same code lays out, handles input
// (draw == false, during Update) and paints (draw == true, during Draw).
type ui struct {
	dst    *ebiten.Image
	draw   bool
	in     *input
	s      float64 // device scale
	t      *Type
	active *string // id of the control being dragged
	hot    *string // id of the control under the cursor (input pass only)
	tip    *string // tooltip of the control under the cursor
	edit   *editState
	// ox, oy shift drawing: chrome is painted into its own layer.
	ox, oy float64
}

func (u *ui) hover(id string, x, y, w, h float64) bool {
	if !u.in.over(x, y, w, h) {
		return false
	}
	if !u.draw && u.hot != nil {
		*u.hot = id
	}
	return true
}

func (u *ui) text(str string, face *text.GoTextFace, x, y float64, c color.Color, align text.Align) {
	if !u.draw {
		return
	}
	str = L(str)
	op := &text.DrawOptions{}
	op.GeoM.Translate(math.Round(x-u.ox), math.Round(y-u.oy))
	op.ColorScale.ScaleWithColor(c)
	op.PrimaryAlign = align
	text.Draw(u.dst, str, face, op)
}

// textMid writes str vertically centred on cy.
func (u *ui) textMid(str string, face *text.GoTextFace, x, cy float64, c color.Color, align text.Align) {
	m := face.Metrics()
	u.text(str, face, x, cy-(m.HAscent+m.HDescent)/2, c, align)
}

func (u *ui) rect(x, y, w, h float64, c color.Color) {
	if u.draw {
		render.Fill(u.dst, float32(x-u.ox), float32(y-u.oy), float32(w), float32(h), c)
	}
}

func (u *ui) dot(x, y, r float64, c color.Color) {
	if u.draw {
		vector.FillCircle(u.dst, float32(x-u.ox), float32(y-u.oy), float32(r), c, true)
	}
}

func (u *ui) ring(x, y, r, w float64, c color.Color) {
	if u.draw {
		vector.StrokeCircle(u.dst, float32(x-u.ox), float32(y-u.oy), float32(r), float32(w), c, true)
	}
}

// chevron points right when closed, down when open.
func (u *ui) chevron(x, y float64, open bool, c color.Color) {
	if !u.draw {
		return
	}
	s := 4 * u.s
	var p vector.Path
	x, y = x-u.ox, y-u.oy
	if open {
		p.MoveTo(float32(x-s), float32(y-s*0.5))
		p.LineTo(float32(x), float32(y+s*0.5))
		p.LineTo(float32(x+s), float32(y-s*0.5))
	} else {
		p.MoveTo(float32(x-s*0.5), float32(y-s))
		p.LineTo(float32(x+s*0.5), float32(y))
		p.LineTo(float32(x-s*0.5), float32(y+s))
	}
	strokePath(u.dst, &p, 1.6*u.s, c)
}

// arrow is a small chevron pointing left (dir -1) or right (dir 1).
func (u *ui) arrow(x, y, dir float64, c color.Color) {
	if !u.draw {
		return
	}
	k := 3.5 * u.s
	var p vector.Path
	x, y = x-u.ox, y-u.oy
	p.MoveTo(float32(x-dir*k*0.5), float32(y-k))
	p.LineTo(float32(x+dir*k*0.5), float32(y))
	p.LineTo(float32(x-dir*k*0.5), float32(y+k))
	strokePath(u.dst, &p, 1.6*u.s, c)
}

// section is a foldable group head: a pigment mark, the name, a chevron.
func (u *ui) section(id, name string, pigment color.NRGBA, open *bool, x, y, w float64) (float64, bool) {
	h := 46 * u.s
	hov := u.hover("sec:"+id, x-12*u.s, y, w+24*u.s, h)
	if !u.draw {
		if hov {
			u.in.pointer = true
			if u.in.pressed {
				*open = !*open
			}
		}
		return y + h, *open
	}
	u.rect(x-16*u.s, y, w+32*u.s, 1*u.s, Border)
	cy := y + h/2
	if hov {
		u.rect(x-16*u.s, y+1*u.s, w+32*u.s, h-1*u.s, Hover)
	}
	// A small leaf of the section's pigment: identity in the structure.
	u.box(x, cy-5*u.s, 10*u.s, 10*u.s, 5*u.s, pigment, nil)
	u.textMid(name, u.t.Section, x+20*u.s, cy, Text, text.AlignStart)
	u.chevron(x+w-6*u.s, cy, *open, TextMuted)
	return y + h, *open
}

// slider edits *v in [lo, hi]: drag the track, type into the value chip,
// or use the arrow keys while hovered. The wheel only scrolls the inspector,
// so scrolling never changes a value. Double-click restores def. Returns
// the y below and whether *v changed.
func (u *ui) slider(id, label string, v *float64, lo, hi, def float64, format string, x, y, w float64) (float64, bool) {
	h := 52 * u.s
	trackY := y + 36*u.s
	frac := min(max((*v-lo)/(hi-lo), 0), 1)
	hx := x + frac*w
	hov := u.hover(id, x-8*u.s, y, w+16*u.s, h)
	active := *u.active == id
	changed := false
	editing := u.edit != nil && u.edit.id == id

	// The value chip, which turns into a field when clicked.
	val := fmt.Sprintf(format, *v)
	if editing {
		val = u.edit.buf
	}
	vw, _ := text.Measure(val, u.t.Value, 0)
	cw := vw + 14*u.s
	if editing {
		cw = max(cw, 64*u.s)
	}
	cx, cy, chh := x+w-cw, y+1*u.s, 24*u.s
	chipHov := u.in.over(cx-4*u.s, cy-2*u.s, cw+8*u.s, chh+4*u.s)

	if !u.draw {
		if editing {
			u.edit.seen = true
			if chipHov {
				u.in.textCursor = true
			}
			nv, ok := u.edit.typing(lo, hi)
			if !ok && u.edit.id == id && u.in.pressed && !chipHov {
				nv, ok = u.edit.commit(lo, hi) // a click elsewhere commits
			}
			if ok && nv != *v {
				*v, changed = nv, true
			}
			return y + h, changed
		}
		step := (hi - lo) / 100
		// While another field is being edited, a click here only commits that
		// edit (its slider sees the same press), so nothing typed is lost.
		blur := u.edit != nil && u.edit.id != ""
		if blur && u.in.pressed {
			return y + h, false
		}
		if chipHov && u.edit != nil {
			u.in.textCursor = true
			if u.tip != nil {
				*u.tip = "clic para escribir un valor"
			}
			if u.in.pressed {
				u.edit.id, u.edit.all, u.edit.seen = id, true, true
				u.edit.buf = strings.TrimPrefix(fmt.Sprintf(format, *v), "+")
				return y + h, false
			}
		} else if hov {
			u.in.pointer = true
			if u.tip != nil {
				*u.tip = "doble clic: valor por defecto · flechas: ajuste fino"
			}
			switch {
			case u.in.double:
				*v, changed = def, true
			case u.in.pressed:
				*u.active, active = id, true
			}
		}
		if hov {
			if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) || inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
				*v, changed = min(*v+step, hi), true
			}
			if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
				*v, changed = max(*v-step, lo), true
			}
		}
		if active && u.in.down && !changed {
			nv := lo + min(max((u.in.x-x)/w, 0), 1)*(hi-lo)
			if nv != *v {
				*v, changed = nv, true
			}
		}
		return y + h, changed
	}

	lc := TextSoft
	if hov || active || editing {
		lc = Text
	}
	u.textMid(label, u.t.Label, x, y+13*u.s, lc, text.AlignStart)
	// The value sits in a chip: precise, readable, the technical register.
	switch {
	case editing:
		u.box(cx-2*u.s, cy-2*u.s, cw+4*u.s, chh+4*u.s, 8*u.s, AccentWash, nil)
		u.box(cx, cy, cw, chh, 6*u.s, Raised, Accent)
		tx := cx + cw - 7*u.s
		if u.edit.all && val != "" {
			u.box(tx-vw-2*u.s, cy+4*u.s, vw+4*u.s, chh-8*u.s, 3*u.s, fade(Sky, 0.28), nil)
		} else {
			u.rect(tx+1*u.s, cy+5*u.s, 1.5*u.s, chh-10*u.s, Accent) // caret
		}
		u.textMid(val, u.t.Value, tx, cy+chh/2, Text, text.AlignEnd)
	default:
		chipC := Border
		if *v != def {
			chipC = BorderHard
		}
		if chipHov {
			chipC = Accent
		}
		u.box(cx, cy, cw, chh, 6*u.s, Raised, chipC)
		u.textMid(val, u.t.Value, cx+cw/2, cy+chh/2, Text, text.AlignCenter)
	}

	t := 4 * u.s
	u.box(x, trackY-t/2, w, t, t/2, Border, nil)
	if hx > x {
		u.box(x, trackY-t/2, max(hx-x, t), t, t/2, Accent, nil)
	}
	dx := x + (def-lo)/(hi-lo)*w
	u.rect(dx-0.5*u.s, trackY+5*u.s, 1*u.s, 4*u.s, TextMuted)
	r := 8 * u.s
	if hov && !chipHov || active {
		r = 9 * u.s
	}
	u.dot(hx, trackY+1*u.s, r+1*u.s, color.NRGBA{0, 0, 0, 0x22}) // soft lift
	u.dot(hx, trackY, r, Raised)
	ring := Accent
	if active {
		ring = Selected
	}
	u.ring(hx, trackY, r-1*u.s, 2*u.s, ring)
	return y + h, false
}

// toggle is a switch: a pill whose knob slides right when on.
func (u *ui) toggle(id, label string, on *bool, x, y, w float64) (float64, bool) {
	h := 38 * u.s
	hov := u.hover(id, x-6*u.s, y, w+12*u.s, h)
	if !u.draw {
		if hov {
			u.in.pointer = true
			if u.in.pressed {
				*on = !*on
				return y + h, true
			}
		}
		return y + h, false
	}
	lc := TextSoft
	if hov || *on {
		lc = Text
	}
	cy := y + h/2
	u.textMid(label, u.t.Label, x, cy, lc, text.AlignStart)
	sw, sh := 36*u.s, 20*u.s
	sx := x + w - sw
	track := BorderHard
	if *on {
		track = Accent
	}
	u.box(sx, cy-sh/2, sw, sh, sh/2, track, nil)
	kx := sx + sh/2
	if *on {
		kx = sx + sw - sh/2
	}
	u.dot(kx, cy, sh/2-2.5*u.s, OnAccent)
	return y + h, false
}

// option is one choice in a segmented control.
type option struct{ value, label string }

// segmented is a pill of options; the chosen one is lifted onto a raised
// segment. Returns the y below and the new value if it changed.
func (u *ui) segmented(id string, opts []option, cur string, x, y, w float64) (float64, string, bool) {
	h := 34 * u.s
	pad := 3 * u.s
	cw := (w - 2*pad) / float64(len(opts))
	picked, changed := cur, false
	u.box(x, y, w, h, 9*u.s, color.NRGBA{0x29, 0x28, 0x24, 0x0F}, nil)
	for i, o := range opts {
		ox := x + pad + float64(i)*cw
		hov := u.hover(id+":"+o.value, ox, y, cw, h)
		sel := o.value == cur
		if !u.draw {
			if hov {
				u.in.pointer = true
				if u.in.pressed && !sel {
					picked, changed = o.value, true
				}
			}
			continue
		}
		face, c := u.t.Label, TextSoft
		if sel {
			u.shadow(ox, y+pad, cw, h-2*pad, 7*u.s, 0.05)
			u.box(ox, y+pad, cw, h-2*pad, 7*u.s, Raised, nil)
			face, c = u.t.Strong, Text
		} else if hov {
			c = Text
		}
		u.textMid(o.label, face, ox+cw/2, y+h/2, c, text.AlignCenter)
	}
	return y + h, picked, changed
}

// Button kinds.
const (
	primary = iota
	secondary
	ghost
)

// button is a rounded button with an optional leading icon. w <= 0 sizes it
// to its content. Returns its width and whether it was clicked.
func (u *ui) button(id, label, icon string, kind int, x, y, w float64) (float64, bool) {
	h := 34 * u.s
	label = L(label)
	tw, _ := text.Measure(label, u.t.Strong, 0)
	iw := 0.0
	if icon != "" {
		iw = 18*u.s + 8*u.s
		if label == "" {
			iw = 18 * u.s
		}
	}
	if w <= 0 {
		w = tw + iw + 28*u.s
		if label == "" {
			w = h
		}
	}
	hov := u.hover(id, x, y, w, h)
	if !u.draw {
		if hov {
			u.in.pointer = true
			return w, u.in.pressed
		}
		return w, false
	}
	fg := Text
	switch kind {
	case primary:
		bg := Accent
		if hov {
			bg = mix(Accent, Charcoal, 0.35)
		}
		u.shadow(x, y, w, h, 9*u.s, 0.06)
		u.box(x, y, w, h, 9*u.s, bg, nil)
		fg = OnAccent
	case secondary:
		bg := Raised
		if hov {
			bg = mix(Raised, Workspace, 0.5)
		}
		u.box(x, y, w, h, 9*u.s, bg, BorderHard)
	default:
		if hov {
			u.box(x, y, w, h, 9*u.s, Hover, nil)
		}
		fg = Accent
	}
	cx := x + (w-(tw+iw))/2
	if icon != "" {
		u.icon(icon, cx, y+(h-18*u.s)/2, 18*u.s, fg)
		cx += iw
	}
	if label != "" {
		u.textMid(label, u.t.Strong, cx, y+h/2, fg, text.AlignStart)
	}
	return w, false
}

// iconButton is a square tool button; on marks a mode that is engaged.
func (u *ui) iconButton(id, icon, tip string, x, y, size float64, on bool) bool {
	hov := u.hover(id, x, y, size, size)
	if !u.draw {
		if hov {
			u.in.pointer = true
			if u.tip != nil {
				*u.tip = tip
			}
			return u.in.pressed
		}
		return false
	}
	c := TextSoft
	switch {
	case on:
		u.box(x, y, size, size, 9*u.s, AccentWash, nil)
		c = Accent
	case hov:
		u.box(x, y, size, size, 9*u.s, Hover, nil)
		c = Text
	}
	is := 20 * u.s
	u.icon(icon, x+(size-is)/2, y+(size-is)/2, is, c)
	return false
}

// tab is one entry of a tab bar.
type tab struct{ value, label, icon string }

// tabs lays out a tab bar across w; the chosen tab is underlined with a
// pigment stroke.
func (u *ui) tabs(id string, items []tab, cur string, x, y, w float64) (float64, string, bool) {
	h := 46 * u.s
	cw := w / float64(len(items))
	picked, changed := cur, false
	for i, it := range items {
		tx := x + float64(i)*cw
		hov := u.hover(id+":"+it.value, tx, y, cw, h)
		sel := it.value == cur
		if !u.draw {
			if hov {
				u.in.pointer = true
				if u.in.pressed && !sel {
					picked, changed = it.value, true
				}
			}
			continue
		}
		c, face := TextSoft, u.t.Label
		if sel {
			c, face = Text, u.t.Strong
		} else if hov {
			c = Text
		}
		it.label = L(it.label)
		tw, _ := text.Measure(it.label, face, 0)
		iw := 18 * u.s
		gx := tx + (cw-(tw+iw+7*u.s))/2
		u.icon(it.icon, gx, y+(h-iw)/2, iw, c)
		u.textMid(it.label, face, gx+iw+7*u.s, y+h/2, c, text.AlignStart)
		if sel {
			u.box(tx+10*u.s, y+h-3*u.s, cw-20*u.s, 3*u.s, 1.5*u.s, Selected, nil)
		}
	}
	u.rect(x, y+h-1*u.s, w, 1*u.s, Border)
	return y + h, picked, changed
}

// swatches is a row of colour discs; the chosen one is ringed. It returns
// the y below, the picked hex if changed, and the hovered name.
func (u *ui) swatches(id string, list []Swatch, cur string, x, y, w float64, chosen func(i int) bool) (float64, string, bool, string) {
	r := 11 * u.s
	step := min(w/float64(len(list)), 36*u.s)
	picked, changed, name := cur, false, ""
	for i, sw := range list {
		cx := x + r + 3*u.s + float64(i)*step
		cy := y + 17*u.s
		hov := u.hover(id+":"+sw.Hex, cx-step/2, cy-17*u.s, step, 34*u.s)
		sel := equalHex(sw.Hex, cur) && (chosen == nil || chosen(i))
		if hov {
			name = sw.Name
		}
		if !u.draw {
			if hov {
				u.in.pointer = true
				if u.tip != nil {
					*u.tip = L(sw.Name) + "  " + sw.Hex
				}
				if u.in.pressed {
					picked, changed = sw.Hex, true
				}
			}
			continue
		}
		c := hexColor(sw.Hex)
		u.dot(cx, cy, r, c)
		u.ring(cx, cy, r, 1*u.s, color.NRGBA{0, 0, 0, 0x26})
		if sel {
			u.ring(cx, cy, r+4*u.s, 2*u.s, Accent)
		} else if hov {
			u.ring(cx, cy, r+4*u.s, 1.5*u.s, BorderHard)
		}
	}
	return y + 38*u.s, picked, changed, name
}

func equalHex(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		x, y := a[i], b[i]
		if 'a' <= x && x <= 'z' {
			x -= 32
		}
		if 'a' <= y && y <= 'z' {
			y -= 32
		}
		if x != y {
			return false
		}
	}
	return true
}

func hexColor(h string) color.NRGBA {
	r, g, b := hexRGB(h)
	return color.NRGBA{r, g, b, 255}
}

// para writes str wrapped to width w and returns the y below it.
func (u *ui) para(str string, face *text.GoTextFace, x, y, w float64, c color.Color) float64 {
	lh := face.Size * 1.45
	str = L(str)
	line := ""
	flush := func() {
		u.text(line, face, x, y, c, text.AlignStart)
		y += lh
		line = ""
	}
	for _, word := range strings.Fields(str) {
		try := word
		if line != "" {
			try = line + " " + word
		}
		if tw, _ := text.Measure(try, face, 0); tw > w && line != "" {
			flush()
			line = word
		} else {
			line = try
		}
	}
	if line != "" {
		flush()
	}
	return y
}

// textInput is a one-line field for free text, shown in the glyph face.
// Edits apply live; it returns the new text and whether it changed.
func (u *ui) textInput(id, value, placeholder string, x, y, w float64) (float64, string, bool) {
	h := 36 * u.s
	editing := u.edit != nil && u.edit.id == id
	hov := u.hover(id, x, y, w, h)
	if !u.draw {
		if hov {
			u.in.textCursor = true
		}
		if editing {
			u.edit.seen = true
			changed := u.edit.typeText(48)
			if u.edit.id == id && u.in.pressed && !hov {
				u.edit.id = "" // a click elsewhere ends the edit
			}
			return y + h, u.edit.buf, changed && u.edit.buf != value
		}
		if hov && u.in.pressed && u.edit != nil && u.edit.id == "" {
			u.edit.id, u.edit.buf, u.edit.orig, u.edit.all, u.edit.seen = id, value, value, false, true
		}
		return y + h, value, false
	}
	str := value
	if editing {
		str = u.edit.buf
	}
	border := Border
	switch {
	case editing:
		u.box(x-2*u.s, y-2*u.s, w+4*u.s, h+4*u.s, 10*u.s, AccentWash, nil)
		border = Accent
	case hov:
		border = BorderHard
	}
	u.box(x, y, w, h, 8*u.s, Raised, border)
	tx := x + 12*u.s
	if str == "" && !editing {
		u.textMid(placeholder, u.t.Small, tx, y+h/2, TextMuted, text.AlignStart)
	} else {
		// Spaces matter in a ramp: show them as faint dots.
		u.textMid(str, u.t.Glyphs, tx, y+h/2, Text, text.AlignStart)
		adv, _ := text.Measure(" ", u.t.Glyphs, 0)
		for i, r := range []rune(str) {
			if r == ' ' {
				u.dot(tx+(float64(i)+0.5)*adv, y+h/2+1*u.s, 1.5*u.s, BorderHard)
			}
		}
	}
	if editing {
		tw, _ := text.Measure(str, u.t.Glyphs, 0)
		u.rect(tx+tw+1*u.s, y+8*u.s, 1.5*u.s, h-16*u.s, Accent)
	}
	return y + h, str, false
}
