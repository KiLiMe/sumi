package app

import (
	"slices"

	uiw "sumi/internal/ui"
)

// One byte per tracked line avoids allocating a decoration for every row of
// a large paste. The view only translates the visible slice into gutter bars.
type changeHistory struct {
	cursor uint64
	lines  []uiw.LineChange
}

func (t *tab) syncChanges() {
	h := &t.changes
	if h.cursor == t.doc.TrackEdits() {
		return
	}
	edits, cursor, ok := t.doc.LineEditsSince(h.cursor, nil)
	h.cursor = cursor
	if !ok || t.doc.RuneCount() > 2<<20 {
		h.lines = nil
		return
	}
	for _, e := range edits {
		// A small result can still come from deleting a very large source.
		if e.Line+max(e.RemovedLines, e.InsertedLines) > 2<<20 {
			h.lines = nil
			return
		}
		first := e.Line
		end := first + e.RemovedLines + 1
		if end > len(h.lines) {
			h.lines = append(h.lines, make([]uiw.LineChange, end-len(h.lines))...)
		}
		if delta := e.InsertedLines - e.RemovedLines; delta > 0 {
			h.lines = slices.Insert(h.lines, end, make([]uiw.LineChange, delta)...)
		} else if delta < 0 {
			h.lines = slices.Delete(h.lines, end+delta, end)
		}
		for i := first; i <= first+e.InsertedLines; i++ {
			h.lines[i] = uiw.LineModified
		}
	}
	if !t.modified() {
		h.clean()
	}
}

func (h *changeHistory) clean() {
	for i, change := range h.lines {
		if change == uiw.LineModified {
			h.lines[i] = uiw.LineSaved
		}
	}
}
