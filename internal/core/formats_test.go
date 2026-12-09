package core

import (
	"image/color"
	"strings"
	"testing"
)

func twoCells() (Grid, Settings) {
	img := leftBlackRightWhite(40, 10)
	for y := range 10 { // tint the dark half red
		for x := range 20 {
			o := img.PixOffset(x, y)
			img.Pix[o] = 200
		}
	}
	s := Defaults()
	s.AutoLevels = false
	return Map(Sample(img, 2, 1), Cells{}, s), s
}

func TestANSICarriesColour(t *testing.T) {
	g, s := twoCells()
	out := ANSI(g, s)
	if !strings.Contains(out, "\x1b[38;2;200;0;0m") || !strings.Contains(out, "\x1b[48;2;255;255;255m") {
		t.Fatalf("ansi = %q", out)
	}
	s.Transparent = true
	if strings.Contains(ANSI(g, s), "48;2") {
		t.Fatal("transparent output must not paint a background")
	}
}

func TestHTMLEscapesAndColours(t *testing.T) {
	g, s := twoCells()
	g.Chars[g.Index[0]] = '<'
	out := HTML(g, s, "a&b")
	if !strings.Contains(out, "&lt;") || !strings.Contains(out, "#c80000") || !strings.Contains(out, "a&amp;b") {
		t.Fatalf("html = %s", out)
	}
}

func TestSVGWellFormedRows(t *testing.T) {
	g, s := twoCells()
	out := SVG(g, s, 2)
	if strings.Count(out, "<text") != g.Rows || !strings.HasSuffix(out, "</svg>\n") {
		t.Fatalf("svg = %s", out)
	}
	_ = color.NRGBA{}
}
