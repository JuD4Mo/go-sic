// Package assets embeds Go(sic)'s typefaces. All three are SIL OFL 1.1; the
// licence texts sit next to the font files and must ship with the app.
package assets

import (
	"bytes"
	_ "embed"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

var (
	//go:embed fonts/IBMPlexMono-Regular.ttf
	monoTTF []byte
	//go:embed fonts/IBMPlexMono-Medium.ttf
	monoMediumTTF []byte
	//go:embed fonts/SourceSans3-VF.ttf
	sansTTF []byte
	//go:embed fonts/ShipporiMincho-Regular.ttf
	serifTTF []byte
)

// Faces are the three type registers of the identity.
type Faces struct {
	Mono       *text.GoTextFaceSource // canvas, coordinates, values
	MonoMedium *text.GoTextFaceSource
	Sans       *text.GoTextFaceSource // menus, labels
	Serif      *text.GoTextFaceSource // titles, signature, 間
}

var (
	once  sync.Once
	faces Faces
	err   error
)

// Load parses the embedded fonts once.
func Load() (Faces, error) {
	once.Do(func() {
		for _, f := range []struct {
			dst **text.GoTextFaceSource
			src []byte
		}{
			{&faces.Mono, monoTTF}, {&faces.MonoMedium, monoMediumTTF},
			{&faces.Sans, sansTTF}, {&faces.Serif, serifTTF},
		} {
			if *f.dst, err = text.NewGoTextFaceSource(bytes.NewReader(f.src)); err != nil {
				return
			}
		}
	})
	return faces, err
}
