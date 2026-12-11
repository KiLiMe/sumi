package app

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// tab is one file the window shows: where it is, what it is called, the
// text, and the editor's state over it.
type tab struct {
	path  string
	title string
	buf   *editor.Buffer
	st    *editor.State
	// enc is the encoding the file is read and written in. A tab keeps it
	// from the file it came from, so saving does not change how the file
	// spells its characters.
	enc codec.Encoding
	// langChosen marks a scheme the user picked in the menu: saving the tab
	// under another name then keeps it instead of reading the new extension.
	langChosen bool
	// encDirty marks a change that is not in the text: the encoding the file
	// is written with. The file on disk is still in the one it was read in.
	encDirty bool
	// ending is the line ending saving writes, one for the whole file, and
	// savedEnding is the one the file on disk has: the text is kept with \n
	// breaks, so this is the only record of how the file spells them.
	ending      string
	savedEnding string
	// loading marks a tab whose file is being read in the background: the
	// text is empty until it arrives.
	loading bool
	// stamp is what the file looked like when this tab last read or wrote
	// it: a file whose stamp moved since was written by another program,
	// and the window offers to read it again (see CheckDisk).
	stamp sys.Stamp
	// stats is the count of the text made off the thread that draws, for a
	// text too big for the bar to walk (see maybeCount), and statsVer the
	// buffer version it counts. counting is the version being counted, 0
	// when none is.
	stats    *uiw.TextStats
	statsVer uint64
	counting uint64
}

// modified tells whether the tab differs from its file, in the text or in
// the way it is written.
func (t *tab) modified() bool {
	return t.buf.Modified() || t.encDirty || t.ending != t.savedEnding
}

// NewFile opens an empty tab.
func (a *App) NewFile() {
	a.tabs = append(a.tabs, a.newTab("", i18n.T("untitled"), codec.Decoded{}))
	a.active = len(a.tabs) - 1
	a.message = ""
	a.refresh()
}

// OpenFile asks which file to open.
func (a *App) OpenFile() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  i18n.T("openFile"),
		Filters: []mygo.FileFilter{
			{Name: i18n.T("appName"), Extensions: []string{"*"}},
		},
	})
	if err != nil {
		a.say(err.Error())
		return
	}
	for _, path := range paths {
		a.open(path)
	}
}

// open reads path into a tab: the tab it already has, or a new one in
// place of an empty untitled tab, so that opening a file from a fresh
// window leaves one tab rather than two. A file big enough to take a
// moment is read off the thread that draws.
func (a *App) open(path string) {
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		a.say(i18n.F("droppedFolder", map[string]any{"path": path}))
		return
	}
	for i, t := range a.tabs {
		if t.path != "" && samePath(t.path, path) {
			a.active = i
			a.refresh()
			return
		}
	}
	if err == nil && info.Size() > loadLimit {
		a.openLater(path)
		return
	}
	doc, err := sys.ReadText(path)
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": path}))
		return
	}
	a.place(path, doc)
	a.message = ""
	a.refresh()
}

// place puts a tab of doc in front, in place of the empty untitled tab
// when there is one, and returns it.
func (a *App) place(path string, doc codec.Decoded) *tab {
	t := a.newTab(path, filepath.Base(path), doc)
	if path != "" {
		// The stamp of the file as it was read, so that a later change by
		// another program is noticed, and the read itself is not.
		if st, err := sys.Stat(path); err == nil {
			t.stamp = st
		}
		a.noteRecent(path)
	}
	if len(a.tabs) == 1 && a.tabs[0].path == "" && !a.tabs[0].modified() {
		a.tabs[0] = t
		a.active = 0
		return t
	}
	a.tabs = append(a.tabs, t)
	a.active = len(a.tabs) - 1
	a.followSide(t)
	return t
}

// SaveFile writes the tab in front to its file, asking where when it has
// none yet.
func (a *App) SaveFile() {
	t := a.current()
	if t == nil {
		return
	}
	if t.path == "" {
		a.SaveFileAs()
		return
	}
	a.save(t, t.path)
}

// SaveFileAs asks where to write the tab in front, and writes it there.
func (a *App) SaveFileAs() {
	t := a.current()
	if t == nil {
		return
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.win,
		Title:       i18n.T("saveFileAs"),
		DefaultPath: t.path,
	})
	if err != nil {
		a.say(err.Error())
		return
	}
	if path == "" {
		return
	}
	if a.save(t, path) {
		t.path = path
		t.title = filepath.Base(path)
		if !t.langChosen {
			t.buf.SetLanguage(languages.ForText(path, t.buf.String()))
		}
		a.refresh()
	}
}

// save writes the text of t to path, and says what went wrong when it
// could not.
func (a *App) save(t *tab, path string) bool {
	// Writing over a file another program changed since this window read it
	// loses that program's work: the user is asked rather than told. A tab
	// saved under another name has no stamp for its new path, and the save
	// dialog has already asked about replacing that file.
	if path == t.path && !a.confirmOverwrite(t) {
		return false
	}
	if err := sys.WriteText(path, withEnding(t.buf.String(), t.ending), t.enc); err != nil {
		a.say(i18n.F("saveFailed", map[string]any{"path": path}))
		return false
	}
	t.buf.MarkSaved()
	t.savedEnding = t.ending
	t.encDirty = false
	// The file is the one this tab wrote: its stamp is the new one, so the
	// window does not take its own writing for another program's.
	if st, err := sys.Stat(path); err == nil {
		t.stamp = st
	}
	a.message = ""
	a.redraw()
	return true
}

// withEnding returns text, kept with \n breaks, written with ending: every
// line break of the file is the one the bar names.
func withEnding(text, ending string) string {
	if ending == "" || ending == "\n" {
		return text
	}
	return strings.ReplaceAll(text, "\n", ending)
}

// CloseTab closes the tab at index. A tab with changes asks first: the text
// is the user's, and the window does not throw it away on one key.
func (a *App) CloseTab(index int) {
	if index < 0 || index >= len(a.tabs) {
		return
	}
	if !a.confirmClose(a.tabs[index]) {
		return
	}
	a.tabs = append(a.tabs[:index], a.tabs[index+1:]...)
	if a.active >= len(a.tabs) {
		a.active = len(a.tabs) - 1
	}
	if a.active < 0 {
		a.active = 0
	}
	a.refresh()
}

// CloseOtherTabs closes the tabs except the one in front, as FeatherPad's
// tab menu does; CloseTabsLeft, CloseTabsRight and CloseAllTabs close the
// ones on either side and all of them. The four are one thing, which tabs go
// being the only difference.
func (a *App) CloseOtherTabs() { a.closeWhere(func(i int) bool { return i == a.active }) }
func (a *App) CloseTabsLeft()  { a.closeWhere(func(i int) bool { return i >= a.active }) }
func (a *App) CloseTabsRight() { a.closeWhere(func(i int) bool { return i <= a.active }) }
func (a *App) CloseAllTabs()   { a.closeWhere(func(int) bool { return false }) }

// closeWhere closes every tab keep turns down, asking about each one that
// has changes before it goes, and leaves the front on the tab it was on, or
// on the first of what is left when that one went.
func (a *App) closeWhere(keep func(i int) bool) {
	front := a.current()
	kept := make([]*tab, 0, len(a.tabs))
	for i, t := range a.tabs {
		if keep(i) {
			kept = append(kept, t)
			continue
		}
		// A no leaves every tab as it was, this one too: the question is
		// about losing work, so asking again for the next would not help.
		if !a.confirmClose(t) {
			return
		}
	}
	a.tabs = kept
	a.active = 0
	for i, t := range kept {
		if t == front {
			a.active = i
		}
	}
	a.refresh()
}

// confirmClose tells whether the tab may go: a tab with changes asks first,
// and anything but the discard button keeps it.
func (a *App) confirmClose(t *tab) bool {
	if !t.modified() {
		return true
	}
	return a.askToLoseTheText(t, mygo.MessageWarning, "closeTab", "closeTabAsk", "discard")
}

// askToLoseTheText asks whether the changes of t may go, in the words of
// titleKey and askKey.
func (a *App) askToLoseTheText(t *tab, kind mygo.MessageType, titleKey, askKey, yesKey string) bool {
	return a.askToLose(kind, titleKey, askKey, yesKey, map[string]any{"name": t.title})
}

// askToLose asks, before work goes, in the words of titleKey and askKey, and
// tells whether it may: the button that goes is the one named by yesKey,
// marked as the loss it is, and anything else keeps the work — a window that
// threw the user's typing away on a stray key would be a window no one
// trusts.
func (a *App) askToLose(kind mygo.MessageType, titleKey, askKey, yesKey string, args map[string]any) bool {
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             a.win,
		Type:               kind,
		Title:              i18n.T(titleKey),
		Message:            i18n.F(askKey, args),
		Buttons:            []string{i18n.T(yesKey), i18n.T("cancel")},
		DefaultButton:      1,
		CancelButton:       1,
		DestructiveButtons: []int{0},
	})
	return err == nil && res.Button == 0
}

// FirstTab and LastTab bring the ends of the row to the front.
func (a *App) FirstTab() { a.SelectTab(0) }
func (a *App) LastTab()  { a.SelectTab(len(a.tabs) - 1) }

// CopyName and CopyPath put the name of the tab in front, or the whole path
// it was opened from, on the clipboard: a path is read elsewhere far more
// often than it is retyped.
func (a *App) CopyName() { a.copyPath(false) }
func (a *App) CopyPath() { a.copyPath(true) }

// copyPath puts the name of the tab in front, or with full the whole path it
// was opened from, on the clipboard.
func (a *App) copyPath(full bool) {
	t := a.current()
	if t == nil || t.path == "" {
		return
	}
	path := t.path
	if !full {
		path = filepath.Base(path)
	}
	mygo.Clipboard.WriteText(path)
}

// SaveAllFiles writes every tab that has changes, asking where a tab with no
// file yet goes, and stopping there if the user changes their mind: the tabs
// are written in the order the row shows them.
func (a *App) SaveAllFiles() {
	for i, t := range a.tabs {
		if !t.modified() {
			continue
		}
		if t.path == "" {
			a.SelectTab(i)
			a.SaveFileAs()
			if t.path == "" {
				return
			}
			continue
		}
		if !a.save(t, t.path) {
			return
		}
	}
	a.refresh()
}

// SelectTab brings the tab at index to the front.
func (a *App) SelectTab(index int) {
	if index >= 0 && index < len(a.tabs) {
		a.active = index
		a.refresh()
	}
}

// NextTab and PreviousTab walk the tabs, wrapping around.
func (a *App) NextTab()     { a.stepTab(1) }
func (a *App) PreviousTab() { a.stepTab(-1) }

func (a *App) stepTab(delta int) {
	if len(a.tabs) == 0 {
		return
	}
	a.active = (a.active + delta + len(a.tabs)) % len(a.tabs)
	a.refresh()
}

// current is the tab in front, nil when there is none.
func (a *App) current() *tab {
	if a.active < 0 || a.active >= len(a.tabs) {
		return nil
	}
	return a.tabs[a.active]
}

// samePath tells whether two paths name the same file, as a file opened
// twice through different spellings of its directory still is one tab.
func samePath(a, b string) bool {
	pa, errA := filepath.Abs(a)
	pb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return a == b
	}
	return pa == pb
}

// noteRecent tells the system the file was opened, so that it is in the Open
// Recent menu, the Dock menu and the jump list. A tab in a test has no
// window and nothing to record with, and a system that will not take the
// path is no reason to fail an open: the file is in the window either way.
func (a *App) noteRecent(path string) {
	if a.win == nil {
		return
	}
	if err := mygo.App.AddRecentDocument(path); err != nil {
		log.Print(err.Error())
	}
}
