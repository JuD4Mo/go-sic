package core

import (
	"image/color"
	"math"
	"testing"
)

// ramp returns a left-to-right gradient from black to white.
func gradient(w, h int) Cells {
	c := Cells{Cols: w, Rows: h, Aspect: 2}
	for range h {
		for x := range w {
			l := float32(x) / float32(w-1)
			c.Lum = append(c.Lum, l)
			c.R, c.G, c.B = append(c.R, l), append(c.G, l), append(c.B, l)
		}
	}
	return c
}

func meanDensityOfLevels(idx []int, levels int) float64 {
	s := 0.0
	for _, i := range idx {
		s += 1 - float64(i)/float64(levels-1)
	}
	return s / float64(len(idx))
}

func TestDitherPreservesTone(t *testing.T) {
	c := gradient(64, 32)
	s := Defaults()
	s.AutoLevels = false
	s.Ramp = "haiku" // 5 levels: coarse enough that dithering matters
	want := 0.5
	for _, m := range []Dither{DitherNone, DitherBayer, DitherFloyd, DitherAtkinson} {
		s.Dither = m
		g := Map(c, Cells{}, s)
		got := meanDensityOfLevels(g.Index, len(g.Chars))
		if math.Abs(got-want) > 0.06 {
			t.Errorf("%s: mean density %.3f, want ≈ %.2f", m, got, want)
		}
	}
}

func TestEdgesFollowVerticalContour(t *testing.T) {
	c := Sample(leftBlackRightWhite(80, 40), 8, 4)
	c.Aspect = 2
	s := Defaults()
	s.AutoLevels = false
	s.Edges, s.EdgeAmount = true, 0.6
	g := Map(c, Cells{}, s)
	for y := range g.Rows {
		if r := g.Glyph(4, y); r != '|' {
			t.Fatalf("row %d at the contour = %q, want |", y, r)
		}
	}
	if g.Glyph(0, 0) == '|' || g.Glyph(7, 0) == '|' {
		t.Fatal("flat areas must not get contour strokes")
	}
}

func TestEdgeDirections(t *testing.T) {
	// A diagonal dark/light split from the top-left corner.
	img := solid(64, 64, color.NRGBA{255, 255, 255, 255})
	for y := range 64 {
		for x := range 64 {
			if x < y {
				o := img.PixOffset(x, y)
				img.Pix[o], img.Pix[o+1], img.Pix[o+2] = 0, 0, 0
			}
		}
	}
	c := Sample(img, 16, 16)
	c.Aspect = 1 // square cells so the 45° split stays 45°
	s := Defaults()
	s.AutoLevels = false
	s.Edges, s.EdgeAmount = true, 0.6
	g := Map(c, Cells{}, s)
	if r := g.Glyph(8, 8); r != '\\' {
		t.Fatalf("diagonal contour = %q, want \\", r)
	}
}

func TestBraillePatterns(t *testing.T) {
	black := solid(20, 40, color.NRGBA{0, 0, 0, 255})
	s := Defaults()
	s.AutoLevels = false
	s.Style = StyleBraille
	g := Map(Sample(black, 2, 2), Sample(black, 4, 8), s)
	if r := g.Glyph(0, 0); r != '⣿' {
		t.Fatalf("black braille = %q, want ⣿", r)
	}
	white := solid(20, 40, color.NRGBA{255, 255, 255, 255})
	g = Map(Sample(white, 2, 2), Sample(white, 4, 8), s)
	if g.Index[0] != g.Blank || g.Glyph(0, 0) != '⠀' {
		t.Fatalf("white braille = %q, want blank pattern", g.Glyph(0, 0))
	}
}

func TestDotsLevels(t *testing.T) {
	s := Defaults()
	s.AutoLevels = false
	s.Style = StyleDots
	g := Map(Sample(leftBlackRightWhite(40, 10), 2, 1), Cells{}, s)
	if len(g.Chars) != DotLevels || g.Index[0] != 0 || g.Index[1] != g.Blank {
		t.Fatalf("dots = %v (blank %d)", g.Index, g.Blank)
	}
}

func TestBrailleTextTrimsBlankPatterns(t *testing.T) {
	img := leftBlackRightWhite(40, 40)
	s := Defaults()
	s.AutoLevels = false
	s.Style = StyleBraille
	g := Map(Sample(img, 2, 1), Sample(img, 4, 4), s)
	if got := g.Text(); got != "⣿\n" {
		t.Fatalf("text = %q, want one full pattern with the blank trimmed", got)
	}
}

// The engine must hand back the picture's colours untouched by default.
func TestDefaultsKeepOriginalColour(t *testing.T) {
	src := color.NRGBA{200, 40, 90, 255}
	g := Map(Sample(solid(4, 4, src), 1, 1), Cells{}, Defaults())
	got := [3]uint8{uint8(g.R[0]*255 + 0.5), uint8(g.G[0]*255 + 0.5), uint8(g.B[0]*255 + 0.5)}
	if got != [3]uint8{src.R, src.G, src.B} {
		t.Fatalf("colour = %v, want %v exactly", got, src)
	}
	d := Defaults()
	if d.Pigment != 0 || d.Wash != 0 || d.PaperTexture || d.Margin != 0 {
		t.Fatal("artistic effects must be off by default")
	}
}

func TestRampASCII(t *testing.T) {
	if !RampByID("clasica").ASCII() || RampByID("bloques").ASCII() || RampByID("hoja").ASCII() {
		t.Fatal("ASCII classification is wrong")
	}
}

func TestPresetsKeepColumnsAndMap(t *testing.T) {
	img := leftBlackRightWhite(80, 40)
	for _, p := range Presets {
		s := Defaults()
		s.Cols = 37
		p.Apply(&s)
		if s.Cols != 37 {
			t.Fatalf("%s changed the column count", p.ID)
		}
		c := Sample(img, 8, 4)
		g := Map(c, Sample(img, 16, 16), s)
		if len(g.Index) != 32 {
			t.Fatalf("%s: grid has %d cells", p.ID, len(g.Index))
		}
		artistic := s.Pigment > 0 || s.Wash > 0 || s.PaperTexture
		if artistic != p.Artistic {
			t.Fatalf("%s: Artistic flag must match its effects", p.ID)
		}
	}
}
