// Command gosic opens the Go(sic) studio.
//
//	gosic [opciones] [imagen]
//
// With -png or -txt it renders once, writes the file and exits.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/JuD4Mo/go-sic/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// version is set at release time: -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	s := core.Defaults()
	// The language is known before the flags are described, so -h speaks it.
	ui.SetLang(langArg())
	flag.String("lang", ui.Lang, h("idioma de la interfaz: es | en", "interface language: en | es"))
	flag.IntVar(&s.Cols, "cols", s.Cols, h("glifos por fila", "glyphs per row"))
	flag.StringVar(&s.Ramp, "ramp", s.Ramp, h("juego de caracteres", "character set"))
	style := flag.String("style", string(s.Style), h("glifos | puntos | braille", "glifos (characters) | puntos (dots) | braille"))
	dither := flag.String("dither", string(s.Dither), h("ninguna | bayer | floyd | atkinson", "ninguna (none) | bayer | floyd | atkinson"))
	flag.BoolVar(&s.Edges, "edges", s.Edges, h("trazar contornos con - / | \\", "trace contours with - / | \\"))
	flag.Float64Var(&s.Wash, "wash", s.Wash, h("efecto: lavado de acuarela bajo los glifos (0..1)", "effect: watercolour wash under the glyphs (0..1)"))
	flag.Float64Var(&s.Pigment, "pigment", s.Pigment, h("efecto: variación de densidad de tinta (0..1)", "effect: ink density variation (0..1)"))
	flag.BoolVar(&s.PaperTexture, "paper", s.PaperTexture, h("efecto: textura de papel en el PNG", "effect: paper texture in the PNG"))
	flag.Float64Var(&s.Margin, "margin", s.Margin, h("margen alrededor de la obra (0..0.3)", "margin around the work (0..0.3)"))
	color := flag.String("color", string(s.Color), h("original | tinta (monocromo)", "original | tinta (monochrome ink)"))
	flag.StringVar(&s.Ink, "ink", s.Ink, h("color de tinta en monocromo (#RRGGBB)", "monochrome ink colour (#RRGGBB)"))
	flag.StringVar(&s.Paper, "bg", s.Paper, h("color de fondo (#RRGGBB)", "background colour (#RRGGBB)"))
	flag.BoolVar(&s.Transparent, "transparent", s.Transparent, h("fondo transparente", "transparent background"))
	flag.BoolVar(&s.Invert, "invert", s.Invert, h("invertir tonos", "invert tones"))
	exports := map[string]*string{}
	for _, f := range []string{"png", "txt", "svg", "html", "ansi"} {
		exports[f] = flag.String(f, "", h("exportar "+strings.ToUpper(f)+" a esta ruta y salir", "export "+strings.ToUpper(f)+" to this path and exit"))
	}
	width := flag.Int("width", 0, h("ancho del PNG en píxeles", "PNG width in pixels"))
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, h("uso: gosic [opciones] [imagen]", "usage: gosic [options] [image]"))
		flag.PrintDefaults()
	}
	showVersion := flag.Bool("version", false, h("mostrar la versión y salir", "print the version and exit"))
	flag.Parse()
	if *showVersion {
		fmt.Println("Go(sic)", version)
		return
	}
	preferDesktopGL()
	s.Style, s.Dither = core.Style(*style), core.Dither(*dither)
	s.Color = core.ColorMode(*color)

	opts := ui.Options{Path: flag.Arg(0), Settings: s, Width: *width, Exports: map[string]string{}}
	for f, p := range exports {
		if *p != "" {
			opts.Exports[f] = *p
		}
	}
	app, err := ui.New(opts)
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("Go(sic)")
	ebiten.SetWindowSize(1440, 920)
	ebiten.SetWindowSizeLimits(1040, 720, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	run := &ebiten.RunGameOptions{}
	if opts.Batch() {
		run.InitUnfocused = true
	}
	if err := ebiten.RunGameWithOptions(app, run); err != nil {
		log.Fatal(err)
	}
}

// langArg returns -lang from the command line, or the system's language.
func langArg() string {
	for i, a := range os.Args[1:] {
		a = strings.TrimLeft(a, "-")
		if v, ok := strings.CutPrefix(a, "lang="); ok {
			return v
		}
		if a == "lang" && i+2 < len(os.Args) {
			return os.Args[i+2]
		}
	}
	return ui.SystemLang()
}

// h picks the Spanish or English help text.
func h(es, en string) string {
	if ui.Lang == "es" {
		return es
	}
	return en
}
