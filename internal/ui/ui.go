// Package ui draws the window: the tabs, the editor of the tab in front,
// and the status bar under them. It is pure drawing — what a click means
// goes back to internal/app through Actions — so the tests run the whole
// window without one.
package ui

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/i18n"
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
	// Encoding is how the file spells its characters, as the bar names it.
	Encoding string
	// Ending is the line ending saving writes, CR+LF or LF, as the bar
	// names it: the app decides it, the bar only shows it.
	Ending string
	// Language is the scheme the tab is read with, as the bar names it, ""
	// for plain text. The app names it even when the editor is given none,
	// as a text with a line too long to color still is a Go file.
	Language string
	// Unlit marks such a text: the scheme is not coloring it, and the bar
	// says so rather than leaving the name to be read as a scheme at work.
	Unlit bool
	// Zoom is how large the text of this tab is drawn, in percent of the size
	// of the settings: 100 is that size itself.
	Zoom int
	// Loading tells whether the text is still being read: the counts wait
	// for it rather than claiming an empty file.
	Loading bool
	// Stats is the count of a text too big for the bar to walk, made in the
	// background; nil until it arrives, and for texts small enough to count
	// as the bar draws.
	Stats *TextStats
}

// Side is the file tree beside the editor: the folder it shows and the rows
// it shows of it. The app owns what is open; the view only draws it.
type Side struct {
	// Title names the folder at the top, "" when there is none yet.
	Title string
	// Rows are the rows in view, folders before what they hold.
	Rows []TreeRow
	// Width is the pane's width, which the divider keeps as it is dragged.
	Width *float32
}

// TreeRow is one row of the file tree.
type TreeRow struct {
	Path  string
	Name  string
	Depth int
	Dir   bool
	Open  bool
	// Active marks the file the tab in front edits.
	Active bool
}

// State is what the window shows, as the app has it: the view reads it
// afresh every frame.
type State struct {
	Enabled func(string) bool
	Tabs    []Tab
	Active  int
	// Message is the line the app has to say, "" for none.
	Message string
	// Encodings are the encodings the bar offers to write the file with:
	// the list is the app's, so the bar does not carry a second one.
	Encodings []string
	// Theme is "light", "dark", or "" for the system's appearance.
	Theme string
	// Side is the file tree beside the editor, nil when the window has none.
	Side *Side
	// Settings is the settings page over the window, nil when it is closed.
	Settings *SettingsPage
	// Palette is the command palette over the window, nil when it is closed.
	Palette *CommandPalette
}

// Actions is what the tabs do; internal/app implements it, and the menu
// calls the same dispatcher, so an id means one thing wherever it is
// pressed.
type Actions interface {
	// Do runs the action of id, as the menu does.
	Do(id string)
	CloseTab(index int)
	SelectTab(index int)
	// MoveTab moves the tab at from to the place of the tab at to, as a drag
	// of one tab onto another does.
	MoveTab(from, to int)
}

// View draws the window. state is read on every frame rather than taken
// once: the tabs, the caret and the message change as the user works.
func View(state func() State, acts Actions) func(c *ui.Context) {
	// The strip brings the tab in front into view as it changes, and only
	// then: doing it every frame would pull the row back from a scroll of
	// the user's own.
	lastActive := -1
	bar := &barMenus{}
	return func(c *ui.Context) {
		s := state()
		t := fluentTheme(s.Theme, c.Theme().Dark)
		c.SetTheme(t)
		ui.Column(c).Fill().Background(t.Background).Children(func() {
			toolbar(c, acts, s.Enabled)
			tabStrip(c, s, acts, s.Active != lastActive)
			lastActive = s.Active
			shown := s.Active >= 0 && s.Active < len(s.Tabs)
			// The text and the tree beside it; the bar under both, as wide as
			// the window, so what it says reads as one line.
			body := func() {
				if !shown {
					emptyHint(c, acts)
					return
				}
				if s.Tabs[s.Active].Loading {
					ui.Box(c).Grow(1).FillWidth().Center().Children(func() { ui.Text(c, i18n.T("loadingFile")).TextColor(t.TextMuted) })
					return
				}
				editor.View(c, s.Tabs[s.Active].Editor).Grow(1).FillWidth()
			}
			if s.Side != nil {
				ui.Split(c, s.Side.Width, func() { fileTree(c, s, acts) }, body).Grow(1).FillWidth()
			} else {
				body()
			}
			if shown && !s.Tabs[s.Active].Loading {
				statusBar(c, s, s.Tabs[s.Active], bar, acts)
			}
		})
		if s.Settings != nil {
			// The page is drawn last and over everything: it is a place to
			// change what the window shows, which the window goes on showing
			// under it as it changes.
			settingsPage(c, *s.Settings, acts)
		}
		if s.Palette != nil {
			// The palette comes over the page as over the window: a command
			// it runs may well be one that opens a page.
			commandPalette(c, *s.Palette, acts)
		}
	}
}
