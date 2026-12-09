package ui

import (
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// editState is the one numeric field being typed into, if any.
type editState struct {
	id   string // control being edited; empty when none
	buf  string
	orig string // text when the edit began (free-text fields)
	all  bool   // the whole text is selected: typing replaces it
	seen bool   // the control was laid out this tick
}

// repeat reports a key press, repeating while held like a text field does.
func repeat(k ebiten.Key) bool {
	d := inpututil.KeyPressDuration(k)
	return d == 1 || d > 30 && d%4 == 0
}

// typing handles keys for the field with this id. It returns the parsed
// value when the edit is committed (Enter, Tab) and whether it was.
// Esc cancels.
func (e *editState) typing(lo, hi float64) (float64, bool) {
	for _, r := range ebiten.AppendInputChars(nil) {
		if !strings.ContainsRune("0123456789.,-+", r) {
			continue
		}
		if e.all {
			e.buf, e.all = "", false
		}
		if len(e.buf) < 12 {
			e.buf += string(r)
		}
	}
	if repeat(ebiten.KeyBackspace) {
		if e.all {
			e.buf, e.all = "", false
		} else if e.buf != "" {
			e.buf = e.buf[:len(e.buf)-1]
		}
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		e.id = ""
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter),
		inpututil.IsKeyJustPressed(ebiten.KeyTab):
		return e.commit(lo, hi)
	}
	return 0, false
}

// commit ends the edit and parses the text, accepting a decimal comma. An
// unreadable entry keeps the old value.
func (e *editState) commit(lo, hi float64) (float64, bool) {
	e.id = ""
	v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(e.buf), ",", "."), 64)
	if err != nil {
		return 0, false
	}
	return min(max(v, lo), hi), true
}

// typeText edits e.buf as free text (any printable character, spaces too),
// up to max runes. It reports whether the text changed, and ends the edit
// on Enter or Tab; Esc restores the text the edit began with.
func (e *editState) typeText(max int) (changed bool) {
	r := []rune(e.buf)
	for _, c := range ebiten.AppendInputChars(nil) {
		if c < 0x20 || c == 0x7f {
			continue
		}
		if e.all {
			r, e.all = nil, false
		}
		if len(r) < max {
			r = append(r, c)
			changed = true
		}
	}
	if repeat(ebiten.KeyBackspace) && len(r) > 0 {
		if e.all {
			r, e.all = nil, false
		} else {
			r = r[:len(r)-1]
		}
		changed = true
	}
	e.buf = string(r)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		e.buf, e.id, changed = e.orig, "", true
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter),
		inpututil.IsKeyJustPressed(ebiten.KeyTab):
		e.id = ""
	}
	return changed
}
