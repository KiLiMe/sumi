// Package app is the editor's state and what its actions do: the tabs, the
// settings, the menu, and the file work behind them. internal/ui draws what
// this package holds; the OS is reached through internal/sys only.
package app

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	_ "wtedit/locales" // makes the languages of the catalogs the app's

	"wtedit/internal/fault"
	"wtedit/internal/i18n"
	"wtedit/internal/store"
	uiw "wtedit/internal/ui"
)

// App is the window's state, kept across frames.
type App struct {
	win      *mygo.Window
	settings store.Settings
	tabs     []*tab
	active   int
	// message is what the window says, "" for nothing.
	message string
}

// Run starts the editor and blocks until its window closes.
func Run() {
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
			Content:  ui.View(uiw.View(a.state, a)),
		})
		a.win.OnFileDrop(func(e *mygo.FileDropEvent) {
			for _, path := range e.Paths {
				a.open(path)
			}
		})
		if len(os.Args) > 1 {
			a.open(os.Args[1])
			return
		}
		a.NewFile()
	})
	if err := mygo.App.Run(); err != nil {
		log.Print(fault.Line(fault.WindowStart, err.Error()))
	}
}

// state is what the view draws this frame.
func (a *App) state() uiw.State {
	tabs := make([]uiw.Tab, len(a.tabs))
	for i, t := range a.tabs {
		tabs[i] = uiw.Tab{Title: t.title, Path: t.path, Modified: t.buf.Modified(), Editor: t.st}
	}
	return uiw.State{Tabs: tabs, Active: a.active, Message: a.message, Theme: a.settings.Theme}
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

// newTab makes a tab of text, with the options of the settings.
func (a *App) newTab(path, title, text string) *tab {
	buf := editor.NewBuffer(text)
	if path != "" {
		buf.SetLanguage(editor.LanguageForText(path, text))
	}
	t := &tab{path: path, title: title, buf: buf, st: &editor.State{Buffer: buf}}
	a.apply(t)
	return t
}
