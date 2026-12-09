package ui

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// panel is the inspector: a tab bar, then the tab's content in a scrolling
// column. Runs in both passes.
func (a *App) panel(u *ui) {
	if a.focus {
		return
	}
	s := a.s
	px := a.panelX()
	pw := a.panelW()
	y := topH * s
	if a.tab == "" {
		a.tab = "adjust"
	}
	_, v, ok := u.tabs("tabs", []tab{{"adjust", "Ajustes", "sliders"}, {"presets", "Presets", "presets"}, {"export", "Exportar", "export"}},
		a.tab, px+8*s, y+4*s, pw-16*s)
	if ok {
		a.tab = v
		a.scroll = 0
	}
	top := y + 54*s
	bottom := float64(a.h) - statusH*s
	x := px + panelPadX*s
	w := pw - 2*panelPadX*s

	// Content scrolls inside its band; draw it clipped there.
	cu := *u
	if u.draw {
		cu.dst = u.dst.SubImage(image.Rect(int(px), int(top), int(px+pw), int(bottom))).(*ebiten.Image)
	}
	in := *u.in
	if !in.over(px, top, pw, bottom-top) {
		in.captured = true // pointer outside the band: content ignores it
	}
	cu.in = &in
	yy := top + 8*s - a.scroll
	switch a.tab {
	case "presets":
		yy = a.presetsTab(&cu, x, yy, w)
	case "export":
		yy = a.exportTab(&cu, x, yy, w)
	default:
		yy = a.adjustTab(&cu, x, yy, w)
	}
	u.in.pointer = u.in.pointer || in.pointer
	u.in.textCursor = u.in.textCursor || in.textCursor

	if !u.draw {
		overflow := yy + a.scroll - bottom + 24*s
		switch {
		case overflow <= 0:
			a.scroll = 0
		case u.in.over(px, top, pw, bottom-top) && a.active == "":
			a.scroll = min(max(a.scroll-u.in.wheel*40*s, 0), overflow)
		default:
			a.scroll = min(a.scroll, overflow)
		}
	} else if a.scroll > 0 {
		// A soft fade tells there is more above.
		for i := range 8 {
			u.rect(px+1*s, top+float64(i)*2*s, pw, 2*s, fade(Surface, 0.9-float64(i)*0.11))
		}
	}
}

// fold returns the open flag of a group, starting at def.
func (a *App) fold(id string, def bool) *bool {
	if a.open == nil {
		a.open = map[string]*bool{}
	}
	p, ok := a.open[id]
	if !ok {
		v := def
		p = &v
		a.open[id] = p
	}
	return p
}

func (a *App) adjustTab(u *ui, x, y, w float64) float64 {
	s := a.s
	st := &a.settings
	grid := func(ok bool) {
		if ok {
			a.gridDirty = true
		}
	}
	sheet := func(ok bool) {
		if ok {
			a.sheetDirty = true
		}
	}
	gap := 10 * s
	var ok bool
	var v string

	// Conversión
	ny, open := u.section("conv", "Conversión", Teal, a.fold("conv", true), x, y, w)
	y = ny
	if open {
		y, v, ok = u.segmented("style", []option{{"glifos", "Caracteres"}, {"puntos", "Puntos"}, {"braille", "Braille"}},
			string(st.Style), x, y, w)
		if ok {
			st.Style = core.Style(v)
			a.cellsDirty = true
		}
		y += 8 * s
		cols := float64(st.Cols)
		y, ok = u.slider("cols", "Columnas", &cols, 24, 400, 120, "%.0f", x, y, w)
		if ok {
			st.Cols = int(math.Round(cols))
		}
		if st.Style == core.StyleGlyphs || st.Style == "" {
			u.text("JUEGO DE CARACTERES", a.t.Tiny, x, y+4*s, TextMuted, text.AlignStart)
			y = a.rampList(u, st, x, y+26*s, w)
			y += 6 * s
			y, ok = u.toggle("edges", "Trazar contornos", &st.Edges, x, y, w)
			grid(ok)
			if st.Edges {
				y, ok = u.slider("edge", "Intensidad del trazo", &st.EdgeAmount, 0, 1, 0.5, "%.2f", x, y, w)
				grid(ok)
			}
		}
		if st.Style != core.StyleBraille {
			u.text("DIFUSIÓN", a.t.Tiny, x, y+8*s, TextMuted, text.AlignStart)
			y += 30 * s
			y, v, ok = u.segmented("dither", []option{{"ninguna", "No"}, {"bayer", "Bayer"}, {"floyd", "Floyd"}, {"atkinson", "Atkinson"}},
				string(st.Dither), x, y, w)
			if ok {
				st.Dither = core.Dither(v)
				a.gridDirty = true
			}
		}
		y += 14*s + gap
	}

	// Tono
	ny, open = u.section("tone", "Tono", Coral, a.fold("tone", true), x, y, w)
	y = ny
	if open {
		y, ok = u.slider("bri", "Luz", &st.Brightness, -1, 1, 0, "%+.2f", x, y, w)
		grid(ok)
		y, ok = u.slider("con", "Contraste", &st.Contrast, -1, 1, 0, "%+.2f", x, y, w)
		grid(ok)
		y, ok = u.slider("gam", "Gamma", &st.Gamma, 0.3, 3, 1, "%.2f", x, y, w)
		grid(ok)
		y, ok = u.toggle("auto", "Niveles automáticos", &st.AutoLevels, x, y, w)
		grid(ok)
		y, ok = u.toggle("inv", "Invertir", &st.Invert, x, y, w)
		grid(ok)
		y += gap
	}

	// Color
	ny, open = u.section("color", "Color", Sky, a.fold("color", true), x, y, w)
	y = ny
	if open {
		y, v, ok = u.segmented("cmode", []option{{string(core.ColorSource), "Original"}, {string(core.ColorInk), "Monocromo"}},
			string(st.Color), x, y, w)
		if ok {
			st.Color = core.ColorMode(v)
			a.gridDirty = true
		}
		y += 8 * s
		if st.Color == core.ColorSource {
			y, ok = u.slider("sat", "Saturación", &st.Saturation, 0, 2, 1, "%.2f", x, y, w)
			grid(ok)
		} else {
			u.text("TINTA", a.t.Tiny, x, y+4*s, TextMuted, text.AlignStart)
			u.text(strings.ToUpper(st.Ink), a.t.Value, x+w, y+3*s, TextSoft, text.AlignEnd)
			var hex string
			y, hex, ok, _ = u.swatches("ink", Inks, st.Ink, x, y+24*s, w, nil)
			if ok {
				st.Ink = hex
				a.gridDirty = true
			}
		}
		u.text("FONDO", a.t.Tiny, x, y+8*s, TextMuted, text.AlignStart)
		bgLabel := strings.ToUpper(st.Paper)
		if st.Transparent {
			bgLabel = "TRANSPARENTE"
		}
		u.text(bgLabel, a.t.Value, x+w, y+7*s, TextSoft, text.AlignEnd)
		var hex string
		y, hex, ok, _ = u.swatches("bg", Grounds, st.Paper, x, y+28*s, w, func(int) bool { return !st.Transparent })
		if ok {
			st.Paper, st.Transparent = hex, false
			a.sheetDirty = true
		}
		y, ok = u.toggle("transp", "Fondo transparente", &st.Transparent, x, y, w)
		sheet(ok)
		y += gap
	}

	// Efectos: artistic, never applied unless asked for.
	ny, open = u.section("fx", "Efectos artísticos", Lime, a.fold("fx", false), x, y, w)
	y = ny
	if open {
		y = u.para("Opcionales. No forman parte de la conversión y vienen apagados.", a.t.Small, x, y, w, TextMuted) + 6*s
		y, ok = u.slider("pig", "Pigmento", &st.Pigment, 0, 1, 0, "%.2f", x, y, w)
		sheet(ok)
		y, ok = u.slider("wash", "Lavado de acuarela", &st.Wash, 0, 1, 0, "%.2f", x, y, w)
		sheet(ok)
		y, ok = u.slider("margin", "Margen", &st.Margin, 0, 0.3, 0, "%.2f", x, y, w)
		sheet(ok)
		y, ok = u.toggle("paper", "Textura de papel", &st.PaperTexture, x, y, w)
		sheet(ok)
		y += gap
	}
	u.rect(x-16*s, y, w+32*s, 1*s, Border)
	return y
}

// rampList shows the character sets: name, preview, and whether the set is
// strict ASCII or needs Unicode.
func (a *App) rampList(u *ui, st *core.Settings, x, y, w float64) float64 {
	s := u.s
	h := 32 * s
	ramps := append(append([]core.Ramp{}, core.Ramps...), core.Ramp{ID: "custom", Label: "Propia", Chars: st.CustomChars})
	u.box(x, y, w, h*float64(len(ramps))+8*s, 10*s, Raised, Border)
	y += 4 * s
	for _, r := range ramps {
		hov := u.hover("ramp:"+r.ID, x, y, w, h)
		sel := st.Ramp == r.ID
		if !u.draw {
			if hov {
				u.in.pointer = true
				if u.in.pressed && !sel {
					st.Ramp = r.ID
					if r.ID == "custom" && len([]rune(st.CustomChars)) < 2 {
						st.CustomChars = "@%#*+=-:. "
					}
					a.gridDirty = true
				}
			}
			y += h
			continue
		}
		face, c := u.t.Label, TextSoft
		switch {
		case sel:
			u.box(x+4*s, y, w-8*s, h, 7*s, AccentWash, nil)
			face, c = u.t.Strong, Text
		case hov:
			u.box(x+4*s, y, w-8*s, h, 7*s, Hover, nil)
			c = Text
		}
		u.textMid(r.Label, face, x+14*s, y+h/2, c, text.AlignStart)
		if !r.ASCII() {
			u.box(x+112*s, y+h/2-9*s, 54*s, 18*s, 9*s, nil, BorderHard)
			u.textMid("Unicode", a.t.Tiny, x+139*s, y+h/2, TextMuted, text.AlignCenter)
		}
		preview := []rune(strings.TrimRight(r.Chars, " "))
		if len(preview) > 10 {
			preview = preview[:10]
		}
		u.textMid(string(preview), a.t.Glyphs, x+w-14*s, y+h/2, c, text.AlignEnd)
		y += h
	}
	y += 4 * s
	if st.Ramp == "custom" {
		y += 10 * s
		var v string
		var ok bool
		y, v, ok = u.textInput("customRamp", st.CustomChars, "Escribe tus caracteres", x, y, w)
		if ok {
			st.CustomChars = v
			a.gridDirty = true
		}
		y = u.para("Del más denso al más claro; el último suele ser un espacio. Se aplica mientras escribes.", a.t.Small, x, y+8*s, w, TextMuted)
	}
	return y
}

// presetsTab shows every preset as a card previewing the current picture.
func (a *App) presetsTab(u *ui, x, y, w float64) float64 {
	s := a.s
	if a.pic == nil {
		return u.para("Abre una imagen para ver cada preset aplicado a ella.", a.t.Small, x, y+8*s, w, TextMuted) + 10*s
	}
	y = u.para("Cada preset parte de tu imagen y conserva el número de columnas.", a.t.Small, x, y+2*s, w, TextMuted) + 10*s
	gap := 12 * s
	cw := (w - gap) / 2
	ch := cw*0.72 + 34*s
	for i, p := range core.Presets {
		cx := x + float64(i%2)*(cw+gap)
		cy := y + float64(i/2)*(ch+gap)
		hov := u.hover("preset:"+p.ID, cx, cy, cw, ch)
		sel := a.preset == p.ID
		if !u.draw {
			if hov {
				u.in.pointer = true
				if u.in.pressed {
					st := a.settings
					p.Apply(&st)
					a.applySettings(st, "")
					a.preset = p.ID
				}
			}
			continue
		}
		if hov || sel {
			u.shadow(cx, cy, cw, ch, 12*s, 0.05)
		}
		border := Border
		if sel {
			border = Accent
		}
		u.box(cx, cy, cw, ch, 12*s, Raised, border)
		if sel {
			u.box(cx+1*s, cy+1*s, cw-2*s, ch-2*s, 11*s, nil, Accent)
		}
		// Thumbnail area.
		tx, ty, tw, th := cx+6*s, cy+6*s, cw-12*s, cw*0.72-6*s
		a.drawThumb(u, i, tx, ty, tw, th)
		u.textMid(p.Name, u.t.Strong, cx+12*s, cy+ch-17*s, Text, text.AlignStart)
		if p.Artistic {
			u.box(cx+cw-24*s, cy+ch-23*s, 12*s, 12*s, 6*s, Lime, nil)
		}
	}
	rows := (len(core.Presets) + 1) / 2
	y += float64(rows)*(ch+gap) + 4*s
	u.box(x, y+4*s, 10*s, 10*s, 5*s, Lime, nil)
	u.text("usa efectos artísticos opcionales", a.t.Small, x+18*s, y, TextMuted, text.AlignStart)
	return y + 30*s
}

// exportTab chooses a format, its options, and runs the export.
func (a *App) exportTab(u *ui, x, y, w float64) float64 {
	s := a.s
	if a.exportKind == "" {
		a.exportKind = "png"
	}
	u.text("FORMATO", a.t.Tiny, x, y+4*s, TextMuted, text.AlignStart)
	y += 26 * s
	var v string
	var ok bool
	y, v, ok = u.segmented("fmt", []option{{"png", "PNG"}, {"svg", "SVG"}, {"html", "HTML"}, {"txt", "TXT"}, {"ansi", "ANSI"}}, a.exportKind, x, y, w)
	if ok {
		a.exportKind = v
	}
	desc := map[string]string{
		"png":  "Imagen de alta resolución, idéntica a lo que ves en el lienzo.",
		"svg":  "Texto vectorial: escala sin pérdida y sigue siendo editable.",
		"html": "Página autónoma con el texto coloreado, lista para la web.",
		"txt":  "Solo los caracteres. Sin color.",
		"ansi": "Texto con color de 24 bits para terminales modernas.",
	}[a.exportKind]
	y = u.para(desc, a.t.Small, x, y+10*s, w, TextSoft) + 12*s
	st := &a.settings
	if a.exportKind == "png" {
		ew := float64(a.exportW)
		y, ok = u.slider("exw", "Ancho en píxeles", &ew, 800, 8000, exportWidth, "%.0f", x, y, w)
		if ok {
			a.exportW = int(math.Round(ew/100) * 100)
		}
	}
	if a.exportKind != "txt" {
		y, ok = u.toggle("ex:transp", "Fondo transparente", &st.Transparent, x, y, w)
		if ok {
			a.sheetDirty = true
		}
	}
	if a.pic != nil {
		kind := "ASCII estricto"
		if !a.gridASCII {
			kind = "contiene caracteres Unicode"
		}
		u.text(fmt.Sprintf(L("Resultado: %s"), L(kind)), a.t.Small, x, y+6*s, TextMuted, text.AlignStart)
		y += 32 * s
	}
	y += 6 * s
	label := fmt.Sprintf(L("Exportar %s…"), strings.ToUpper(a.exportKind))
	if _, c := u.button("ex:go", label, "export", primary, x, y, w); c {
		a.export(a.exportKind)
	}
	y += 46 * s
	bw := (w - 10*s) / 2
	if _, c := u.button("ex:copy", "Copiar texto", "copy", secondary, x, y, bw); c {
		a.copy(false)
	}
	if _, c := u.button("ex:copyansi", "Copiar ANSI", "copy", secondary, x+bw+10*s, y, bw); c {
		a.copy(true)
	}
	return y + 50*s
}
