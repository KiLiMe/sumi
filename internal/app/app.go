// Package app is the editor's state and what its actions do: the tabs, the
// settings, the menu, and the file work behind them. internal/ui draws what
// this package holds; the OS is reached through internal/sys only.
package app

import (
	"log"
	"os"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	_ "sumi/locales" // makes the languages of the catalogs the app's

	"sumi/internal/codec"
	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

// App is the window's state, kept across the window's life.
type App struct {
	win      *mygo.Window
	settings store.Settings
	// view is what the window shows, as the signals the view follows.
	view   *uiw.Model
	tabs   []*tab
	active int
	// message is what the window says, "" for nothing.
	message string
	// side is the file tree beside the editor.
	side sidePane
	// settingsOpen tells whether the settings page is over the window.
	settingsOpen bool
	// palette is the command palette over the window: closed, its items are
	// empty.
	palette      paletteState
	search       *uiw.SearchPanel
	searchWindow *mygo.Window
}

// Run starts the editor and blocks until its window closes.
func Run() {
	// One window per user. A second launch hands its files to the first and
	// leaves (ADR-016): the hands of a user who double-clicks a file expect
	// the window they already have to come forward, not a second one.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := newApp()
	a.loadSettings()
	mygo.App.WhenReady(func() {
		if a.settings.Language != "" {
			mygo.App.SetLocale(a.settings.Language)
		}
		mygo.App.SetMenu(a.menu())
		mygo.App.OnOpenFile(func(path string) { a.open(path) })
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     i18n.T("appName"),
			Width:     1100,
			Height:    760,
			MinWidth:  520,
			MinHeight: 320,
			// Opens where the user left it last time.
			StateKey: "main",
			Content:  ui.View(uiw.View(a.view, a)),
		})
		a.win.OnFileDrop(func(e *mygo.FileDropEvent) {
			for _, path := range e.Paths {
				a.open(path)
			}
		})
		// A file another program wrote while the window was in the
		// background is looked at again when it comes back to the front,
		// which is when the user can answer about it.
		a.win.OnFocus(a.CheckDisk)
		// The tabs of the last window come back, and the session is written
		// again on the way out (see lastsession.go).
		a.win.OnClose(a.onClose)
		// The files of a second launch are opened by OnOpenFile, which mygo
		// calls with them too; this is the window coming forward to say so.
		mygo.App.OnSecondInstance(func([]string, string) {
			a.win.Restore()
			a.win.Focus()
		})
		if len(os.Args) > 1 {
			a.open(os.Args[1])
			return
		}
		if !a.restoreLastSession() {
			a.NewFile()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Print(fault.Line(fault.WindowStart, err.Error()))
	}
}

// publish gives the window what it shows, as the signals the view follows:
// it is called as the state changes, not every frame.
func (a *App) publish() {
	var target *editor.State
	if t := a.current(); t != nil {
		target = t.st
	}
	a.search.Follow(target)
	tabs := make([]uiw.Tab, len(a.tabs))
	for i, t := range a.tabs {
		tabs[i] = uiw.Tab{
			ID: i, Title: t.title, Path: t.path, Editor: t.st,
			Encoding: string(t.enc), Ending: t.ending, Language: t.languageName(), Loading: t.loading,
			Wrap: t.st.SoftWrap, Stats: t.stats,
			Modified: t.modified,
			Touch:    func() { a.maybeCount(t) },
		}
	}
	a.view.Tabs.Set(tabs)
	a.view.Active.Set(a.active)
	a.view.Message.Set(a.message)
	a.view.Zoom.Set(zoomPercent(a.settings.FontSize))
	a.view.Theme.Set(a.settings.Theme)
	a.search.SetTheme(a.settings.Theme)
	a.view.Encodings.Set(encodingNames())
	side := a.sideState()
	a.side.publish()
	a.view.Side.Set(side)
	if a.settingsOpen {
		a.view.Settings.Set(a.settingsPage())
	} else {
		a.view.Settings.Set(nil)
	}
	a.view.Palette.Set(a.palettePage())
}

// say shows line in the status bar until the next message, and logs it:
// a line that went by too fast, or that a crash took away, is still there
// to read afterwards.
func (a *App) say(line string) {
	log.Print(line)
	a.message = line
	a.redraw()
}

// redraw gives the window the state that changed and asks it for a frame.
func (a *App) redraw() {
	a.publish()
	if a.win == nil {
		return
	}
	a.win.Invalidate()
}

// refresh draws the window again and puts the marks of the menu right: the
// scheme of the tab in front and the settings are what the marks say, so
// they follow any change of either.
func (a *App) refresh() {
	a.redraw()
	if a.win != nil {
		mygo.App.SetMenu(a.menu())
	}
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
	if path != "" {
		buf.SetLanguage(languages.ForText(path, doc.Text))
	}
	t := &tab{path: path, title: title, buf: buf, st: &editor.State{Buffer: buf}, enc: doc.Encoding, ending: ending, savedEnding: ending}
	a.search.Bind(t.st)
	a.apply(t)
	return t
}
