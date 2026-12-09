package core

// Preset is a named starting look. Applying one keeps the column count, so
// switching presets never changes the work's resolution. Most presets are
// neutral techniques; the artistic ones say so.
type Preset struct {
	ID, Name string
	Artistic bool // uses optional effects (pigment, wash, paper)
	Apply    func(*Settings)
}

func base(s *Settings) {
	cols := s.Cols
	*s = Defaults()
	s.Cols = cols
}

// Presets is the built-in collection, in the order they are offered.
var Presets = []Preset{
	{ID: "original", Name: "Original", Apply: func(s *Settings) { base(s) }},
	{ID: "mono", Name: "Monocromo", Apply: func(s *Settings) {
		base(s)
		s.Color, s.Ink = ColorInk, "#111111"
	}},
	{ID: "detalle", Name: "Detalle", Apply: func(s *Settings) {
		base(s)
		s.Ramp, s.Contrast, s.Dither = "pincel", 0.2, DitherFloyd
	}},
	{ID: "bloques", Name: "Bloques", Apply: func(s *Settings) {
		base(s)
		s.Ramp = "bloques"
	}},
	{ID: "braille", Name: "Braille", Apply: func(s *Settings) {
		base(s)
		s.Style, s.Color, s.Ink = StyleBraille, ColorInk, "#111111"
	}},
	{ID: "semitono", Name: "Semitono", Apply: func(s *Settings) {
		base(s)
		s.Style = StyleDots
	}},
	{ID: "terminal", Name: "Terminal", Apply: func(s *Settings) {
		base(s)
		// Inverted monochrome: ground takes the ink, glyphs the background.
		s.Color, s.Invert, s.Ink, s.Paper = ColorInk, true, "#0B0F0C", "#4CFF7A"
	}},
	{ID: "plano", Name: "Plano técnico", Apply: func(s *Settings) {
		base(s)
		s.Color, s.Invert, s.Ink, s.Paper = ColorInk, true, "#173A6B", "#E6EEFF"
		s.Edges, s.EdgeAmount, s.Ramp = true, 0.55, "haiku"
	}},
	{ID: "contornos", Name: "Contornos", Apply: func(s *Settings) {
		base(s)
		s.Color, s.Ink = ColorInk, "#1A1A1A"
		s.Edges, s.EdgeAmount, s.Ramp, s.Contrast = true, 0.7, "haiku", 0.3
	}},
	{ID: "sumi", Name: "Sumi", Artistic: true, Apply: func(s *Settings) {
		base(s)
		s.Color, s.Ink, s.Paper = ColorInk, "#1E2A30", "#F5F2E6"
		s.Ramp, s.Pigment, s.Wash, s.PaperTexture = "tinta", 0.45, 0.35, true
	}},
	{ID: "acuarela", Name: "Acuarela", Artistic: true, Apply: func(s *Settings) {
		base(s)
		s.Paper, s.Saturation = "#F5F2E6", 0.9
		s.Ramp, s.Pigment, s.Wash, s.PaperTexture = "hoja", 0.3, 0.6, true
	}},
}

// PresetByID returns the preset with that id and whether it exists.
func PresetByID(id string) (Preset, bool) {
	for _, p := range Presets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}
