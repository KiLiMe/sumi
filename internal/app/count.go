package app

import (
	"time"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/text"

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

// Only the visible document needs statistics. Delay taking a snapshot until
// typing stops so timers never retain a succession of large buffers. Counting
// needs the window thread to take the snapshot and publish the result; without
// a delivery (a windowless test), the timer must not touch the document.
func (a *App) countStats() {
	delivery := a.delivery
	t := a.current()
	if delivery == nil || t == nil || t.loading || t.doc == nil {
		return
	}
	d := t.doc
	ver := d.TrackEdits()
	if t.stats != nil && t.statsVer == ver || t.countTimer != nil && t.countVer == ver {
		return
	}
	t.cancelCount()
	t.stats = nil
	size := len(d.String())
	if size <= uiw.CountLimit {
		return
	}
	t.countVer = ver
	t.countTimer = time.AfterFunc(countDelayFor(size), func() {
		// Unlike post, never fall back to touching the document on the timer
		// goroutine; a dropped update leaves the timer armed until the text
		// changes or the window closes.
		delivery.Post(func() { a.startCount(delivery, t, d, ver) })
	})
}

func (a *App) startCount(delivery *vapp.Delivery, t *tab, d *text.Editor, ver uint64) {
	// A replacement document may start at the same journal revision.
	if t.doc != d || t.countVer != ver {
		return
	}
	if a.current() != t || d.TrackEdits() != ver {
		t.countTimer = nil
		return
	}
	snapshot := d.String()
	go func() {
		stats := uiw.CountText(snapshot)
		delivery.Post(func() {
			if !a.isOpen(t) || t.doc != d || d.TrackEdits() != ver {
				return
			}
			t.countTimer = nil
			t.stats, t.statsVer = stats, ver
			a.redraw()
		})
	}()
}

func (t *tab) cancelCount() {
	if t.countTimer != nil {
		t.countTimer.Stop()
		t.countTimer = nil
	}
}
