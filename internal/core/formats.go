package core

import (
	"fmt"
	"html"
	"strings"
)

// Formats every text export shares: same glyphs as Text, with colour where
// the format can carry it. They are pure functions of the grid and settings.

func rgb8(r, g, b float32) [3]uint8 {
	c := func(v float32) uint8 { return uint8(min(max(v, 0), 1)*255 + 0.5) }
	return [3]uint8{c(r), c(g), c(b)}
}

func (g Grid) rgb(i int) [3]uint8 { return rgb8(g.R[i], g.G[i], g.B[i]) }

// ground is the background colour, or the ink when monochrome is inverted.
func ground(s Settings) [3]uint8 {
	h := s.Paper
	if s.Invert && s.Color == ColorInk {
		h = s.Ink
	}
	return rgb8(hexRGB(h))
}

// glyphColour is a cell's ink, honouring inverted monochrome.
func (g Grid) glyphColour(i int, s Settings) [3]uint8 {
	if s.Invert && s.Color == ColorInk {
		return rgb8(hexRGB(s.Paper))
	}
	return g.rgb(i)
}

// ANSI renders the grid with 24-bit colour escapes for modern terminals.
// The background is painted unless the work is transparent.
func ANSI(g Grid, s Settings) string {
	var b strings.Builder
	bg := ground(s)
	for y := range g.Rows {
		if !s.Transparent {
			fmt.Fprintf(&b, "\x1b[48;2;%d;%d;%dm", bg[0], bg[1], bg[2])
		}
		last := [3]uint8{0, 0, 0}
		have := false
		for x := range g.Cols {
			i := y*g.Cols + x
			r := g.Chars[g.Index[i]]
			if g.Index[i] == g.Blank {
				b.WriteByte(' ')
				continue
			}
			c := g.glyphColour(i, s)
			if !have || c != last {
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm", c[0], c[1], c[2])
				last, have = c, true
			}
			b.WriteRune(r)
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String()
}

// runs walks a row, grouping neighbouring cells of one colour.
func (g Grid) runs(y int, s Settings, emit func(text string, c [3]uint8, blank bool)) {
	var sb strings.Builder
	var cur [3]uint8
	curBlank := true
	flush := func() {
		if sb.Len() > 0 {
			emit(sb.String(), cur, curBlank)
			sb.Reset()
		}
	}
	for x := range g.Cols {
		i := y*g.Cols + x
		blank := g.Index[i] == g.Blank
		var c [3]uint8
		if !blank {
			c = g.glyphColour(i, s)
		}
		if sb.Len() > 0 && (blank != curBlank || (!blank && c != cur)) {
			flush()
		}
		cur, curBlank = c, blank
		r := g.Chars[g.Index[i]]
		if blank {
			r = ' '
		}
		sb.WriteRune(r)
	}
	flush()
}

func hexOf(c [3]uint8) string { return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2]) }

// HTML renders a self-contained page with the grid in a <pre>. Monochrome
// output needs no per-glyph markup.
func HTML(g Grid, s Settings, title string) string {
	var b strings.Builder
	bg := "transparent"
	if !s.Transparent {
		bg = hexOf(ground(s))
	}
	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"><title>%s</title>\n", html.EscapeString(title))
	fmt.Fprintf(&b, "<style>body{margin:0;background:%s}pre{margin:0;padding:2ch;font:12px/1.2 'IBM Plex Mono',ui-monospace,Menlo,Consolas,monospace;background:%s}</style></head>\n<body><pre>", bg, bg)
	mono := s.Color == ColorInk
	if mono {
		fmt.Fprintf(&b, "<span style=\"color:%s\">", hexOf(g.glyphColour(0, s)))
	}
	for y := range g.Rows {
		g.runs(y, s, func(t string, c [3]uint8, blank bool) {
			if mono || blank {
				b.WriteString(html.EscapeString(t))
				return
			}
			fmt.Fprintf(&b, "<span style=\"color:%s\">%s</span>", hexOf(c), html.EscapeString(t))
		})
		b.WriteByte('\n')
	}
	if mono {
		b.WriteString("</span>")
	}
	b.WriteString("</pre></body></html>\n")
	return b.String()
}

// SVG renders the grid as text in a vector file. Each line is stretched to
// the exact grid width so any monospace font lands on the cells. cellAspect
// is the cell's height over its width.
func SVG(g Grid, s Settings, cellAspect float64) string {
	const cw = 6.0 // user units per cell
	ch := cw * cellAspect
	w, h := float64(g.Cols)*cw, float64(g.Rows)*ch
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" width="%g" height="%g">`+"\n", w, h, w*2, h*2)
	if !s.Transparent {
		fmt.Fprintf(&b, `<rect width="100%%" height="100%%" fill="%s"/>`+"\n", hexOf(ground(s)))
	}
	fmt.Fprintf(&b, `<g font-family="IBM Plex Mono, ui-monospace, Menlo, Consolas, monospace" font-size="%g" xml:space="preserve">`+"\n", cw/0.6)
	for y := range g.Rows {
		fmt.Fprintf(&b, `<text x="0" y="%g" textLength="%g" lengthAdjust="spacingAndGlyphs">`, (float64(y)+0.8)*ch, w)
		g.runs(y, s, func(t string, c [3]uint8, blank bool) {
			esc := html.EscapeString(t)
			if blank {
				b.WriteString(esc)
				return
			}
			fmt.Fprintf(&b, `<tspan fill="%s">%s</tspan>`, hexOf(c), esc)
		})
		b.WriteString("</text>\n")
	}
	b.WriteString("</g></svg>\n")
	return b.String()
}
