// Package ui is Go(sic)'s studio. The identity (pigment compositions, the
// symbol, type) frames the work; the canvas itself stays neutral.
package ui

import (
	"image/color"

	"github.com/JuD4Mo/go-sic/assets"
	"github.com/JuD4Mo/go-sic/internal/brand"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Pigments of the identity.
var (
	Ivory      = brand.Ivory
	Moss       = brand.Moss
	Teal       = brand.Teal
	Terracotta = brand.Terracotta
	Lime       = brand.Lime
	Coral      = brand.Coral
	Ochre      = brand.Ochre
	InkBlue    = brand.InkBlue
	Sky        = brand.Sky
	Forest     = brand.Forest
	DeepRed    = brand.DeepRed
	Charcoal   = brand.Charcoal
)

// Interface tokens: three depths of surface, then ink. Text colours keep
// WCAG AA (≥ 4.5:1) on every surface they sit on.
var (
	Surface    = color.NRGBA{0xFC, 0xFB, 0xF8, 255} // chrome: bars, inspector — near white
	Raised     = color.NRGBA{0xFF, 0xFF, 0xFF, 255} // cards, menus, controls, the welcome page
	Workspace  = color.NRGBA{0xEC, 0xEF, 0xEF, 255} // cool, luminous ground around the artboard
	Border     = color.NRGBA{0xE3, 0xE3, 0xDE, 255}
	BorderHard = color.NRGBA{0xC6, 0xC6, 0xBE, 255}
	Text       = Charcoal                           // 13.9:1
	TextSoft   = color.NRGBA{0x55, 0x52, 0x4A, 255} // 7.3:1, labels
	TextMuted  = color.NRGBA{0x6B, 0x67, 0x5D, 255} // 5.3:1, hints and secondary info
	Line       = Border
	Accent     = InkBlue                             // actions, values, focus: 8.8:1
	AccentWash = color.NRGBA{0x29, 0x4B, 0x59, 0x1A} // selected background
	Selected   = Terracotta                          // what is chosen; 3.1:1, never text
	Hover      = color.NRGBA{0x29, 0x28, 0x24, 0x0D} // quiet hover wash
	OnAccent   = color.NRGBA{0xFF, 0xFF, 0xFF, 255}
)

// Swatch is a named colour offered as a choice.
type Swatch struct {
	Name string
	Hex  string
}

// Inks for monochrome output: neutral first, then pigments.
var Inks = []Swatch{
	{"negro", "#1A1A1A"}, {"carbón", "#292824"}, {"azul tinta", "#294B59"}, {"bosque", "#28573C"},
	{"rojo", "#A83D47"}, {"terracota", "#C77A50"}, {"turquesa", "#278F92"}, {"cielo", "#476BB0"},
	{"blanco", "#FFFFFF"},
}

// Grounds for the work's background.
var Grounds = []Swatch{
	{"blanco", "#FFFFFF"}, {"marfil", "#F5F2E6"}, {"gris", "#808080"}, {"carbón", "#292824"},
	{"azul noche", "#14202B"}, {"negro", "#000000"},
}

// fade returns c at alpha a (0..1).
func fade(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(float64(c.A) * min(max(a, 0), 1))
	return c
}

// mix blends two colours; t = 0 gives a.
func mix(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.NRGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

// Type holds the three registers at the current device scale.
type Type struct {
	Brand        *text.GoTextFace // expressive serif: the name
	Hero         *text.GoTextFace // expressive serif: sheet titles
	Display      *text.GoTextFace // editorial, heavy sans: welcome headline
	DisplaySerif *text.GoTextFace // editorial serif: the headline's last word
	Lead         *text.GoTextFace // functional, larger: welcome paragraph
	Tagline      *text.GoTextFace // technical: under the name
	Section      *text.GoTextFace // functional, semibold: group heads
	Label        *text.GoTextFace // functional: control labels
	Strong       *text.GoTextFace // functional, semibold: chosen options, buttons
	Small        *text.GoTextFace // functional: secondary text
	Tiny         *text.GoTextFace // functional, semibold: caps labels, badges
	Value        *text.GoTextFace // technical: numbers
	Glyphs       *text.GoTextFace // technical: ramp previews
	Status       *text.GoTextFace // technical: status bar
}

func newType(f assets.Faces, s float64) *Type {
	g := func(src *text.GoTextFaceSource, size float64) *text.GoTextFace {
		return &text.GoTextFace{Source: src, Size: size * s}
	}
	weight := func(face *text.GoTextFace, w float32) *text.GoTextFace {
		face.SetVariation(text.MustParseTag("wght"), w)
		return face
	}
	return &Type{
		Brand:        g(f.Serif, 21),
		Hero:         g(f.Serif, 30),
		Display:      weight(g(f.Sans, 56), 780),
		DisplaySerif: g(f.Serif, 60),
		Lead:         weight(g(f.Sans, 17), 420),
		Tagline:      g(f.Mono, 10.5),
		Section:      weight(g(f.Sans, 15), 640),
		Label:        weight(g(f.Sans, 14.5), 440),
		Strong:       weight(g(f.Sans, 14.5), 620),
		Small:        weight(g(f.Sans, 13), 440),
		Tiny:         weight(g(f.Sans, 11.5), 680),
		Value:        g(f.Mono, 12.5),
		Glyphs:       g(f.Mono, 13.5),
		Status:       g(f.Mono, 12),
	}
}
