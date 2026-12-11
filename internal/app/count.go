package app

import (
	"time"

	"github.com/egoist/mygo"

	uiw "sumi/internal/ui"
)

// countDelay is how long a text has to hold still before it is counted:
// counting a large file walks all of it, and a keystroke a moment later
// would make the walk empty work.
const countDelay = 250 * time.Millisecond

// countDelayFor is how long a text of size bytes has to hold still. A walk of
// a large text costs more, and comes back more often while the user types, so
// it waits longer: a quarter of a second up to 4 MB, then half a second per
// 4 MB, and no more than three seconds.
func countDelayFor(size int) time.Duration {
	if size <= 0 {
		return countDelay
	}
	d := countDelay + time.Duration((size-1)/(4<<20))*500*time.Millisecond
	if d > 3*time.Second {
		return 3 * time.Second
	}
	return d
}

// countStats starts the counts the bar cannot take itself. A text small
// enough is counted as the bar draws, so its tab keeps no count here.
func (a *App) countStats() {
	for _, t := range a.tabs {
		a.maybeCount(t)
	}
}

// maybeCount starts a count of the tab's text when it is too big for the
// bar, once the text has held still for a moment, and drops the count of a
// text that became small enough to count as it draws.
func (a *App) maybeCount(t *tab) {
	if t.loading {
		// The text is still coming in: counting the empty tab would say a
		// file of no characters has arrived.
		return
	}
	if t.buf.Len() <= uiw.CountLimit {
		t.stats, t.statsVer, t.counting = nil, 0, 0
		return
	}
	ver := t.buf.Version()
	if ver == t.statsVer || ver == t.counting {
		return
	}
	t.counting = ver
	time.AfterFunc(countDelayFor(t.buf.Len()), func() {
		mygo.RunOnMain(func() { a.count(t, ver) })
	})
}

// count walks the text of the tab off the thread that draws, and keeps the
// numbers when the text is still the one that was walked.
func (a *App) count(t *tab, ver uint64) {
	if !a.isOpen(t) {
		return
	}
	// The snapshot is the text of this version, read from any goroutine: a
	// large text is copied for the count off the thread that draws, rather
	// than in a frame.
	snap := t.buf.Snapshot()
	if snap.Version() != ver {
		// The text moved on while the count waited: the moment it holds
		// still again, count that.
		t.counting = 0
		a.maybeCount(t)
		return
	}
	go func() {
		stats := uiw.CountText(snap.String())
		mygo.RunOnMain(func() {
			t.counting = 0
			if !a.isOpen(t) || t.buf.Version() != ver {
				return
			}
			t.stats, t.statsVer = stats, ver
			a.redraw()
		})
	}()
}
