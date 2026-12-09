package ui

import "github.com/JuD4Mo/go-sic/internal/core"

// history keeps settled looks for undo and redo. A change is recorded once
// the hand has let go and the settings have been still for a moment, so one
// slider drag or one burst of wheel ticks is one step.
type history struct {
	undo, redo []core.Settings
	committed  core.Settings
	since      float64 // seconds the uncommitted change has been still
	last       core.Settings
}

const (
	historySettle = 0.4 // seconds
	historyDepth  = 200
)

func newHistory(s core.Settings) history { return history{committed: s, last: s} }

// observe is called every tick with the live settings.
func (h *history) observe(s core.Settings, busy bool, dt float64) {
	if s != h.last {
		h.last, h.since = s, 0
		return
	}
	if s == h.committed || busy {
		return
	}
	if h.since += dt; h.since >= historySettle {
		h.commit(s)
	}
}

func (h *history) commit(s core.Settings) {
	if s == h.committed {
		return
	}
	h.undo = append(h.undo, h.committed)
	if len(h.undo) > historyDepth {
		h.undo = h.undo[1:]
	}
	h.redo = h.redo[:0]
	h.committed, h.last = s, s
}

// Undo returns the previous look, if any. live is the current settings,
// committed first so an unsettled change is not lost.
func (h *history) Undo(live core.Settings) (core.Settings, bool) {
	h.commit(live)
	if len(h.undo) == 0 {
		return live, false
	}
	prev := h.undo[len(h.undo)-1]
	h.undo = h.undo[:len(h.undo)-1]
	h.redo = append(h.redo, h.committed)
	h.committed, h.last = prev, prev
	return prev, true
}

// Redo steps forward again after an undo.
func (h *history) Redo(live core.Settings) (core.Settings, bool) {
	if live != h.committed || len(h.redo) == 0 {
		return live, false
	}
	next := h.redo[len(h.redo)-1]
	h.redo = h.redo[:len(h.redo)-1]
	h.undo = append(h.undo, h.committed)
	h.committed, h.last = next, next
	return next, true
}
