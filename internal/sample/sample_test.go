package sample

import (
	"image"
	"image/png"
	"os"
	"testing"
)

func TestPaintingIsOpaqueAndVaried(t *testing.T) {
	img := Painting(320, 200)
	var lo, hi uint8 = 255, 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] != 255 {
			t.Fatal("painting must be opaque")
		}
		lo, hi = min(lo, img.Pix[i+1]), max(hi, img.Pix[i+1])
	}
	if hi-lo < 100 {
		t.Fatalf("painting too flat: green range %d..%d", lo, hi)
	}
	if out := os.Getenv("GOSIC_SAMPLE_OUT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, Painting(1400, 1000)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMoreSamplesAreVaried(t *testing.T) {
	for name, img := range map[string]*image.NRGBA{"sphere": Sphere(120, 90), "emblem": Emblem(100, 100), "sprite": Sprite(64, 64)} {
		seen := map[[3]uint8]bool{}
		for i := 0; i < len(img.Pix); i += 4 {
			if img.Pix[i+3] != 255 {
				t.Fatalf("%s: not opaque", name)
			}
			seen[[3]uint8{img.Pix[i], img.Pix[i+1], img.Pix[i+2]}] = true
		}
		if len(seen) < 4 {
			t.Fatalf("%s: only %d colours", name, len(seen))
		}
	}
}
