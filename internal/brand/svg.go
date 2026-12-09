package brand

import (
	"fmt"
	"strings"
)

// SVG writes shapes as a standalone SVG of size w×h. Pigment edges are
// roughened with turbulence and colours glaze over each other (multiply),
// so the file reads as watercolour while staying a few kilobytes.
func SVG(shapes []Shape, w, h float64, extra string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" width="%g" height="%g">`+"\n", w, h, w, h)
	b.WriteString(`<defs><filter id="pigment" x="-10%" y="-10%" width="120%" height="120%">` +
		`<feTurbulence type="fractalNoise" baseFrequency="0.035" numOctaves="3" seed="7" result="n"/>` +
		`<feDisplacementMap in="SourceGraphic" in2="n" scale="3.2" xChannelSelector="R" yChannelSelector="G"/>` +
		`</filter></defs>` + "\n")
	b.WriteString(`<g filter="url(#pigment)" style="mix-blend-mode:multiply">` + "\n")
	for _, s := range shapes {
		b.WriteString(`<path d="`)
		for i, p := range s.Poly {
			if i == 0 {
				fmt.Fprintf(&b, "M%.1f %.1f", p.X, p.Y)
			} else {
				fmt.Fprintf(&b, "L%.1f %.1f", p.X, p.Y)
			}
		}
		fmt.Fprintf(&b, `Z" fill="#%02X%02X%02X" fill-opacity="%.2f" style="mix-blend-mode:multiply"/>`+"\n",
			s.Color.R, s.Color.G, s.Color.B, s.Opacity)
	}
	b.WriteString("</g>\n")
	b.WriteString(extra)
	b.WriteString("</svg>\n")
	return b.String()
}
