package app

import (
	"time"

	uiw "sumi/internal/ui"
)

// countDelay is how long a text has to hold still before it is counted:
// counting a large file walks all of it.
const countDelay = 250 * time.Millisecond

// countDelayFor is how long a text of size bytes has to hold still.
func countDelayFor(size int) time.Duration {
	d := countDelay + time.Duration(max(size-1, 0)/(4<<20))*500*time.Millisecond
	return min(d, 3*time.Second)
}

// countStats starts the counts the bar cannot take itself. A text small
// enough is counted as the bar draws, so its tab keeps no count here.
func (a *App) countStats() {
	for _, t := range a.tabs {
		a.maybeCount(t)
	}
}

// maybeCount starts a count of the tab's text when it is too big for the
// bar, once the text has held still for a moment.
func (a *App) maybeCount(t *tab) {
	if t.loading || t.doc == nil {
		return
	}
	textValue := t.doc.String()
	if len(textValue) <= uiw.CountLimit {
		t.stats, t.statsVer, t.countPending = nil, 0, false
		return
	}
	ver := t.doc.TrackEdits()
	if t.stats != nil && ver == t.statsVer {
		t.countPending = false
		return
	}
	if t.countPending && ver == t.countVer {
		return
	}
	t.countPending, t.countVer = true, ver
	time.AfterFunc(countDelayFor(len(textValue)), func() {
		a.post(func() { a.count(t, ver, textValue) })
	})
}

// count walks the text of the tab off the thread that draws, and keeps the
// numbers when the text is still the one that was walked.
func (a *App) count(t *tab, ver uint64, textValue string) {
	if !a.isOpen(t) {
		return
	}
	if t.doc.TrackEdits() != ver {
		if t.countPending && t.countVer == ver {
			t.countPending = false
		}
		a.maybeCount(t)
		return
	}
	go func() {
		stats := uiw.CountText(textValue)
		a.post(func() {
			if t.countPending && t.countVer == ver {
				t.countPending = false
			}
			if !a.isOpen(t) || t.doc.TrackEdits() != ver {
				return
			}
			t.stats, t.statsVer = stats, ver
			a.redraw()
		})
	}()
}
