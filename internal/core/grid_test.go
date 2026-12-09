package core

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func solid(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

// leftBlackRightWhite gives one cell per half when sampled at 2 columns.
func leftBlackRightWhite(w, h int) *image.NRGBA {
	img := solid(w, h, color.NRGBA{255, 255, 255, 255})
	for y := range h {
		for x := range w / 2 {
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2] = 0, 0, 0
		}
	}
	return img
}

func TestRowsForKeepsProportions(t *testing.T) {
	// Square picture, cells twice as tall as wide: half as many rows as columns.
	if got := RowsFor(400, 400, 100, 6, 12); got != 50 {
		t.Fatalf("RowsFor = %d, want 50", got)
	}
	if got := RowsFor(0, 400, 100, 6, 12); got != 0 {
		t.Fatalf("RowsFor with empty picture = %d, want 0", got)
	}
}

func TestSampleAveragesCells(t *testing.T) {
	c := Sample(leftBlackRightWhite(40, 10), 2, 1)
	if c.Lum[0] > 0.01 || c.Lum[1] < 0.99 {
		t.Fatalf("lum = %v, want [0 1]", c.Lum)
	}
}

func TestSampleTransparentIsPaper(t *testing.T) {
	c := Sample(solid(8, 8, color.NRGBA{0, 0, 0, 0}), 1, 1)
	if c.Lum[0] < 0.99 {
		t.Fatalf("transparent lum = %v, want white paper", c.Lum[0])
	}
}

func TestMapDarkTakesDenseGlyph(t *testing.T) {
	s := Defaults()
	s.AutoLevels = false
	g := Map(Sample(leftBlackRightWhite(40, 10), 2, 1), Cells{}, s)
	chars := s.Chars()
	if g.Glyph(0, 0) != chars[0] {
		t.Errorf("black cell = %q, want densest %q", g.Glyph(0, 0), chars[0])
	}
	if g.Glyph(1, 0) != ' ' {
		t.Errorf("white cell = %q, want blank", g.Glyph(1, 0))
	}
}

func TestMapInvertSwapsDensity(t *testing.T) {
	s := Defaults()
	s.AutoLevels = false
	s.Invert = true
	g := Map(Sample(leftBlackRightWhite(40, 10), 2, 1), Cells{}, s)
	if g.Glyph(0, 0) != ' ' || g.Glyph(1, 0) != s.Chars()[0] {
		t.Fatalf("inverted = %q%q", g.Glyph(0, 0), g.Glyph(1, 0))
	}
}

func TestMapAutoLevelsStretchesFlatPicture(t *testing.T) {
	// A washed-out picture: greys 100 and 160 only.
	img := solid(40, 10, color.NRGBA{160, 160, 160, 255})
	for y := range 10 {
		for x := range 20 {
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2] = 100, 100, 100
		}
	}
	s := Defaults()
	g := Map(Sample(img, 2, 1), Cells{}, s)
	if g.Glyph(0, 0) != s.Chars()[0] || g.Glyph(1, 0) != ' ' {
		t.Fatalf("auto levels = %q%q, want full range", g.Glyph(0, 0), g.Glyph(1, 0))
	}
}

func TestMapInkColour(t *testing.T) {
	s := Defaults()
	s.Color, s.Ink = ColorInk, "#294B59"
	g := Map(Sample(solid(4, 4, color.NRGBA{0, 0, 0, 255}), 1, 1), Cells{}, s)
	if r := g.R[0] * 255; r < 0x29-1 || r > 0x29+1 {
		t.Fatalf("ink red = %v, want 0x29", r)
	}
}

func TestTextShape(t *testing.T) {
	s := Defaults()
	s.AutoLevels = false
	g := Map(Sample(leftBlackRightWhite(40, 20), 2, 3), Cells{}, s)
	lines := strings.Split(strings.TrimSuffix(g.Text(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d, want 3", len(lines))
	}
	for _, l := range lines {
		if l != string(s.Chars()[0]) {
			t.Fatalf("line = %q, want dense glyph with trailing blank trimmed", l)
		}
	}
}

func TestCustomRamp(t *testing.T) {
	s := Defaults()
	s.Ramp = "custom"
	s.CustomChars = "XO "
	if string(s.Chars()) != "XO " {
		t.Fatalf("chars = %q", string(s.Chars()))
	}
	s.CustomChars = "X" // too short: fall back to the first ramp
	if string(s.Chars()) != Ramps[0].Chars {
		t.Fatalf("fallback = %q", string(s.Chars()))
	}
}

func BenchmarkSample4K(b *testing.B) {
	img := leftBlackRightWhite(3840, 2160)
	for b.Loop() {
		Sample(img, 200, 56)
	}
}

func BenchmarkMap(b *testing.B) {
	c := Sample(leftBlackRightWhite(3840, 2160), 200, 56)
	s := Defaults()
	for b.Loop() {
		Map(c, Cells{}, s)
	}
}
