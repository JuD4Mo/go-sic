package sample

import (
	"image"
	"image/color"
	"math"
)

// Sphere is a lit sphere on a soft gradient with a cast shadow: smooth
// tone, the case where character ramps shine.
func Sphere(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	cx, cy, r := float64(w)*0.5, float64(h)*0.46, float64(min(w, h))*0.32
	light := [3]float64{-0.55, -0.6, 0.58}
	ln := math.Sqrt(light[0]*light[0] + light[1]*light[1] + light[2]*light[2])
	for y := range h {
		for x := range w {
			fx, fy := float64(x), float64(y)
			// Ground: warm grey gradient with a soft elliptical shadow.
			g := 0.86 - 0.22*fy/float64(h)
			sx, sy := (fx-cx-r*0.35)/(r*1.25), (fy-cy-r*0.98)/(r*0.28)
			g *= 1 - 0.45*math.Exp(-(sx*sx+sy*sy)*1.4)
			col := rgb{g * 0.96, g * 0.93, g * 0.88}
			dx, dy := (fx-cx)/r, (fy-cy)/r
			if d := dx*dx + dy*dy; d < 1 {
				nz := math.Sqrt(1 - d)
				lam := math.Max(0, (dx*light[0]+dy*light[1]+nz*light[2])/ln)
				spec := math.Pow(lam, 40)
				base := rgb{0.16, 0.36, 0.62}
				v := 0.12 + 0.88*lam
				col = rgb{clamp(base.r*v + spec), clamp(base.g*v + spec), clamp(base.b*v + spec)}
				// Anti-alias the rim.
				if e := (1 - math.Sqrt(d)) * r; e < 1 {
					col = rgb{col.r*e + g*0.96*(1-e), col.g*e + g*0.93*(1-e), col.b*e + g*0.88*(1-e)}
				}
			}
			img.SetNRGBA(x, y, col.nrgba())
		}
	}
	return img
}

// Emblem is a flat geometric mark — rings, a bar, a quarter disc — in three
// colours on white: hard edges, the case for blocks and contours.
func Emblem(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	s := float64(min(w, h))
	cx, cy := float64(w)/2, float64(h)/2
	red := rgb{0.85, 0.25, 0.2}
	ink := rgb{0.1, 0.12, 0.2}
	gold := rgb{0.95, 0.72, 0.18}
	for y := range h {
		for x := range w {
			dx, dy := (float64(x)-cx)/s, (float64(y)-cy)/s
			d := math.Hypot(dx, dy)
			col := rgb{1, 1, 1}
			switch {
			case d < 0.12:
				col = gold
			case d < 0.2:
				col = rgb{1, 1, 1}
			case d < 0.3:
				col = red
			case d < 0.34:
				col = rgb{1, 1, 1}
			case d < 0.42 && (dx > 0 || dy > 0):
				col = ink
			}
			if math.Abs(dy) < 0.035 && dx < -0.1 && dx > -0.46 {
				col = ink
			}
			if dx > 0.12 && dy < -0.12 && d < 0.46 && d > 0.36 {
				col = gold
			}
			img.SetNRGBA(x, y, col.nrgba())
		}
	}
	return img
}

// sprite is a 16×16 pixel-art picture: a potted cactus in flower.
var sprite = []string{
	"................",
	".......rr.......",
	"......rRRr......",
	".......rr.......",
	".......gg.......",
	"..g...gGgg......",
	".gGg..gGgg..g...",
	".gGg..gGgg.gGg..",
	".gggggggGg.gGg..",
	"......gGgggggg..",
	"......gGgg......",
	"....ppppppppp...",
	".....PPPPPPP....",
	".....pPPPPPp....",
	"......pPPPp.....",
	"................",
}

// Sprite is pixel art scaled up with hard edges: the case for one glyph
// per pixel.
func Sprite(w, h int) *image.NRGBA {
	pal := map[byte]rgb{
		'.': {0.93, 0.9, 0.82}, 'r': {0.9, 0.3, 0.35}, 'R': {1, 0.55, 0.6},
		'g': {0.2, 0.55, 0.3}, 'G': {0.45, 0.78, 0.4}, 'p': {0.62, 0.32, 0.2}, 'P': {0.78, 0.45, 0.28},
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := pal[sprite[y*16/h][x*16/w]]
			img.SetNRGBA(x, y, c.nrgba())
		}
	}
	return img
}

func (c rgb) nrgba() color.NRGBA {
	return color.NRGBA{uint8(clamp(c.r)*255 + 0.5), uint8(clamp(c.g)*255 + 0.5), uint8(clamp(c.b)*255 + 0.5), 255}
}
