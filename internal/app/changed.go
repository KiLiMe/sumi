package app

import (
	"slices"

	"sumi/internal/i18n"
	"sumi/internal/sys"
)

// CheckDisk looks at the files of the tabs when the window comes back to the
// front: a file another program wrote is offered for reading again, and one
// that went away is said to be gone.
func (a *App) CheckDisk() {
	a.diskChecks = nil
	for i, t := range a.tabs {
		if a.dialog.active {
			a.diskChecks = slices.Clone(a.tabs[i:])
			return
		}
		a.checkTab(t)
	}
}

// Only mark a version as notified when its prompt can be shown. The user
// may have closed or saved a later tab while answering an earlier question.
func (a *App) continueDiskChecks() {
	for !a.dialog.active && len(a.diskChecks) > 0 {
		t := a.diskChecks[0]
		a.diskChecks = a.diskChecks[1:]
		if a.isOpen(t) {
			a.checkTab(t)
		}
	}
	if len(a.diskChecks) == 0 {
		a.diskChecks = nil
	}
}

// checkTab asks about one tab, or says nothing when its file is as it was.
func (a *App) checkTab(t *tab) {
	if t.path == "" || t.loading {
		return
	}
	st, err := sys.Stat(t.path)
	if err != nil {
		if t.stamp.Known() && !t.missing {
			t.missing = true
			t.notified = sys.Stamp{}
			a.say(i18n.F("fileGone", map[string]any{"path": t.path}))
		}
		return
	}
	t.missing = false
	if st == t.stamp || st == t.notified {
		return
	}
	// Suppress duplicate prompts without acknowledging an unread disk version.
	t.notified = st
	a.offerReload(t)
}

// offerReload asks whether to read the file again. The safe answer is the
// default one: the text in the window when it has changes of its own, and
// the file when it has none.
func (a *App) offerReload(t *tab) {
	if t.modified() {
		a.showDialog(i18n.T("changedOnDiskTitle"),
			i18n.F("changedOnDiskUnsaved", map[string]any{"name": t.title}),
			[]dialogButton{
				{label: i18n.T("keepMine"), primary: true},
				{label: i18n.T("reload"), danger: true, run: func() { a.reloadSaid(t) }},
			})
		return
	}
	a.showDialog(i18n.T("changedOnDiskTitle"),
		i18n.F("changedOnDisk", map[string]any{"name": t.title}),
		[]dialogButton{
			{label: i18n.T("reload"), primary: true, run: func() { a.reloadSaid(t) }},
			{label: i18n.T("keepAsIs")},
		})
}
