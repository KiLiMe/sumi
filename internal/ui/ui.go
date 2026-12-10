// Package ui draws the window: the tabs, the editor of the tab in front,
// and the status bar under them. It is pure drawing — what a click means
// goes back to internal/app through Actions — so the tests run the whole
// window without one.
//
// The view is made once, as MyGo 1.0's retained engine draws: what changes
// afterwards is bound to the signals of Model, which the app sets.
package ui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Tab is one file the window shows.
type Tab struct {
	// ID is the tab's place in the row, and names it while it stays.
	ID int
	// Title names the tab: the file's name, or Untitled.
	Title string
	// Path is the file the tab edits, "" until it is saved.
	Path string
	// Editor is the editor's state, kept for as long as the tab is open.
	Editor *editor.State
	// Encoding is how the file spells its characters, as the bar names it.
	Encoding string
	// Ending is the line ending saving writes, CR+LF or LF, as the bar
	// names it: the app decides it, the bar only shows it.
	Ending string
	// Language names the scheme the editor reads the text with, "" for
	// plain text.
	Language string
	// Loading tells whether the text is still being read: the counts wait
	// for it rather than claiming an empty file.
	Loading bool
	// Wrap tells whether the editor wraps its lines, which the bar says.
	Wrap bool
	// Stats is the count of a text too big for the bar to walk, made in the
	// background; nil until it arrives, and for texts small enough to count
	// as the bar draws.
	Stats *TextStats
	// Modified reports whether the text or the way it is written differs
	// from the file, read as the bar and the tab draw: reading it follows
	// the editor's changes.
	Modified func() bool
	// Touch hears of an edit, for the work the app does of a text too big
	// for the bar to count as it draws.
	Touch func()
}

// Side is the file tree beside the editor: the folder it shows and the rows
// it shows of it. The app owns what is open; the view only draws it.
type Side struct {
	// Title names the folder at the top, "" when there is none yet.
	Title *ui.Signal[string]
	// Roots are the rows at the top of the tree.
	Roots *ui.Signal[[]TreeRow]
	// Children are the rows of a folder, nil for a file and an empty slice
	// for a folder whose listing is still coming.
	Children func(TreeRow) []TreeRow
	// Expanded holds the paths of the folders the tree shows open.
	Expanded *ui.Set[string]
	// Width is the pane's width, which the divider keeps as it is dragged.
	Width *ui.Signal[float32]
	// Read is called with a folder's path as the tree opens it, before its
	// rows are asked for.
	Read func(path string)
}

// NewSide returns a file tree with no folder at its top, as wide as width.
func NewSide(width float32) *Side {
	return &Side{
		// The rows are set again as a folder is read or the file in front
		// changes, which the tree must hear even when they look the same to
		// a comparison: the folders opened are the tree's, not the signal's.
		Roots:    ui.NewSignalFunc([]TreeRow(nil), nil),
		Title:    ui.NewSignal(""),
		Expanded: ui.NewSet[string](),
		Width:    ui.NewSignal(width),
	}
}

// TreeRow is one row of the file tree.
type TreeRow struct {
	Path   string
	Name   string
	Dir    bool
	Active bool
}

// Model is what the window shows, as the app has it: each part a signal,
// set as that part changes.
type Model struct {
	// Tabs are the tabs of the row, in order.
	Tabs *ui.Signal[[]Tab]
	// Active is the index of the tab in front, -1 for none.
	Active *ui.Signal[int]
	// Message is the line the app has to say, "" for none.
	Message *ui.Signal[string]
	// Zoom is the size of the text as a percentage of the normal one.
	Zoom *ui.Signal[int]
	// Encodings are the encodings the bar offers to write the file with:
	// the list is the app's, so the bar does not carry a second one.
	Encodings *ui.Signal[[]string]
	// Theme is "light", "dark", or "" for the system's appearance.
	Theme *ui.Signal[string]
	// Side is the file tree beside the editor, nil when the window has none.
	Side *ui.Signal[*Side]
	// Settings is the settings page over the window, nil when it is closed.
	Settings *ui.Signal[*SettingsPage]
	// Palette is the command palette over the window, nil when it is closed.
	Palette *ui.Signal[*CommandPalette]
}

// NewModel returns the state of a window with no tab and no page over it.
func NewModel() *Model {
	return &Model{
		Tabs:      ui.NewSignalFunc([]Tab(nil), sameTabs),
		Active:    ui.NewSignal(-1),
		Message:   ui.NewSignal(""),
		Zoom:      ui.NewSignal(100),
		Encodings: ui.NewSignalFunc([]string(nil), slices.Equal),
		Theme:     ui.NewSignal(""),
		Side:      ui.NewSignal[*Side](nil),
		Settings:  ui.NewSignal[*SettingsPage](nil),
		Palette:   ui.NewSignal[*CommandPalette](nil),
	}
}

// sameTabs tells whether two slices of tabs show the same thing, so that a
// signal set with the tabs as they were wakes nothing.
func sameTabs(a, b []Tab) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x.ID != y.ID || x.Title != y.Title || x.Path != y.Path || x.Editor != y.Editor ||
			x.Encoding != y.Encoding || x.Ending != y.Ending || x.Language != y.Language || x.Loading != y.Loading ||
			x.Wrap != y.Wrap || x.Stats != y.Stats {
			return false
		}
		if (x.Touch == nil) != (y.Touch == nil) {
			return false
		}
	}
	return true
}

// Actions is what the tabs do; internal/app implements it, and the menu
// calls the same dispatcher, so an id means one thing wherever it is
// pressed.
type Actions interface {
	// Do runs the action of id, as the menu does.
	Do(id string)
	CloseTab(index int)
	SelectTab(index int)
}

// current returns the tab in front, nil when there is none, following the
// tabs and the one in front: a binding reading it runs again as either
// changes.
func current(m *Model) *Tab {
	tabs := m.Tabs.Get()
	i := m.Active.Get()
	if i < 0 || i >= len(tabs) {
		return nil
	}
	return &tabs[i]
}

// currentPeek is current without following the tabs: for the odd read, as a
// list built as it opens, which should not be made again under the pointer.
func currentPeek(m *Model) *Tab {
	tabs := m.Tabs.Peek()
	i := m.Active.Peek()
	if i < 0 || i >= len(tabs) {
		return nil
	}
	return &tabs[i]
}

// currentEditor returns the editor of the tab in front, nil when there is
// none: a memo of it keeps its element while the file stays in front.
func currentEditor(m *Model) *editor.State {
	if t := current(m); t != nil {
		return t.Editor
	}
	return nil
}

// View draws the window. The view runs once, as the retained engine makes
// it: what changes is bound to m's signals and to the editors' own.
func View(m *Model, acts Actions) func() {
	menus := &barMenus{
		language: ui.NewSignal(false),
		encoding: ui.NewSignal(false),
		ending:   ui.NewSignal(false),
		zoom:     ui.NewSignal(false),
	}
	editorOf := ui.NewMemo(func() *editor.State { return currentEditor(m) })
	// The bar's counts are of the text and the selection as they are now:
	// one count, read by the five cells that show it, rather than one walk
	// of the text each.
	caret := ui.NewMemo(func() caretStats {
		t := current(m)
		if t == nil {
			return caretStats{}
		}
		// Reading the version follows the edits: the counts are of the
		// text as it is now, not as it was when the tab was shown.
		t.Editor.Version()
		return caretStatsOf(t.Editor, t.Stats)
	})
	return func() {
		c := ui.Current()
		ui.Effect(func() {
			c.SetTheme(fluentTheme(m.Theme.Get(), c.Theme().Dark))
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			toolbar(acts)
			tabStrip(m, acts)
			body(m, acts, editorOf)
			statusBar(m, acts, menus, caret)
		})
		ui.Show(func() bool { return m.Settings.Get() != nil }, func() {
			ui.Dynamic(func() { settingsPage(*m.Settings.Get(), acts) })
		})
		ui.Show(func() bool { return m.Palette.Get() != nil }, func() {
			ui.Dynamic(func() { commandPalette(*m.Palette.Get(), acts) })
		})
	}
}

// body is the text and the tree beside it, or the hint while no file is
// open.
func body(m *Model, acts Actions, editorOf *ui.Memo[*editor.State]) {
	ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Show(func() bool { return m.Side.Get() != nil }, func() {
			ui.Dynamic(func() {
				side := m.Side.Get()
				ui.Split(side.Width, func() { fileTree(side, acts) }, func() {
					editorArea(m, acts, editorOf)
				}).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		}, func() {
			editorArea(m, acts, editorOf)
		})
	})
}

// editorArea is the editor or the hint, made anew as the tab in front
// changes so that each file's editor is the one it was.
func editorArea(m *Model, acts Actions, editorOf *ui.Memo[*editor.State]) {
	ui.Dynamic(func() {
		if st := editorOf.Get(); st != nil {
			editor.View(st).Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).AutoFocus()
			return
		}
		emptyHint(acts)
	})
}
