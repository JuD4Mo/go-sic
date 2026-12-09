package ui

import (
	"testing"

	"github.com/JuD4Mo/go-sic/internal/core"
)

func settle(h *history, s core.Settings) {
	for range 30 {
		h.observe(s, false, 1.0/60)
	}
}

func TestHistoryUndoRedo(t *testing.T) {
	a := core.Defaults()
	h := newHistory(a)
	b := a
	b.Cols = 200
	settle(&h, b)
	c := b
	c.Invert = true
	settle(&h, c)

	got, ok := h.Undo(c)
	if !ok || got != b {
		t.Fatalf("undo 1 = %+v %v, want cols 200 not inverted", got.Cols, got.Invert)
	}
	got, _ = h.Undo(got)
	if got != a {
		t.Fatal("undo 2 should return the defaults")
	}
	if _, ok := h.Undo(got); ok {
		t.Fatal("nothing left to undo")
	}
	got, ok = h.Redo(got)
	if !ok || got != b {
		t.Fatal("redo should return cols 200")
	}
}

func TestHistoryDragIsOneStep(t *testing.T) {
	a := core.Defaults()
	h := newHistory(a)
	s := a
	for i := range 50 { // a slider drag, one value per tick, hand still down
		s.Brightness = float64(i) / 100
		h.observe(s, true, 1.0/60)
	}
	settle(&h, s)
	if len(h.undo) != 1 {
		t.Fatalf("steps = %d, want 1", len(h.undo))
	}
}

func TestHistoryUndoKeepsUnsettledChange(t *testing.T) {
	a := core.Defaults()
	h := newHistory(a)
	b := a
	b.Gamma = 2
	h.observe(b, false, 1.0/60) // changed but not yet settled
	got, ok := h.Undo(b)
	if !ok || got != a {
		t.Fatal("undo should step back over the unsettled change")
	}
	if got, ok = h.Redo(got); !ok || got != b {
		t.Fatal("redo should bring the unsettled change back")
	}
}

func TestHistoryNewChangeClearsRedo(t *testing.T) {
	a := core.Defaults()
	h := newHistory(a)
	b := a
	b.Cols = 90
	settle(&h, b)
	got, _ := h.Undo(b)
	c := got
	c.Ramp = "tinta"
	settle(&h, c)
	if _, ok := h.Redo(c); ok {
		t.Fatal("a fresh change must clear redo")
	}
}
