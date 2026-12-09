// Package core turns a picture into a grid of glyphs. It has no GPU or UI
// dependency, so the preview, every export format and a future CLI share it.
package core

// Ramp is a named run of glyphs ordered from densest ink to emptiest paper.
type Ramp struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Chars string `json:"chars"`
}

// ASCII reports whether every glyph is 7-bit ASCII, so the result survives
// any terminal, editor or code comment. Others need Unicode.
func (r Ramp) ASCII() bool { return IsASCII(r.Chars) }

// IsASCII reports whether s holds only 7-bit ASCII.
func IsASCII(s string) bool {
	for _, c := range s {
		if c > 0x7e || (c < 0x20 && c != '\n') {
			return false
		}
	}
	return true
}

// Ramps is the built-in collection. Dense glyphs first, blank last.
var Ramps = []Ramp{
	{ID: "clasica", Label: "Clásica", Chars: "@%#*+=-:. "},
	{ID: "pincel", Label: "Detallada", Chars: "$@B%8&WM#*oahkbdpqwmZO0QLCJUYXzcvunxrjft/\\|()1{}[]?-_+~<>i!lI;:,\"^`'. "},
	{ID: "tinta", Label: "Tinta", Chars: "@&$%#?*+~:. "},
	{ID: "hoja", Label: "Hoja de té", Chars: "&%x~;:·. "},
	{ID: "lluvia", Label: "Lluvia", Chars: "|!¦:'·. "},
	{ID: "bloques", Label: "Bloques", Chars: "█▓▒░ "},
	{ID: "puntos", Label: "Puntos", Chars: "Oo•·. "},
	{ID: "haiku", Label: "Haiku", Chars: "#+:. "},
}

// RampByID returns the ramp with that id, or the first ramp.
func RampByID(id string) Ramp {
	for _, r := range Ramps {
		if r.ID == id {
			return r
		}
	}
	return Ramps[0]
}

// ColorMode decides how each glyph is inked.
type ColorMode string

const (
	// ColorInk draws every glyph in one ink colour.
	ColorInk ColorMode = "tinta"
	// ColorSource keeps each cell's own colour from the picture, exactly.
	ColorSource ColorMode = "original"
)

// Style is how a cell is drawn.
type Style string

const (
	// StyleGlyphs draws a typed character from the ramp.
	StyleGlyphs Style = "glifos"
	// StyleDots draws one ink dot whose size follows density (halftone).
	StyleDots Style = "puntos"
	// StyleBraille packs 2×4 dots per cell for fine detail.
	StyleBraille Style = "braille"
)

// Dither is how continuous tone is quantised to the glyph levels.
type Dither string

const (
	DitherNone     Dither = "ninguna"
	DitherBayer    Dither = "bayer"
	DitherFloyd    Dither = "floyd"
	DitherAtkinson Dither = "atkinson"
)

// Settings is everything that defines a look. It is the payload of a recipe,
// so field names are part of the file format: add fields, never rename.
type Settings struct {
	Version int `json:"v"`

	Cols  int    `json:"cols"`  // glyphs across
	Style Style  `json:"style"` // glifos | puntos | braille
	Ramp  string `json:"ramp"`  // Ramps id, or "custom"
	// CustomChars is used when Ramp == "custom".
	CustomChars string  `json:"customChars,omitempty"`
	Dither      Dither  `json:"dither"`
	Edges       bool    `json:"edges"`      // trace contours with - / | \
	EdgeAmount  float64 `json:"edgeAmount"` // 0..1, how many contours are traced
	Wash        float64 `json:"wash"`       // 0..1 watercolour wash under the glyphs

	Brightness float64 `json:"brightness"` // -1..1
	Contrast   float64 `json:"contrast"`   // -1..1
	Gamma      float64 `json:"gamma"`      // 0.2..3, 1 = neutral
	AutoLevels bool    `json:"autoLevels"` // stretch the picture's own tonal range
	Invert     bool    `json:"invert"`     // light glyphs on dark ground

	Color      ColorMode `json:"color"`
	Ink        string    `json:"ink"`        // hex, used by ColorInk
	Paper      string    `json:"paper"`      // hex background of the work
	Saturation float64   `json:"saturation"` // 0..2 for ColorSource, 1 = as in the picture

	// Transparent leaves the background out of exports that support alpha.
	Transparent bool `json:"transparent"`

	// Artistic effects. All off by default: the conversion itself is neutral.
	Pigment      float64 `json:"pigment"`      // 0..1 ink density variation
	PaperTexture bool    `json:"paperTexture"` // watercolour paper grain and deckle edge
	Margin       float64 `json:"margin"`       // 0..0.3 empty border, as a fraction of the short side
}

// Defaults is a neutral conversion: the picture's own colours on white,
// with no effect applied. Go(sic)'s identity never leaks into the work.
func Defaults() Settings {
	return Settings{
		Version:    1,
		Cols:       120,
		Style:      StyleGlyphs,
		Ramp:       "clasica",
		Dither:     DitherNone,
		EdgeAmount: 0.5,
		Gamma:      1,
		AutoLevels: true,
		Color:      ColorSource,
		Ink:        "#1A1A1A",
		Paper:      "#FFFFFF",
		Saturation: 1,
	}
}

// DotChars stand in for halftone dots in text exports, largest first.
const DotChars = "@Oo•·. "

// DotLevels is how many dot sizes the halftone style uses, blank included.
const DotLevels = 9

// Chars returns the glyph run the settings select for StyleGlyphs.
func (s Settings) Chars() []rune {
	if s.Ramp == "custom" && len([]rune(s.CustomChars)) >= 2 {
		return []rune(s.CustomChars)
	}
	return []rune(RampByID(s.Ramp).Chars)
}
