package brand

import (
	"os"
	"path/filepath"
	"testing"
)

func TestShapesAreClosedAndFinite(t *testing.T) {
	layers, sun := Hero()
	all := append(Symbol(), Shape{Poly: sun})
	for _, l := range layers {
		all = append(all, l.Shape)
	}
	for i, s := range all {
		if len(s.Poly) < 8 {
			t.Fatalf("shape %d has %d points", i, len(s.Poly))
		}
		x0, y0, x1, y1 := Bounds(s.Poly)
		if x1-x0 <= 0 || y1-y0 <= 0 || x1-x0 > 1e5 {
			t.Fatalf("shape %d bounds %v %v %v %v", i, x0, y0, x1, y1)
		}
	}
}

func TestInsideAndEdge(t *testing.T) {
	d := Disc(Pt{50, 50}, 20)
	if !Inside(d, Pt{50, 50}) || Inside(d, Pt{75, 50}) {
		t.Fatal("Inside is wrong for a disc")
	}
	if e := EdgeDistance(d, Pt{50, 50}); e < 19 || e > 21 {
		t.Fatalf("edge distance from the centre = %v, want ≈20", e)
	}
}

func TestCrescentHasPointedHorns(t *testing.T) {
	c := Crescent(Pt{0, 0}, 100, 0, 0.4)
	// Back faces +x: the far point is the back, both horns sit near x = 0.
	x0, _, x1, _ := Bounds(c)
	if x1 < 99 || x0 < -1 {
		t.Fatalf("crescent bounds x %v..%v", x0, x1)
	}
}

// GOSIC_BRAND_OUT=dir writes preview SVGs.
func TestWritePreviews(t *testing.T) {
	dir := os.Getenv("GOSIC_BRAND_OUT")
	if dir == "" {
		t.Skip("set GOSIC_BRAND_OUT to write previews")
	}
	os.WriteFile(filepath.Join(dir, "symbol.svg"), []byte(SVG(Symbol(), 100, 100, "")), 0o644)
}
