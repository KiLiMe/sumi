package app

import (
	"github.com/egoist/mygo"

	"sumi/internal/i18n"
	"sumi/internal/sys"
)

// CheckDisk looks at the files of the tabs when the window comes back to
// the front, as FeatherPad does when its window is activated: a file another
// program wrote is offered for reading again, and one that went away is said
// to be gone. A tab with unsaved changes is asked rather than told: the text
// in the window is the user's, whatever is on the disk.
func (a *App) CheckDisk() {
	for _, t := range a.tabs {
		a.checkTab(t)
	}
}

// checkTab asks about one tab, or says nothing when its file is as it was.
func (a *App) checkTab(t *tab) {
	if t.path == "" || t.loading {
		return
	}
	st, err := sys.Stat(t.path)
	if err != nil {
		if t.stamp.Known() {
			// Said once: the stamp of a file that is gone is no stamp, so
			// the next look says nothing more about it.
			t.stamp = sys.Stamp{}
			a.say(i18n.F("fileGone", map[string]any{"path": t.path}))
		}
		return
	}
	if st == t.stamp {
		return
	}
	// The new stamp is recorded before the question is asked: a dialog left
	// open, or a window that comes back to the front again, must not bring
	// the same question twice.
	t.stamp = st
	a.offerReload(t)
}

// offerReload asks whether to read the file again. The safe answer is the
// default one: the text in the window when it has changes of its own, and
// the file when it has none.
func (a *App) offerReload(t *tab) {
	opts := mygo.MessageOptions{
		Parent:        a.win,
		Type:          mygo.MessageQuestion,
		Title:         i18n.T("changedOnDiskTitle"),
		DefaultButton: 0,
		CancelButton:  1,
	}
	readAgain := 0
	if t.modified() {
		// Reading the file again would throw away what was typed here, so
		// the button that keeps the text comes first and is the default.
		opts.Message = i18n.F("changedOnDiskUnsaved", map[string]any{"name": t.title})
		opts.Buttons = []string{i18n.T("keepMine"), i18n.T("reload")}
		opts.DestructiveButtons = []int{1}
		readAgain = 1
	} else {
		opts.Message = i18n.F("changedOnDisk", map[string]any{"name": t.title})
		opts.Buttons = []string{i18n.T("reload"), i18n.T("keepAsIs")}
	}
	res, err := mygo.Dialog.Message(opts)
	if err != nil || res.Button != readAgain {
		return
	}
	a.reloadSaid(t)
}

// ReloadFile reads the file of the tab in front again, by hand. What the
// tab holds goes: the changes it has of its own are asked about first, the
// same way the question about another program's change is.
func (a *App) ReloadFile() {
	t := a.current()
	if t == nil {
		return
	}
	if t.path == "" {
		a.say(i18n.T("reloadNoFile"))
		return
	}
	if t.modified() && !a.ask(mygo.MessageQuestion, "reloadTitle", "reloadUnsaved", "reload", true, map[string]any{"name": t.title}) {
		return
	}
	a.reloadSaid(t)
}

// reloadSaid reads the file of t again and says so in the bar: the reload is
// what both the window coming back to the front and the menu item do.
func (a *App) reloadSaid(t *tab) {
	if a.reload(t) {
		a.say(i18n.F("reloaded", map[string]any{"path": t.path}))
	}
}

// reload reads the file of t again and puts it in the tab, keeping the
// encoding and the line ending of the file it finds. The text of the tab is
// replaced, unsaved changes included: the caller has asked first.
func (a *App) reload(t *tab) bool {
	if t.path == "" {
		return false
	}
	doc, err := sys.ReadText(t.path)
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": t.path}))
		return false
	}
	if !a.isOpen(t) {
		// The tab went while the file was read: nothing to put it in.
		return false
	}
	a.put(t, doc)
	a.refresh()
	return true
}

// confirmOverwrite tells whether the tab may write its file: one that
// another program changed since this window read it is written over only
// after a yes, so the other program's text is not lost without a word.
func (a *App) confirmOverwrite(t *tab) bool {
	if t.path == "" || !t.stamp.Known() {
		// A tab that was never written has no file to conflict with.
		return true
	}
	if !a.fileMoved(t) {
		// Gone, or as this window left it: writing is what it expects.
		return true
	}
	return a.ask(mygo.MessageWarning, "overwriteTitle", "overwriteAsk", "overwrite", true, map[string]any{"name": t.title})
}

// fileGone says whether the file of the tab is no longer on the disk. A timer
// that writes files must not write one back into existence behind the user's
// back, however much the text in the window is theirs.
func (a *App) fileGone(t *tab) bool {
	if t.path == "" {
		return false
	}
	_, err := sys.Stat(t.path)
	return err != nil
}

// fileMoved says whether another program wrote the file of t since this window
// read or saved it. A file that is gone is not a file that moved: there is
// nothing of another program's to keep.
func (a *App) fileMoved(t *tab) bool {
	if t.path == "" || !t.stamp.Known() {
		return false
	}
	st, err := sys.Stat(t.path)
	return err == nil && st != t.stamp
}
