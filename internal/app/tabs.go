package app

import (
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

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
	// lang is the scheme the tab is read with, "" for plain text: what the app
	// last asked the buffer for. A text with a line too long to highlight is
	// held by a buffer with no scheme while it still is a Go file, so the name
	// is kept here rather than read back from the buffer (see longLine).
	lang string
	// unlit marks a text whose longest line is too long to lay out in colors:
	// the editor draws it plainly, and the bar says so beside the scheme.
	unlit bool
	// zoom is how large the text of this tab is drawn, in percent of the size of
	// the settings: 0 and 100 are that size itself. It is the tab's own, so that
	// enlarging one file's text does not enlarge the next one's (ADR-025).
	zoom int
	// draftID names the recovery copy of the unsaved text of this tab, "" while
	// it has none. draftCopy is the version of the text the copy holds,
	// draftSeen the last one looked at, and draftIdleAt/draftFirstAt when the
	// text last changed and when this run of changes began (see trackDrafts).
	draftID      string
	draftCopy    uint64
	draftSeen    uint64
	draftIdleAt  time.Time
	draftFirstAt time.Time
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
	stamp    sys.Stamp
	notified sys.Stamp
	missing  bool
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
	base := i18n.T("untitled")
	used := make(map[string]bool, len(a.tabs))
	for _, t := range a.tabs {
		used[t.title] = true
	}
	name := base
	for n := 2; used[name]; n++ {
		name = base + " " + strconv.Itoa(n)
	}
	a.tabs = append(a.tabs, a.newTab("", name, codec.Decoded{}))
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
// window leaves one tab rather than two. A file too big to be worth opening
// is refused, a binary one is asked about, and one big enough to take a
// moment is read off the thread that draws.
func (a *App) open(path string) {
	info, statErr := os.Stat(path)
	if statErr == nil && info.IsDir() {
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
	if statErr == nil && info.Size() > maxOpenBytes {
		a.say(i18n.F("fileTooLarge", map[string]any{"limit": megabytes(maxOpenBytes)}))
		return
	}
	if !a.binaryWanted(path) {
		return
	}
	if statErr == nil && info.Size() > loadLimit {
		a.openLater(path)
		return
	}
	doc, err := sys.ReadText(path)
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": path}))
		return
	}
	// The last message goes before the file does: the read itself may have
	// something to say, as a text too long a line for the editor has.
	a.message = ""
	a.place(path, doc)
	a.refresh()
}

// place puts a tab of doc in front, in place of the empty untitled tab
// when there is one, and returns it.
func (a *App) place(path string, doc codec.Decoded) *tab {
	t := a.newTab(path, filepath.Base(path), doc)
	if path != "" {
		a.stamp(t)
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
	a.saveAs(t)
}

func (a *App) saveAs(t *tab) bool {
	if t == nil || t.loading {
		return false
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.win,
		Title:       i18n.T("saveFileAs"),
		DefaultPath: t.path,
	})
	if err != nil {
		a.say(err.Error())
		return false
	}
	if path != "" && a.save(t, path) {
		t.path = path
		a.stamp(t)
		t.title = filepath.Base(path)
		if !t.langChosen {
			t.setLanguage(languages.ForText(path, t.buf.String()))
		}
		a.refresh()
		return true
	}
	return false
}

// save writes the text of t to path, and says what went wrong when it
// could not.
func (a *App) save(t *tab, path string) bool {
	// Writing over a file another program changed since this window read it
	// loses that program's work: the user is asked rather than told. A tab
	// saved under another name has no stamp for its new path, and the save
	// dialog has already asked about replacing that file.
	if t.loading || (path == t.path && !a.confirmOverwrite(t)) {
		return false
	}
	a.backUp(path)
	if err := sys.WriteText(path, withEnding(t.buf.String(), t.ending), t.enc); err != nil {
		a.say(i18n.F("saveFailed", map[string]any{"path": path}))
		return false
	}
	t.buf.MarkSaved()
	t.savedEnding = t.ending
	t.encDirty = false
	a.forgetDraft(t)
	// The file is the one this tab wrote: its stamp is the new one, so the
	// window does not take its own writing for another program's.
	if path == t.path {
		a.stamp(t)
	}
	a.message = ""
	a.redraw()
	return true
}

// backupSuffix is the name a save keeps the file it is about to write under,
// when the settings ask for it: one copy, of the version before the save.
const backupSuffix = ".bak"

// backUp copies the file of a save to <path>.bak before the save writes over
// it. A file that is not there has nothing to keep, and a copy that cannot be
// made is said in the log rather than stopping the save: the text is what the
// user asked to write, and the code says what the copy went wrong with (E310).
func (a *App) backUp(path string) {
	if !a.settings.BackupOnSave {
		return
	}
	// A file that is not there has nothing to keep: the first save writes it.
	if st, err := sys.Stat(path); err != nil || !st.Known() {
		return
	}
	if err := sys.CopyFile(path, path+backupSuffix); err != nil {
		log.Print(err.Error())
	}
}

// stamp records what the file of t looks like now, as the window has just read
// or written it: a file whose stamp moves afterwards was written by another
// program, which is what CheckDisk tells apart from this window's own work.
func (a *App) stamp(t *tab) {
	t.stamp, _ = sys.Stat(t.path)
	t.notified = sys.Stamp{}
	t.missing = false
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
	a.forgetDraft(a.tabs[index])
	a.tabs = append(a.tabs[:index], a.tabs[index+1:]...)
	if index < a.active {
		a.active--
	}
	a.clampActive()
	a.refresh()
}

// clampActive keeps the front on a tab that exists: the index it was at while
// there are that many, else the last of what is left.
func (a *App) clampActive() {
	switch {
	case a.active >= len(a.tabs):
		a.active = len(a.tabs) - 1
	case a.active < 0:
		a.active = 0
	}
}

// CloseOtherTabs, CloseTabsLeft, CloseTabsRight and CloseAllTabs close the
// tabs around the one in front, as FeatherPad's tab menu does: the four are
// one thing, which of them goes being the only difference.
func (a *App) CloseOtherTabs() { a.closeWhere(func(i int) bool { return i == a.active }) }
func (a *App) CloseTabsLeft()  { a.closeWhere(func(i int) bool { return i >= a.active }) }
func (a *App) CloseTabsRight() { a.closeWhere(func(i int) bool { return i <= a.active }) }
func (a *App) CloseAllTabs()   { a.closeWhere(func(int) bool { return false }) }

// closeWhere closes every tab keep turns down, asking about each one that
// has changes before it goes, and leaves the front on the tab it was on, or
// on the first of what is left when that one went.
func (a *App) closeWhere(keep func(i int) bool) {
	front := a.current()
	var closing []*tab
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
		closing = append(closing, t)
	}
	for _, t := range closing {
		a.forgetDraft(t)
	}
	a.tabs = kept
	// The front stays where it was; when that tab went, the first of what is
	// left comes to the front.
	a.active = max(slices.Index(kept, front), 0)
	a.refresh()
}

// Saving a background tab must not redirect the save to the active editor.
func (a *App) confirmClose(t *tab) bool {
	if !t.modified() {
		return true
	}
	return a.confirmChanges("closeTab", "closeTabAsk", "saveFile", map[string]any{"name": t.title}, func() bool {
		if t.path == "" {
			return a.saveAs(t)
		}
		return a.save(t, t.path)
	})
}

func (a *App) messageBox(opts mygo.MessageOptions) (mygo.MessageResult, error) {
	if a.dialog != nil {
		return a.dialog(opts)
	}
	return mygo.Dialog.Message(opts)
}

func (a *App) confirmChanges(title, question, saveLabel string, args map[string]any, save func() bool) bool {
	res, err := a.messageBox(mygo.MessageOptions{
		Parent: a.win, Type: mygo.MessageWarning,
		Title: i18n.T(title), Message: i18n.F(question, args),
		Buttons:            []string{i18n.T("discard"), i18n.T("cancel"), i18n.T(saveLabel)},
		DestructiveButtons: []int{0}, CancelButton: 1, DefaultButton: 2,
	})
	return err == nil && (res.Button == 0 || res.Button == 2 && save())
}

// ask asks a yes/no question before the window does something, in the words
// of titleKey and askKey, and tells whether it may: loss says the yes button
// throws work away, which marks it as the destructive choice and leaves the
// cursor on cancel — a window that threw the user's typing away on a stray
// key would be a window no one trusts. A question whose yes costs nothing
// keeps both plain.
func (a *App) ask(kind mygo.MessageType, titleKey, askKey, yesKey string, loss bool, args map[string]any) bool {
	opts := mygo.MessageOptions{
		Parent:        a.win,
		Type:          kind,
		Title:         i18n.T(titleKey),
		Message:       i18n.F(askKey, args),
		Buttons:       []string{i18n.T(yesKey), i18n.T("cancel")},
		DefaultButton: 1,
		CancelButton:  1,
	}
	if loss {
		opts.DestructiveButtons = []int{0}
	}
	res, err := a.messageBox(opts)
	return err == nil && res.Button == 0
}

// FirstTab and LastTab bring the ends of the row to the front.
func (a *App) FirstTab() { a.SelectTab(0) }
func (a *App) LastTab()  { a.SelectTab(len(a.tabs) - 1) }

// CopyName and CopyPath put the name of the tab in front, or the whole path
// it was opened from, on the clipboard: a path is read elsewhere far more
// often than it is retyped.
func (a *App) CopyName() { a.copyOf(filepath.Base) }
func (a *App) CopyPath() { a.copyOf(func(path string) string { return path }) }

// copyOf puts the part of the path of the tab in front that of names — the
// whole path, or the name at its end — on the clipboard. A tab with no file
// has nothing to copy.
func (a *App) copyOf(of func(path string) string) {
	if t := a.current(); t != nil && t.path != "" {
		mygo.Clipboard.WriteText(of(t.path))
	}
}

// SaveAllFiles writes every tab that has changes, asking where a tab with no
// file yet goes, and stopping there if the user changes their mind: the tabs
// are written in the order the row shows them.
func (a *App) SaveAllFiles() { a.saveAll() }

func (a *App) saveAll() bool {
	for i, t := range a.tabs {
		if !t.modified() {
			continue
		}
		if t.path == "" {
			a.SelectTab(i)
			if !a.saveAs(t) {
				return false
			}
			continue
		}
		if !a.save(t, t.path) {
			return false
		}
	}
	a.refresh()
	return true
}

// MoveTab moves the tab at from to the place of the tab at to: a tab dragged
// onto another takes its place, and the tab in front stays the one it was,
// wherever it ends up.
func (a *App) MoveTab(from, to int) {
	if from == to || from < 0 || from >= len(a.tabs) || to < 0 || to >= len(a.tabs) {
		return
	}
	moving := a.tabs[from]
	front := a.current()
	a.tabs = slices.Delete(a.tabs, from, from+1)
	a.tabs = slices.Insert(a.tabs, to, moving)
	a.active = slices.Index(a.tabs, front)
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

// Only duplicate names pay for comparing directory suffixes.
func distinguishTabs(tabs []uiw.Tab) {
	counts := make(map[string]int, len(tabs))
	for _, t := range tabs {
		counts[t.Title]++
	}
	for i, t := range tabs {
		if counts[t.Title] < 2 || t.Path == "" {
			continue
		}
		dir := filepath.Dir(t.Path)
		suffix := filepath.Base(dir)
		for {
			unique := true
			for j, other := range tabs {
				if i == j || other.Path == "" || filepath.Base(other.Path) != t.Title {
					continue
				}
				d := filepath.Dir(other.Path)
				if d == suffix || strings.HasSuffix(d, string(filepath.Separator)+suffix) {
					unique = false
					break
				}
			}
			if unique {
				break
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
			suffix = filepath.Join(filepath.Base(dir), suffix)
		}
		tabs[i].Title = t.Title + " — " + suffix
	}
}
