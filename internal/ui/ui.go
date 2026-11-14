// Package ui draws the window: the tabs, the editor of the tab in front,
// and the status bar under them. It is pure drawing — what a click means
// goes back to internal/app through Actions — so the tests run the whole
// window without one.
package ui

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Tab is one file the window shows.
type Tab struct {
	// Title names the tab: the file's name, or Untitled.
	Title string
	// Path is the file the tab edits, "" until it is saved.
	Path string
	// Modified tells whether the text differs from the file.
	Modified bool
	// Editor is the editor's state, kept across frames.
	Editor *editor.State
}

// State is what the window shows, as the app has it: the view reads it
// afresh every frame.
type State struct {
	Tabs   []Tab
	Active int
	// Message is the line the app has to say, "" for none.
	Message string
	// Theme is "light", "dark", or "" for the system's appearance.
	Theme string
}

// Actions is what the tabs do; internal/app implements it, and the menu
// calls the same methods.
type Actions interface {
	NewFile()
	OpenFile()
	SaveFile()
	SaveFileAs()
	CloseTab(index int)
	SelectTab(index int)
	ToggleWrap()
}

// View draws the window. state is read on every frame rather than taken
// once: the tabs, the caret and the message change as the user works.
func View(state func() State, acts Actions) func(c *ui.Context) {
	return func(c *ui.Context) {
		s := state()
		switch s.Theme {
		case "light":
			c.SetTheme(ui.LightTheme())
		case "dark":
			c.SetTheme(ui.DarkTheme())
		}
		t := c.Theme()
		ui.Column(c).Fill().Background(t.Background).Children(func() {
			tabStrip(c, s, acts)
			if s.Active < 0 || s.Active >= len(s.Tabs) {
				emptyHint(c, acts)
				return
			}
			tab := s.Tabs[s.Active]
			editor.View(c, tab.Editor).Grow(1).FillWidth()
			statusBar(c, s, tab)
		})
	}
}
