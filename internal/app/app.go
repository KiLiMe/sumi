// Package app is the editor's state and what its actions do: the tabs, the
// settings, the menu, and the file work behind them. internal/ui draws what
// this package holds; the OS is reached through internal/sys only.
package app

import (
	"log"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	_ "sumi/locales" // makes the languages of the catalogs the app's

	"sumi/internal/codec"
	"sumi/internal/draft"
	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// App is the window's state, kept across frames.
type App struct {
	win          *mygo.Window
	windowDoc    string
	windowEdited bool
	history      map[string]bool
	menuPending  bool
	settings     store.Settings
	tabs         []*tab
	active       int
	// message is what the window says, "" for nothing.
	message string
	// side is the file tree beside the editor.
	side           sidePane
	settingsWindow *mygo.Window
	// pending are the files waiting to be read and reading says one is on its
	// way: a batch of large files costs one text in memory at a time, not all
	// of them (see later).
	pending []pendingRead
	reading bool
	// sideWidthDirty says the divider was dragged since the settings were
	// written: the width is kept in memory frame by frame and written once, on
	// the way out, rather than on every pixel of the drag.
	sideWidthDirty bool
	// drafts is the index of the recovery copies of unsaved text, and
	// draftsTimer the one timer that looks at that text again between frames.
	drafts      draft.Index
	draftsTimer *time.Timer
	// autoSaveTimer is the timer of the periodic save, nil while it is off.
	autoSaveTimer *time.Timer
	// palette is the command palette over the window: closed, its items are
	// empty.
	palette      paletteState
	search       uiw.SearchPanel
	searchWindow *mygo.Window
	// dialog asks the window's questions: mygo's own when nil, and a function
	// the tests answer with, since a test cannot click a real dialog.
	dialog func(mygo.MessageOptions) (mygo.MessageResult, error)
}

// Run starts the editor and blocks until its window closes.
func Run() {
	// GTK reads this during initialization. Preserve explicit desktop preferences.
	if _, set := os.LookupEnv("GTK_USE_PORTAL"); runtime.GOOS == "linux" && !set {
		os.Setenv("GTK_USE_PORTAL", "1")
	}
	// A portable copy keeps mygo's own files beside the settings, so that the
	// folder a person unzipped carries its language and window state too.
	if dir := sys.PortableConfigDir(); dir != "" {
		mygo.App.SetPath(mygo.PathUserData, dir)
	}
	// One window per user. A second launch hands its files to the first and
	// leaves (ADR-016): the hands of a user who double-clicks a file expect
	// the window they already have to come forward, not a second one.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := newApp()
	a.loadSettings()
	mygo.App.WhenReady(a.start)
	if err := mygo.App.Run(); err != nil {
		log.Print(fault.Line(fault.WindowStart, err.Error()))
	}
}

// start makes the window, hands mygo the callbacks that keep it in step with
// the tabs, and puts the last session's tabs in it. mygo calls it once the
// toolkit is ready to make a window.
func (a *App) start() {
	if a.settings.Language != "" {
		mygo.App.SetLocale(a.settings.Language)
	}
	a.installMenu()
	mygo.App.OnOpenFile(func(path string) { a.open(path) })
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:     i18n.T("appName"),
		Width:     1100,
		Height:    760,
		MinWidth:  520,
		MinHeight: 320,
		// Opens where the user left it last time.
		StateKey: "main",
		Content:  ui.View(uiw.View(a.state, a)),
	})
	a.win.OnFileDrop(func(e *mygo.FileDropEvent) {
		for _, path := range e.Paths {
			a.open(path)
		}
	})
	// A file another program wrote while the window was in the background is
	// looked at again when it comes back to the front, which is when the user
	// can answer about it.
	a.win.OnFocus(a.CheckDisk)
	// The tabs of the last window come back, and the session is written again
	// on the way out (see lastsession.go).
	a.win.OnClose(a.onClose)
	// The files of a second launch are opened by OnOpenFile, which mygo calls
	// with them too; this is the window coming forward to say so.
	mygo.App.OnSecondInstance(func([]string, string) {
		a.win.Restore()
		a.win.Focus()
	})
	if !a.openArgs() && !a.restoreLastSession() {
		a.NewFile()
	}
	// The text the last window did not save comes back after the tabs it
	// belongs to (ADR-024).
	a.loadDrafts()
	a.restoreDrafts()
	a.armAutoSave()
}

// openArgs opens the files the program was started with — one tab each, the
// last of them in front — and says whether there were any. A start with none
// comes back to the last session instead, and a start whose arguments are
// there but open nothing stays an empty window rather than making an untitled
// tab the user did not ask for.
func (a *App) openArgs() bool {
	args := os.Args[1:]
	for _, path := range args {
		a.open(path)
	}
	return len(args) > 0
}

// state is what the view draws this frame.
func (a *App) state() uiw.State {
	a.syncHistory()
	var target *editor.State
	if t := a.current(); t != nil && !t.loading {
		target = t.st
	}
	a.search.Follow(target)
	a.trackSideWidth()
	a.trackDrafts()
	// The bar counts what it can as it draws; a text too big for that is
	// counted here, a moment after it holds still.
	a.countStats()
	tabs := make([]uiw.Tab, len(a.tabs))
	for i, t := range a.tabs {
		tabs[i] = uiw.Tab{
			Title:    t.title,
			Path:     t.path,
			Modified: t.modified(),
			Editor:   t.st,
			Encoding: string(t.enc),
			Ending:   t.ending,
			Language: t.lang,
			Unlit:    t.unlit,
			Zoom:     t.zoomOf(),
			Loading:  t.loading,
			Stats:    t.stats,
		}
	}
	if len(tabs) > 1 {
		distinguishTabs(tabs)
	}
	a.syncWindowTitle(tabs)
	return uiw.State{
		Tabs:      tabs,
		Enabled:   a.enabled,
		Active:    a.active,
		Message:   a.message,
		Theme:     a.settings.Theme,
		Encodings: encodingNames,
		Side:      a.sideState(),
		Palette:   a.palettePage(),
	}
}

// say shows line in the status bar until the next message, and logs it:
// a line that went by too fast, or that a crash took away, is still there
// to read afterwards.
func (a *App) say(line string) {
	log.Print(line)
	a.message = line
	a.redraw()
}

// redraw asks the window for a frame.
func (a *App) redraw() {
	if a.win == nil {
		return
	}
	a.win.Invalidate()
}

// Close closes the window, as the Quit item and the window's own close button
// do: both go through onClose, which asks about unsaved work.
func (a *App) Close() {
	if a.win != nil {
		a.win.Close()
	}
}

// refresh draws the window again and puts the marks of the menu right: the
// scheme of the tab in front and the settings are what the marks say, so
// they follow any change of either.
func (a *App) refresh() {
	a.redraw()
	if a.win == nil || a.menuPending {
		return
	}
	// GTK still holds the old menu bar while drawing sibling widgets.
	// Replace it once the current draw has returned to the event loop.
	a.menuPending = true
	a.win.Update(func() {
		a.menuPending = false
		a.installMenu()
	})
}

// newTab makes a tab of a text, with the options of the settings.
func (a *App) newTab(path, title string, doc codec.Decoded) *tab {
	if doc.Encoding == "" {
		// A text with no file behind it is written as UTF-8.
		doc.Encoding = codec.UTF8
	}
	buf := editor.NewBuffer(doc.Text)
	// The ending the file is written with: the one it was read with, so that
	// saving a file does not change how it spells its line breaks.
	ending := buf.LineEnding()
	if path == "" && runtime.GOOS == "windows" {
		// A new file on Windows is written the way Notepad writes it, and
		// the bar says so before the first save.
		ending = "\r\n"
	}
	t := &tab{path: path, title: title, buf: buf, st: &editor.State{Buffer: buf}, enc: doc.Encoding, ending: ending, savedEnding: ending}
	// The scheme, and what a line too long to draw in colors makes of it, come
	// with the text rather than from the opening: a tab made from a read file
	// and one filled in the background are read alike.
	a.longLine(t, doc.Text)
	a.search.Bind(t.st, a.redrawSearch, a.closeSearch)
	a.apply(t)
	return t
}

// The window identifies the document even when the tab strip is hidden.
func (a *App) syncWindowTitle(tabs []uiw.Tab) {
	if a.win == nil {
		return
	}
	var name string
	var edited bool
	if a.current() != nil {
		name, edited = tabs[a.active].Title, tabs[a.active].Modified
	}
	if name != a.windowDoc {
		title := i18n.T("appName")
		if name != "" {
			title = name + " — " + title
		}
		a.win.SetTitle(title)
		a.windowDoc = name
	}
	if edited != a.windowEdited {
		a.win.SetDocumentEdited(edited)
		a.windowEdited = edited
	}
}
