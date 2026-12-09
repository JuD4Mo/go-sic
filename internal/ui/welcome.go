package ui

import (
	"image"
	"math"

	"github.com/JuD4Mo/go-sic/internal/brand"
	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/JuD4Mo/go-sic/internal/render"
	"github.com/JuD4Mo/go-sic/internal/sample"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// example is a ready-made picture paired with a preset: a real conversion
// shown on the welcome screen, and a way in when clicked.
type example struct {
	name, preset string
	cols         int
	make         func() image.Image
}

var examples = []example{
	{"Paisaje", "original", 72, func() image.Image { return sample.Painting(1400, 1000) }},
	{"Esfera", "braille", 56, func() image.Image { return sample.Sphere(1000, 800) }},
	{"Emblema", "bloques", 48, func() image.Image { return sample.Emblem(900, 900) }},
	{"Pixel art", "terminal", 32, func() image.Image { return sample.Sprite(640, 640) }},
}

// welcomeState caches the composition and the example previews.
type welcomeState struct {
	art     *ebiten.Image // the composition, per size
	artKey  [3]float64
	page    *ebiten.Image // art + type + cards, per size and hover
	pageKey pageKey
	pics    []*picture
	thumbs  []*ebiten.Image
}

type pageKey struct {
	w, h, s float64
	hot     string
	ready   int
	busy    string
	lang    string
}

// stepExamples renders at most one missing example preview per tick.
func (a *App) stepExamples() bool {
	ws := &a.welcome
	if a.pic != nil || a.focus {
		return false
	}
	if ws.thumbs == nil {
		ws.thumbs = make([]*ebiten.Image, len(examples))
		ws.pics = make([]*picture, len(examples))
	}
	for i, ex := range examples {
		if ws.thumbs[i] != nil {
			continue
		}
		ws.pics[i] = newPicture(ex.make(), ex.name)
		p, _ := core.PresetByID(ex.preset)
		ws.thumbs[i] = a.renderPreview(ws.pics[i], p, ex.cols, 420)
		return true
	}
	return false
}

// welcomeLayout places the parts of the welcome screen in the stage.
type welcomeLayout struct {
	artX, artY, artS      float64 // composition box (square)
	colX, colW            float64 // text column
	kickerY, headY        float64
	cardsX, cardsY        float64
	cardW, cardH, cardGap float64
}

func (a *App) welcomeLayout() welcomeLayout {
	sx, sy, sw, sh := a.stage()
	s := a.s
	m := 56 * s
	var l welcomeLayout
	// The composition bleeds off the top right: it is a page, not a frame.
	l.colX = sx + m
	// The art takes the room the type leaves (the column keeps at least 470
	// units) and shows 94 % of itself: the rest bleeds off the edge.
	room := sx + sw - (l.colX + 470*s)
	l.artS = max(min(sh*1.0, sw*0.62, room/0.94), 200*s)
	l.artX = sx + sw - l.artS*0.94
	l.artY = sy + max((sh-l.artS)*0.3, -l.artS*0.05)
	l.colW = max(l.artX-l.colX-24*s, 340*s)
	l.kickerY = sy + max(sh*0.11, 40*s)
	l.headY = l.kickerY + 34*s
	l.cardGap = 14 * s
	l.cardW = min((sw*0.66-m-3*l.cardGap)/4, 190*s)
	l.cardH = l.cardW*0.78 + 50*s
	l.cardsX = l.colX
	l.cardsY = sy + sh - l.cardH - 40*s
	return l
}

// drawWelcome is the empty state: an editorial page. Runs in both passes;
// screen is nil in the input pass.
func (a *App) drawWelcome(screen *ebiten.Image, u *ui) {
	sx, sy, sw, sh := a.stage()
	s := a.s
	l := a.welcomeLayout()
	if u.draw {
		// The whole page is cached: it repaints only when the size, the
		// hovered control or a finished example preview changes.
		ws := &a.welcome
		key := [3]float64{sw, sh, s}
		if ws.art == nil || ws.artKey != key {
			if ws.art != nil {
				ws.art.Deallocate()
			}
			ws.art = ebiten.NewImage(max(int(sw), 1), max(int(sh), 1))
			ws.art.Fill(Raised)
			a.paintHero(ws.art, l.artX-sx, l.artY-sy, l.artS)
			ws.artKey = key
		}
		ready := 0
		for _, t := range ws.thumbs {
			if t != nil {
				ready++
			}
		}
		pk := pageKey{sw, sh, s, a.hot, ready, a.busy, Lang}
		if ws.page == nil || ws.page.Bounds() != ws.art.Bounds() {
			if ws.page != nil {
				ws.page.Deallocate()
			}
			ws.page = ebiten.NewImage(max(int(sw), 1), max(int(sh), 1))
			ws.pageKey = pageKey{}
		}
		if ws.pageKey != pk {
			ws.page.Clear()
			ws.page.DrawImage(ws.art, nil)
			pu := *u
			pu.dst, pu.ox, pu.oy = ws.page, sx, sy
			a.welcomeContent(&pu, l)
			ws.pageKey = pk
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(sx, sy)
		screen.DrawImage(ws.page, op)
		return
	}
	a.welcomeContent(u, l)
}

// welcomeContent lays out (and, when drawing, paints) the type, actions and
// example cards of the welcome page.
func (a *App) welcomeContent(u *ui, l welcomeLayout) {
	s := a.s
	// Type: a kicker, a three-line headline, a short paragraph.
	u.text("ESTUDIO DE ARTE ASCII", a.t.Tiny, l.colX, l.kickerY, Accent, text.AlignStart)
	u.rect(l.colX, l.kickerY+22*s, 28*s, 2*s, Selected)
	y := l.headY
	lh := a.t.Display.Size * 1.04
	u.text("La imagen,", a.t.Display, l.colX-2*s, y, Text, text.AlignStart)
	u.text("escrita en", a.t.Display, l.colX-2*s, y+lh, Text, text.AlignStart)
	u.text("caracteres.", a.t.DisplaySerif, l.colX, y+2*lh-4*s, Selected, text.AlignStart)
	y += 3*lh + 30*s
	pw := min(l.colW, 430*s)
	y = u.para("Fotografías, ilustraciones, logotipos o pixel art, convertidos en texto que puedes ajustar, comparar y exportar con sus colores exactos.",
		a.t.Lead, l.colX, y, pw, TextSoft)
	y += 22 * s
	bw, c := u.button("w:open", "Abrir imagen", "open", primary, l.colX, y, 0)
	if c {
		a.openDialog()
	}
	if _, c := u.button("w:paste", "Pegar", "copy", secondary, l.colX+bw+10*s, y, 0); c {
		a.pasteImage()
	}
	u.text("o suelta un archivo en cualquier parte", a.t.Small, l.colX, y+46*s, TextMuted, text.AlignStart)

	// Examples: real conversions, each one a way in.
	if l.cardsY > y+80*s {
		u.text("EMPIEZA CON UN EJEMPLO", a.t.Tiny, l.cardsX, l.cardsY-28*s, TextMuted, text.AlignStart)
		for i, ex := range examples {
			x := l.cardsX + float64(i)*(l.cardW+l.cardGap)
			a.exampleCard(u, i, ex, x, l.cardsY, l.cardW, l.cardH)
		}
	}
}

func (a *App) exampleCard(u *ui, i int, ex example, x, y, w, h float64) {
	s := a.s
	hov := u.hover("ex:"+ex.name, x, y, w, h)
	if !u.draw {
		if hov {
			u.in.pointer = true
			if u.in.pressed && a.welcome.pics != nil && a.welcome.pics[i] != nil {
				a.openExample(i)
			}
		}
		return
	}
	lift := 0.0
	if hov {
		lift = 3 * s
	}
	y -= lift
	u.shadow(x, y, w, h, 12*s, 0.05+lift/s*0.02)
	border := Border
	if hov {
		border = BorderHard
	}
	u.box(x, y, w, h, 12*s, Raised, border)
	tx, ty, tw, th := x+6*s, y+6*s, w-12*s, h-56*s
	u.box(tx, ty, tw, th, 8*s, Workspace, nil)
	if ws := a.welcome.thumbs; ws != nil && ws[i] != nil {
		drawCover(u, ws[i], tx, ty, tw, th)
	}
	p, _ := core.PresetByID(ex.preset)
	u.text(ex.name, a.t.Strong, x+12*s, y+h-44*s, Text, text.AlignStart)
	u.text(p.Name, a.t.Small, x+12*s, y+h-24*s, TextMuted, text.AlignStart)
}

// openExample loads example i with its preset, keeping its columns.
func (a *App) openExample(i int) {
	ex := examples[i]
	a.setPicture(a.welcome.pics[i])
	p, _ := core.PresetByID(ex.preset)
	st := a.settings
	p.Apply(&st)
	a.applySettings(st, "")
	a.preset = p.ID
}

// paintHero lays the composition into a box of side size at (x, y): first
// the sun of characters, then the pigment masses over it.
func (a *App) paintHero(dst *ebiten.Image, x, y, size float64) {
	layers, sun := brand.Hero()
	k := size / 1000

	// The sun in type: dense at its heart, airy at its rim, like a lit
	// sphere rendered by the studio itself.
	ramp := []rune("@%#*+=-:.")
	cell := 17.0 // layout units per glyph row
	face := &text.GoTextFace{Source: a.faces.MonoMedium, Size: cell * 1.0 * k}
	adv := render.Advance100(a.faces.Mono) / 100 * cell
	minX, minY, maxX, maxY := brand.Bounds(sun)
	cx, cy, r := (minX+maxX)/2, (minY+maxY)/2, (maxX-minX)/2
	ink := mix(Ochre, Terracotta, 0.35)
	for gy := minY; gy < maxY; gy += cell {
		for gx := minX; gx < maxX; gx += adv {
			px, py := gx+adv/2, gy+cell/2
			// Lit from the upper left: tone falls off toward the lower right.
			dx, dy := (px-cx)/r, (py-cy)/r
			d2 := dx*dx + dy*dy
			if d2 >= 1 {
				continue
			}
			nz := math.Sqrt(1 - d2)
			lum := max(0, (-0.5*dx-0.55*dy+0.67*nz)/1.0)
			idx := int((1 - lum) * float64(len(ramp)))
			if idx >= len(ramp) {
				continue
			}
			op := &text.DrawOptions{}
			op.GeoM.Translate(x+gx*k, y+gy*k)
			op.ColorScale.ScaleWithColor(ink)
			text.Draw(dst, string(ramp[max(idx, 0)]), face, op)
		}
	}
	var p render.Painter
	p.PaintLayers(dst, layers, k, x, y)
	p.Dispose()
}

// drawCover draws img to fill the box, cropping what does not fit.
func drawCover(u *ui, img *ebiten.Image, x, y, w, h float64) {
	b := img.Bounds()
	bw, bh := float64(b.Dx()), float64(b.Dy())
	cw, ch := bw, bw*h/w
	if ch > bh {
		cw, ch = bh*w/h, bh
	}
	x0, y0 := (bw-cw)/2, (bh-ch)/2
	crop := img.SubImage(image.Rect(int(x0), int(y0), int(x0+cw), int(y0+ch))).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-x0, -y0)
	op.GeoM.Scale(w/cw, h/ch)
	op.GeoM.Translate(x-u.ox, y-u.oy)
	u.dst.DrawImage(crop, op)
}
