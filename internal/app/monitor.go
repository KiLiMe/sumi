package app

import (
	"time"

	"github.com/vivaui/viva/text"
)

func (a *App) monitorTarget() *tab {
	t := a.current()
	if t == nil || t.path == "" || t.loading || t.preview || a.closing {
		return nil
	}
	return t
}

func (a *App) toggleMonitor() {
	if t := a.monitorTarget(); t != nil {
		t.monitor = !t.monitor
		if !t.monitor {
			t.autoReload, t.follow = false, false
		}
		a.syncMonitor()
	}
}

func (a *App) toggleAutoReload() {
	if t := a.monitorTarget(); t != nil {
		t.autoReload = !t.autoReload
		if t.autoReload {
			t.monitor = true
		} else {
			t.follow = false
		}
		a.syncMonitor()
	}
}

func (a *App) toggleFollow() {
	if t := a.monitorTarget(); t != nil {
		t.follow = !t.follow
		if t.follow {
			t.monitor, t.autoReload = true, true
			t.followEnd()
		}
		a.syncMonitor()
	}
}

func (t *tab) followEnd() {
	if t.paged != nil {
		t.pagedFollowEnd()
		return
	}
	end := t.doc.RuneCount()
	t.doc.SetSelection(text.Range{Start: end, End: end})
	t.view.Code.Reveal(t.doc.ByteOffset(end))
}

func (a *App) stopMonitor() {
	if a.monitorTimer != nil {
		a.monitorTimer.Stop()
		a.monitorTimer = nil
		a.monitorSlot.Release()
		a.monitorSlot = nil
	}
}

func (a *App) syncMonitor() {
	a.redraw()
	for _, t := range a.tabs {
		if t.monitor && !a.closing {
			a.armMonitor()
			return
		}
	}
	a.stopMonitor()
}

// One outstanding tick bounds the work queued while the window is busy.
func (a *App) armMonitor() {
	delivery := a.delivery
	if a.monitorTimer != nil || delivery == nil || a.closing {
		return
	}
	slot := delivery.NewLatest()
	if slot == nil {
		return
	}
	a.monitorSlot = slot
	a.monitorTimer = time.AfterFunc(time.Second, func() {
		// Unlike post, never fall back to touching tabs on the timer thread.
		delivery.PostLatest(slot, func() {
			if slot != a.monitorSlot || a.closing {
				return
			}
			a.stopMonitor()
			a.pollMonitors()
			a.armMonitor()
		})
	})
}

func (a *App) pollMonitors() {
	for _, t := range a.tabs {
		if a.dialog.active {
			return
		}
		if t.monitor {
			a.checkTab(t)
		}
	}
}
