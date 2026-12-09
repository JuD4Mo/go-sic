package ui

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/JuD4Mo/go-sic/assets"
	"github.com/JuD4Mo/go-sic/internal/core"
	"github.com/JuD4Mo/go-sic/internal/render"
	"github.com/JuD4Mo/go-sic/internal/sample"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ncruces/zenity"
)

const (
	revealSecs  = 0.7  // glyphs settle in after a new picture; never blocks work
	exportWidth = 3600 // pixels across for PNG export
)

// App is the ebiten.Game for the studio.
type App struct {
	faces assets.Faces
	t     *Type
	s     float64 // device scale

	// The work: picture → cells → grid. Only parameter changes touch these.
	settings  core.Settings
	pic       *picture
	picImg    *ebiten.Image // preview texture for comparing
	cells     core.Cells
	fine      core.Cells // 2×4 per cell, only for braille
	grid      core.Grid
	gridASCII bool
	mapTime   time.Duration

	cellsDirty, gridDirty, sheetDirty bool

	// Rendering of the work, reused across frames.
	canvas   render.Canvas
	atlas    *render.Atlas
	atlasKey string
	reveal   float64
	paperImg *ebiten.Image // optional paper texture preview
	paperKey [3]float64
	paperHex string
	thumbs   thumbs

	// The frame (identity, surfaces) and the controls layer, each cached
	// until what they show changes.
	bg       *ebiten.Image
	welcome  welcomeState
	perf     *perfRun
	layer    *ebiten.Image
	layerKey layerKey
	layerOK  bool

	view view
	hist history

	in       input
	active   string
	hot      string
	tip      string
	tipT     float64
	lastDown time.Time
	dt       float64 // seconds since the last update
	lastTick time.Time
	compare  float64 // 0..1: the original shown through the work
	split    float64 // compare tool: fraction of the work showing the original
	scroll   float64
	open     map[string]*bool
	menu     menu
	edit     editState // numeric field being typed into

	tab        string  // inspector tab
	preset     string  // last applied preset
	exportKind string  // chosen export format
	exportW    int     // PNG width
	panelL     float64 // inspector width in layout units
	tool       string
	panning    bool // temporary hand (space held)

	focus    bool // canvas mode: the work alone
	showGrid bool
	showKeys bool
	showPerf bool
	iconSet  bool

	events chan func() // results from goroutines, applied on the game loop
	toast  string
	toastT float64
	busy   string

	w, h int // screen in device pixels
	opts Options
}

// Options start the studio in a given state; with an export path set it
// renders once, writes the files and quits (batch use).
type Options struct {
	Path     string
	Settings core.Settings
	// Exports maps a format (png, txt, svg, html, ansi) to a file path.
	Exports map[string]string
	Width   int // PNG pixels across, 0 for the default
}

// New builds the studio, starting from opts.Path, or the empty state.
func New(opts Options) (*App, error) {
	f, err := assets.Load()
	if err != nil {
		return nil, err
	}
	if err := render.Init(); err != nil {
		return nil, err
	}
	if opts.Settings.Version == 0 {
		opts.Settings = core.Defaults()
	}
	a := &App{
		faces:    f,
		settings: opts.Settings,
		events:   make(chan func(), 16),
		opts:     opts,
		hist:     newHistory(opts.Settings),
		view:     newView(),
		tool:     toolMove,
		split:    0.5,
		exportW:  exportWidth,
		perf:     newPerfRun(),
	}
	switch {
	case opts.Path != "":
		p, err := loadFile(opts.Path)
		if err != nil {
			return nil, err
		}
		a.setPicture(p)
	case opts.Batch():
		a.loadSample()
	}
	return a, nil
}

// Batch reports whether the app only renders exports and exits.
func (o Options) Batch() bool { return len(o.Exports) > 0 }

func (a *App) loadSample() { a.setPicture(newPicture(sample.Painting(1400, 1000), "ejemplo")) }

// runBatch writes the requested exports from the current grid.
func (a *App) runBatch() error {
	for kind, path := range a.opts.Exports {
		if kind == "png" {
			width := a.opts.Width
			if width <= 0 {
				width = exportWidth
			}
			img, err := render.Raster(a.grid, a.settings, a.faces.Mono, width, 1)
			if err != nil {
				return err
			}
			if err := savePNG(path, img); err != nil {
				return err
			}
			continue
		}
		data, err := a.textExport(kind)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			return err
		}
	}
	return ebiten.Termination
}

// textExport renders one of the text formats.
func (a *App) textExport(kind string) (string, error) {
	g, s := a.grid, a.settings
	switch kind {
	case "txt":
		return g.Text(), nil
	case "ansi":
		return core.ANSI(g, s), nil
	case "html":
		return core.HTML(g, s, a.pic.name), nil
	case "svg":
		return core.SVG(g, s, render.StyleAspect(g.Style, a.faces.Mono)), nil
	}
	return "", fmt.Errorf("formato desconocido: %s", kind)
}

func (a *App) setPicture(p *picture) {
	a.pic = p
	if a.picImg != nil {
		a.picImg.Deallocate()
		a.picImg = nil
	}
	a.cellsDirty, a.reveal = true, 0
	a.view = newView()
	a.preset = ""
}

func (a *App) say(msg string) { a.toast, a.toastT = msg, 0 }

func (a *App) fail(err error) {
	if err == nil || errors.Is(err, zenity.ErrCanceled) {
		return
	}
	a.say(err.Error())
}

func (a *App) openPath(path string) {
	a.busy = "leyendo…"
	go func() {
		p, err := loadFile(path)
		a.events <- func() {
			a.busy = ""
			if err != nil {
				a.fail(err)
				return
			}
			a.setPicture(p)
		}
	}()
}

func (a *App) openDialog() {
	go func() {
		path, err := askOpen()
		a.events <- func() {
			if err != nil {
				a.fail(err)
				return
			}
			a.openPath(path)
		}
	}()
}

// export asks where to save and writes the work in the given format. GPU
// work stays on the game loop; dialogs and encoding run outside it.
func (a *App) export(kind string) {
	if a.pic == nil {
		a.say("primero abre una imagen")
		return
	}
	name := baseName(a.pic.name) + "." + kind
	ext := kind
	if kind == "ansi" {
		name, ext = baseName(a.pic.name)+".ans", "ans"
	}
	go func() {
		path, err := askSave(name, ext)
		a.events <- func() {
			if err != nil {
				a.fail(err)
				return
			}
			var write func() error
			var detail string
			if kind == "png" {
				img, err := render.Raster(a.grid, a.settings, a.faces.Mono, a.exportW, 1)
				if err != nil {
					a.fail(err)
					return
				}
				detail = fmt.Sprintf(" · %d × %d px", img.Bounds().Dx(), img.Bounds().Dy())
				write = func() error { return savePNG(path, img) }
			} else {
				data, err := a.textExport(kind)
				if err != nil {
					a.fail(err)
					return
				}
				write = func() error { return os.WriteFile(path, []byte(data), 0o644) }
			}
			a.busy = "guardando…"
			go func() {
				err := write()
				a.events <- func() {
					a.busy = ""
					if err != nil {
						a.fail(err)
						return
					}
					a.say(fmt.Sprintf(L("Guardado en %s"), shortPath(path)) + detail)
				}
			}()
		}
	}()
}

// copy puts the work on the clipboard as plain text or ANSI.
func (a *App) copy(ansi bool) {
	if a.pic == nil {
		return
	}
	kind, what := "txt", "Texto copiado"
	if ansi {
		kind, what = "ansi", "ANSI copiado"
	}
	data, _ := a.textExport(kind)
	go func() {
		err := copyText(data)
		a.events <- func() {
			if err != nil {
				a.fail(err)
				return
			}
			a.say(what)
		}
	}()
}

func shortPath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home) {
		return "~" + p[len(home):]
	}
	return p
}

// pasteImage opens the image (or copied image file) on the clipboard.
func (a *App) pasteImage() {
	a.busy = "leyendo el portapapeles…"
	go func() {
		data, path, err := pasteImageData()
		if err == nil && path != "" {
			a.events <- func() { a.busy = ""; a.openPath(path) }
			return
		}
		var p *picture
		if err == nil {
			p, err = decode(bytes.NewReader(data), "portapapeles.png")
		}
		a.events <- func() {
			a.busy = ""
			if err != nil {
				a.fail(err)
				return
			}
			a.setPicture(p)
		}
	}()
}
