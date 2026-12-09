package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// roundPath builds a rounded rectangle path.
func roundPath(x, y, w, h, r float64) *vector.Path {
	r = math.Min(r, math.Min(w, h)/2)
	var p vector.Path
	f := func(v float64) float32 { return float32(v) }
	p.MoveTo(f(x+r), f(y))
	p.LineTo(f(x+w-r), f(y))
	p.ArcTo(f(x+w), f(y), f(x+w), f(y+r), f(r))
	p.LineTo(f(x+w), f(y+h-r))
	p.ArcTo(f(x+w), f(y+h), f(x+w-r), f(y+h), f(r))
	p.LineTo(f(x+r), f(y+h))
	p.ArcTo(f(x), f(y+h), f(x), f(y+h-r), f(r))
	p.LineTo(f(x), f(y+r))
	p.ArcTo(f(x), f(y), f(x+r), f(y), f(r))
	p.Close()
	return &p
}

func fillPath(dst *ebiten.Image, p *vector.Path, c color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, p, &vector.FillOptions{}, op)
}

func strokePath(dst *ebiten.Image, p *vector.Path, w float64, c color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, p, &vector.StrokeOptions{Width: float32(w), LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}, op)
}

// box fills a rounded rectangle, optionally outlined.
func (u *ui) box(x, y, w, h, r float64, fill, border color.Color) {
	if !u.draw {
		return
	}
	x, y = x-u.ox, y-u.oy
	if fill != nil {
		fillPath(u.dst, roundPath(x, y, w, h, r), fill)
	}
	if border != nil {
		b := 1 * u.s
		strokePath(u.dst, roundPath(x+b/2, y+b/2, w-b, h-b, r), b, border)
	}
}

// shadow lays a soft, low shadow under a raised surface: it separates
// layers, it does not decorate.
func (u *ui) shadow(x, y, w, h, r, strength float64) {
	if !u.draw {
		return
	}
	for i := 1; i <= 6; i++ {
		e := float64(i) * 1.6 * u.s
		c := color.NRGBA{0x29, 0x28, 0x24, uint8(strength * 255 / float64(i+3))}
		fillPath(u.dst, roundPath(x-u.ox-e/2, y-u.oy-e/3+e*0.6, w+e, h+e, r+e/2), c)
	}
}

// icon draws a line icon from the set in a size×size box at x, y.
func (u *ui) icon(name string, x, y, size float64, c color.Color) {
	if !u.draw {
		return
	}
	k := size / 24
	X := func(v float64) float32 { return float32(x - u.ox + v*k) }
	Y := func(v float64) float32 { return float32(y - u.oy + v*k) }
	var p vector.Path
	line := func(pts ...float64) {
		for i := 0; i+1 < len(pts); i += 2 {
			if i == 0 {
				p.MoveTo(X(pts[0]), Y(pts[1]))
			} else {
				p.LineTo(X(pts[i]), Y(pts[i+1]))
			}
		}
	}
	circle := func(cx, cy, r float64) {
		p.MoveTo(X(cx+r), Y(cy))
		p.Arc(X(cx), Y(cy), float32(r*k), 0, 2*math.Pi, vector.Clockwise)
	}
	rect := func(x0, y0, x1, y1, r float64) {
		rp := roundPath(float64(X(x0)), float64(Y(y0)), (x1-x0)*k, (y1-y0)*k, r*k)
		strokePath(u.dst, rp, 1.7*u.s, c)
	}
	switch name {
	case "open":
		line(3, 7, 3, 19, 21, 19, 21, 9, 11, 9, 9, 6, 3, 6, 3, 7)
	case "image":
		rect(3, 5, 21, 19, 2.5)
		line(4, 17, 9, 12, 13, 16, 16, 13, 20, 17)
		circle(16, 9, 1.6)
	case "undo":
		line(9, 6, 4, 11, 9, 16)
		p.MoveTo(X(4), Y(11))
		p.LineTo(X(14), Y(11))
		p.QuadTo(X(20), Y(11), X(20), Y(17))
	case "redo":
		line(15, 6, 20, 11, 15, 16)
		p.MoveTo(X(20), Y(11))
		p.LineTo(X(10), Y(11))
		p.QuadTo(X(4), Y(11), X(4), Y(17))
	case "zoomin", "zoomout", "zoom":
		circle(10.5, 10.5, 6.5)
		line(15.5, 15.5, 20.5, 20.5)
		if name != "zoom" {
			line(7.5, 10.5, 13.5, 10.5)
		}
		if name == "zoomin" {
			line(10.5, 7.5, 10.5, 13.5)
		}
	case "fit":
		line(4, 9, 4, 4, 9, 4)
		line(15, 4, 20, 4, 20, 9)
		line(20, 15, 20, 20, 15, 20)
		line(9, 20, 4, 20, 4, 15)
	case "grid":
		rect(4, 4, 20, 20, 2)
		line(9.3, 4, 9.3, 20)
		line(14.7, 4, 14.7, 20)
		line(4, 9.3, 20, 9.3)
		line(4, 14.7, 20, 14.7)
	case "compare":
		rect(3, 5, 21, 19, 2.5)
		line(12, 3, 12, 21)
		line(5.5, 15, 9.5, 9)
	case "focus":
		line(4, 9, 4, 4, 9, 4)
		line(15, 4, 20, 4, 20, 9)
		line(20, 15, 20, 20, 15, 20)
		line(9, 20, 4, 20, 4, 15)
		line(9, 9, 15, 15)
		line(15, 9, 9, 15)
	case "move":
		line(12, 3, 12, 21)
		line(3, 12, 21, 12)
		line(9.5, 5.5, 12, 3, 14.5, 5.5)
		line(9.5, 18.5, 12, 21, 14.5, 18.5)
		line(5.5, 9.5, 3, 12, 5.5, 14.5)
		line(18.5, 9.5, 21, 12, 18.5, 14.5)
	case "dropper":
		line(4, 20, 5, 16, 14, 7)
		line(17, 10, 8, 19, 4, 20)
		line(12.5, 5.5, 18.5, 11.5)
		p.MoveTo(X(15), Y(8))
		p.QuadTo(X(18), Y(2.5), X(21), Y(5.5))
		p.QuadTo(X(21.5), Y(6), X(16), Y(9))
	case "export":
		line(12, 15, 12, 3.5)
		line(7.5, 8, 12, 3.5, 16.5, 8)
		line(5, 12, 5, 20, 19, 20, 19, 12)
	case "copy":
		rect(8, 8, 20, 20, 2.5)
		line(16, 5, 16, 4, 4, 4, 4, 16, 5, 16)
	case "sliders":
		line(4, 7, 20, 7)
		line(4, 12, 20, 12)
		line(4, 17, 20, 17)
		circle(9, 7, 2)
		circle(15, 12, 2)
		circle(8, 17, 2)
	case "presets":
		rect(4, 4, 11, 11, 2)
		rect(13, 4, 20, 11, 2)
		rect(4, 13, 11, 20, 2)
		rect(13, 13, 20, 20, 2)
	case "help":
		circle(12, 12, 8.5)
		p.MoveTo(X(9.5), Y(10))
		p.QuadTo(X(9.5), Y(7), X(12), Y(7))
		p.QuadTo(X(14.5), Y(7), X(14.5), Y(9.5))
		p.QuadTo(X(14.5), Y(11.5), X(12), Y(12.5))
		p.LineTo(X(12), Y(14))
		line(12, 16.8, 12, 17)
	case "check":
		line(5, 12.5, 10, 17.5, 19, 7)
	case "invert":
		circle(12, 12, 8)
		line(12, 4, 12, 20)
	}
	strokePath(u.dst, &p, 1.7*u.s, c)
	if name == "invert" { // half filled
		var h vector.Path
		h.MoveTo(X(12), Y(4))
		h.Arc(X(12), Y(12), float32(8*k), -math.Pi/2, math.Pi/2, vector.Clockwise)
		h.Close()
		fillPath(u.dst, &h, c)
	}
}
