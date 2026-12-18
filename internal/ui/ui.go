// Package ui draws the window: the menu bar, the toolbar, the tabs, the
// editor in front and the status bar under it. It is pure drawing — what a
// click means goes back to internal/app through Actions — so the window is a
// function of the state the app hands over on every frame.
package ui

import (
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/codeeditor"

	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/languages"
)

// Tab is one file the window shows.
type Tab struct {
	// Key names the tab across frames, so its place keeps its identity as
	// other tabs open and close around it.
	Key string
	// Title names the tab: the file's name, or Untitled.
	Title string
	// Path is the file the tab edits, "" until it is saved.
	Path string
	// Modified tells whether the text differs from the file.
	Modified bool
	// Doc and View are the editor's text and its painting state, kept across
	// frames by the app.
	Doc     *text.Editor
	View    *codeeditor.Editor
	Surface *EditorSurface
	// ReadOnly marks a text too large to edit: the editor paints it plainly.
	ReadOnly bool
	// Editor options, from the settings and the tab's own state.
	Wrap           bool
	LineNumbers    bool
	ShowWhitespace bool
	FontFamily     string
	FontSize       float32
	TabSize        int
	// Language is the scheme the tab is read with, as the bar names it, ""
	// for plain text.
	Language string
	// Unlit marks such a text: the scheme is not coloring it, and the bar
	// says so rather than leaving the name to be read as a scheme at work.
	Unlit bool
	// Encoding is how the file spells its characters, as the bar names it.
	Encoding string
	// Ending is the line ending saving writes, CR+LF or LF.
	Ending string
	// Zoom is how large the text of this tab is drawn, in percent of the
	// settings: 100 is that size itself.
	Zoom int
	// Loading tells whether the text is still being read.
	Loading bool
	// Stats is the count of a text too big for the bar to walk, made in the
	// background; nil until it arrives, and for texts small enough to count
	// as the bar draws.
	Stats        *TextStats
	StatsVersion uint64
	// Find is the tab's find, replace and go-to-line bars, nil when it has
	// none.
	Find *FindState
}

// SplitterState is the divider's state, named here so the app can keep one
// without importing the framework's ui package itself.
type SplitterState = ui.SplitterState

// Side is the file tree beside the editor: the folder it shows, the rows it
// shows of it, and the divider that gives it its width.
type Side struct {
	Title string
	Rows  []TreeRow
	Split *ui.SplitterState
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

// SettingKind says how a line of the settings page is chosen.
type SettingKind uint8

const (
	SettingNumber SettingKind = iota
	SettingChoice
	SettingSwitch
)

// SettingRow is one line of the settings page as the app built it: what it
// binds to in settings.json, how it is named, and what it offers.
type SettingRow struct {
	// Name is the field as settings.json spells it.
	Name             string
	Invalid, Loading bool
	Hint             string
	// Label names the line to the user.
	Label string
	// Group is the heading above the line, "" for none.
	Group string
	Kind  SettingKind
	// Bool and Text point at the settings field a switch or a choice writes
	// through: the app owns the field, the page writes it directly.
	Bool *bool
	Text *string
	// Options are the values a choice takes, and OptionLabels what each is
	// called: both align by index.
	Options      []string
	OptionLabels []string
}

type SaveChoice struct {
	Title, Path string
	Save        bool
}

// Dialog is a question over the window, answered by one of its buttons.
type Dialog struct {
	Title         string
	Message       string
	Buttons       []DialogButton
	Choices       []SaveChoice
	CanKeepDrafts bool
}

// DialogButton is one answer of a Dialog.
type DialogButton struct {
	Label   string
	Primary bool
	Danger  bool
}

// State is what the window shows, as the app has it: the view reads it
// afresh every frame.
type State struct {
	Enabled func(string) bool
	Tabs    []Tab
	Active  int
	// Message is the line the app has to say, "" for none.
	Message      string
	MessageError bool
	Confirmation string
	// Encodings are the encodings the bar offers.
	Encodings []string
	// Theme is "light", "dark", or "" for the system's appearance, and Dark
	// says whether the system's appearance is dark.
	Theme string
	Dark  bool
	// Checked reports whether a menu item carries a check mark.
	Checked func(string) bool
	// ActiveLanguage and ActiveEncoding are the choices of the tab in front,
	// as the menus and the status bar mark them.
	ActiveLanguage string
	ActiveEncoding string
	// SettingsOpen says whether the settings page is shown.
	SettingsOpen  *bool
	SettingsRows  []SettingRow
	SettingsQuery *string
	PreviewSize   float32
	SettingsFile  string
	// Side is the file tree beside the editor, nil when the window has none.
	Side *Side
	// Dialog is the question in front, nil when there is none, and DialogOpen
	// is whether it is still open.
	Dialog     *Dialog
	DialogOpen *bool
	// PaletteOpen is whether the command palette is in front; PaletteQuery is
	// the text in its query field, bound by the drawing side.
	PaletteOpen     *bool
	PaletteQuery    *string
	PaletteItems    []PaletteItem
	PaletteSelected int
	PaletteEmpty    string
	PaletteHint     string
	// FocusToken changes when the editor should take the keyboard, as a tab
	// comes to the front.
	FocusToken int
	// FindHistory and ReplaceHistory are the recent queries and replacements the
	// find dialog offers, newest first.
	FindHistory    []string
	ReplaceHistory []string
	// Version is the application's version, as the About dialog names it.
	Version string
}

// Actions is what the window does; internal/app implements it, and the menu
// calls the same dispatcher, so an id means one thing wherever it is pressed.
type Actions interface {
	// Do runs the action of id, as the menu does.
	Do(id string)
	CloseTab(index int)
	SelectTab(index int)
	// MoveTab moves the tab at from to the place of the tab at to.
	MoveTab(from, to int)
}

// Model is the view state kept across frames: which menu is open and whether
// the editor should take the keyboard.
type Model struct {
	treeList       ui.ListState
	menuOpen       []bool
	menuRects      []gfx.Rect
	menuWasOpen    bool
	lastFocusToken int
	hasFocusToken  bool
	focusPending   bool
	palette        codePalette
	statusOpen     [statusChoiceCount]bool
	tabMenuOpen    bool
	tabFront       string
	tabViewport    float32
	tabIndex       int
}

// Draw declares the whole window for one frame.
func (m *Model) Draw(s State, acts Actions) {
	if len(m.menuOpen) != len(action.Groups) {
		m.menuOpen = make([]bool, len(action.Groups))
		m.menuRects = make([]gfx.Rect, len(action.Groups))
	}
	m.palette = paletteFor(s.Dark)
	t := *ui.PageTheme()
	m.shortcuts(s, acts)
	ui.Column().Fill().Background(t.Background).Children(func() {
		menuBar(m, s, acts)
		if anyMenuOpen(m) {
			m.menuWasOpen = true
		} else {
			if m.menuWasOpen {
				m.focusPending = true
			}
			m.menuWasOpen = false
		}
		toolbar(s, acts)
		if len(s.Tabs) > 1 {
			tabStrip(m, s, acts)
		} else {
			m.tabFront = ""
			m.tabMenuOpen = false
		}
		if tab, ok := activeTab(s); ok && tab.Find != nil && tab.Find.Open && !tab.Find.Advanced {
			findBar(tab, s, acts)
		}
		body := func() {
			tab, ok := activeTab(s)
			if !ok {
				emptyHint(acts)
				return
			}
			if tab.Loading {
				ui.Row().Grow(1).FillWidth().Center().Children(func() {
					ui.Text(i18n.T("loadingFile")).Color(t.MutedForeground)
				})
				return
			}
			if tab.Find != nil && tab.Find.GotoOpen {
				gotoBar(tab.Find, acts)
			}
			editorView(m, s, tab, acts)
		}
		if s.Side != nil && s.Side.Split != nil {
			ui.Row().FillWidth().Grow(1).Children(func() {
				sidePaneView(m, s, acts)
				ui.Splitter(s.Side.Split).Mins(120, 200).Label(i18n.T("toggleSide"))
				ui.Column().Grow(1).FillHeight().Children(func() { body() })
			})
		} else {
			body()
		}
		if tab, ok := activeTab(s); ok && !tab.Loading {
			statusBar(m, s, tab, acts)
		}
		if tab, ok := activeTab(s); ok && tab.Find != nil && tab.Find.Open && tab.Find.Advanced {
			findDialog(tab, s, acts)
		}
		if s.SettingsOpen != nil {
			settingsPage(s, acts)
		}
		if s.Dialog != nil && s.DialogOpen != nil {
			dialogModal(s, acts)
		}
		if s.PaletteOpen != nil && *s.PaletteOpen {
			paletteModal(s, acts)
		}
	})
}

// anyMenuOpen reports whether one of the menu bar's menus is open.
func anyMenuOpen(m *Model) bool {
	for _, open := range m.menuOpen {
		if open {
			return true
		}
	}
	return false
}

func activeTab(s State) (Tab, bool) {
	if s.Active < 0 || s.Active >= len(s.Tabs) {
		return Tab{}, false
	}
	return s.Tabs[s.Active], true
}

func enabled(s State, id string) bool {
	return s.Enabled == nil || s.Enabled(id)
}

// shortcuts declares every chord of the action catalog next to where it
// acts: the catalog is the one place that says which key a command answers.
func (m *Model) shortcuts(s State, acts Actions) {
	if s.Dialog != nil && s.DialogOpen != nil && *s.DialogOpen {
		return
	}
	if s.SettingsOpen != nil && *s.SettingsOpen {
		return
	}
	tab, ok := activeTab(s)
	advanced := ok && tab.Find != nil && tab.Find.Open && tab.Find.Advanced
	for _, act := range action.All {
		if advanced && !findDialogShortcut(act.ID) {
			continue
		}
		mods, key, ok := chord(act.Key)
		if !ok {
			continue
		}
		if ui.Shortcut(mods, key) && enabled(s, act.ID) {
			acts.Do(act.ID)
		}
	}
}

// findDialogShortcut reports whether an action's chord still belongs to the
// window while the find dialog is in front: the search chords the dialog
// answers, and none of the editor or window commands behind it.
func findDialogShortcut(id string) bool {
	switch id {
	case "find", "replace", "findNext", "findPrevious", "replaceNext", "saveFindText", "findNextSelection", "findPreviousSelection":
		return true
	}
	return false
}

// chord reads the catalog's key notation ("CmdOrCtrl+Shift+P") as the
// modifiers and key Viva's Shortcut takes.
func chord(text string) (gfx.Modifiers, string, bool) {
	if text == "" {
		return 0, "", false
	}
	parts := strings.Split(text, "+")
	mods := gfx.Modifiers(0)
	for _, p := range parts[:len(parts)-1] {
		switch p {
		case "CmdOrCtrl":
			mods |= ui.Primary
		case "Ctrl":
			mods |= ui.Ctrl
		case "Shift":
			mods |= ui.Shift
		case "Alt":
			mods |= ui.Alt
		}
	}
	key := parts[len(parts)-1]
	switch key {
	case "PageDown":
		key = "page_down"
	case "PageUp":
		key = "page_up"
	default:
		key = strings.ToLower(key)
	}
	return mods, key, true
}

// displayChord is the catalog's chord as the window words it, for a tooltip.
func displayChord(text string) string {
	if text == "" {
		return ""
	}
	mods, key, ok := chord(text)
	if !ok {
		return text
	}
	var parts []string
	if mods&(ui.Primary|ui.Ctrl) != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	switch {
	case key == "page_down":
		key = "PageDown"
	case key == "page_up":
		key = "PageUp"
	case key == "tab":
		key = "Tab"
	case len(key) <= 3 && key[0] == 'f':
		key = strings.ToUpper(key)
	}
	parts = append(parts, key)
	return strings.Join(parts, "+")
}

// highlight colors one line for the code editor, as the view paints it.
func (m *Model) highlight(language, line string, dst []components.CodeEditorRun) []components.CodeEditorRun {
	spans := languages.Highlight(language, line)
	for _, sp := range spans {
		c := m.palette.color(sp.Kind)
		if c == (gfx.Color{}) {
			continue
		}
		dst = append(dst, components.CodeEditorRun{
			Start: sp.Start, End: sp.End, Color: c, Italic: sp.Kind == languages.Comment,
		})
	}
	return dst
}
