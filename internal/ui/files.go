package ui

import (
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ncruces/zenity"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// picture is a decoded source, kept as NRGBA for fast sampling, plus a
// bounded copy for on-screen comparison.
type picture struct {
	name    string
	full    *image.NRGBA
	preview *image.NRGBA
}

const previewSide = 2048

func decode(r io.Reader, name string) (*picture, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, fmt.Errorf("no pude leer %s: %w", name, err)
	}
	return newPicture(img, name), nil
}

func newPicture(img image.Image, name string) *picture {
	b := img.Bounds()
	full, ok := img.(*image.NRGBA)
	if !ok || b.Min != (image.Point{}) {
		full = image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(full, full.Bounds(), img, b.Min, draw.Src)
	}
	p := &picture{name: name, full: full, preview: full}
	if s := max(b.Dx(), b.Dy()); s > previewSide {
		w, h := b.Dx()*previewSide/s, b.Dy()*previewSide/s
		p.preview = image.NewNRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
		xdraw.CatmullRom.Scale(p.preview, p.preview.Bounds(), full, full.Bounds(), xdraw.Src, nil)
	}
	return p
}

func loadFile(path string) (*picture, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return decode(f, filepath.Base(path))
}

// imageFilter is built per call so it follows the current language.
func imageFilter() zenity.FileFilter {
	return zenity.FileFilter{Name: L("Imágenes"), Patterns: []string{"*.png", "*.jpg", "*.jpeg", "*.gif", "*.webp"}, CaseFold: true}
}

func askOpen() (string, error) {
	return zenity.SelectFile(zenity.Title(L("Abrir imagen · Go(sic)")), zenity.FileFilters{imageFilter()})
}

func askSave(suggested, ext string) (string, error) {
	path, err := zenity.SelectFileSave(
		zenity.Title(L("Guardar · Go(sic)")),
		zenity.Filename(suggested),
		zenity.ConfirmOverwrite(),
		zenity.FileFilters{{Name: strings.ToUpper(ext), Patterns: []string{"*." + ext}}},
	)
	if err == nil && !strings.EqualFold(filepath.Ext(path), "."+ext) {
		path += "." + ext
	}
	return path, err
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// baseName strips the extension for suggested export names.
func baseName(name string) string {
	if name == "" {
		return "gosic"
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}
