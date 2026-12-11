package app

import (
	"log"
	"math"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

func newApp() *App {
	a := &App{settings: store.Default(), view: uiw.NewModel(), search: uiw.NewSearchPanel()}
	a.side.view = uiw.NewSide(sideWidth)
	a.side.view.Children = a.side.children
	a.side.view.Read = a.readSide
	return a
}

// readSide reads a folder as the tree opens it, unless its listing is
// already there.
func (a *App) readSide(path string) {
	if _, read := a.side.dirs[path]; read {
		return
	}
	a.read(path)
}

// loadSettings reads settings.json. A file that cannot be read or is not
// settings is logged and the defaults stand: the editor starts either way,
// and the user fixes the file while it runs.
func (a *App) loadSettings() {
	data, exists, err := sys.ReadSettings()
	if err != nil {
		log.Print(fault.Line(fault.NoSettings, err.Error()))
		return
	}
	if !exists {
		return
	}
	s, err := store.Parse(data)
	if err != nil {
		log.Print(fault.Line(fault.BadSettings, err.Error()))
		return
	}
	s, notes := store.Validate(s)
	if note := store.Note(notes); note != "" {
		log.Print(fault.Line(fault.BadSettings, note))
	}
	a.settings = s
}

// writeSettings is the one door to the settings file, a variable so that a
// test keeps the settings of the machine it runs on: the app is the only
// place that writes them, and a test that pressed a zoom button would
// otherwise leave a file behind.
var writeSettings = sys.WriteSettings

// saveSettings writes settings.json whole, and says when it could not.
func (a *App) saveSettings() {
	data, err := store.Marshal(a.settings)
	if err != nil {
		a.say(fault.Line(fault.SettingsWrite, err.Error()))
		return
	}
	if err := writeSettings(data); err != nil {
		a.say(i18n.F("settingsFailed", map[string]any{"detail": err.Error()}))
	}
}

// apply gives one tab the options of the settings: the fields the editor
// has, each set by the field that names it.
func (a *App) apply(t *tab) {
	for _, p := range prefs {
		if p.apply != nil {
			p.apply(t.st, a.settings)
		}
	}
	// An editor reads its options as it is made, and keeps them until it is
	// asked to read them again.
	t.st.Refresh()
}

// ToggleWrap turns wrapping over for every tab and keeps the choice;
// ToggleLineNumbers and ToggleWhitespace do the same for their fields. The
// setting outlives the window.
func (a *App) ToggleWrap()        { a.togglePref("wrap") }
func (a *App) ToggleLineNumbers() { a.togglePref("lineNumbers") }
func (a *App) ToggleWhitespace()  { a.togglePref("showWhitespace") }

// ToggleFullScreen takes the window to full screen, or back: the window
// manager keeps what the window was, so the mark of the menu item is read
// from it rather than from a setting.
func (a *App) ToggleFullScreen() {
	if a.win == nil {
		return
	}
	a.win.ToggleFullScreen()
	a.refresh()
}

// zoomBase is the font size the status bar calls 100%: the size of a
// machine that never ran the editor.
const zoomBase = 13

// ZoomIn steps the size of the text of every tab up by one DIP and keeps
// the choice; ZoomOut steps it down, and ResetZoom puts it back to the base.
func (a *App) ZoomIn()    { a.setFontSize(a.settings.FontSize + 1) }
func (a *App) ZoomOut()   { a.setFontSize(a.settings.FontSize - 1) }
func (a *App) ResetZoom() { a.setFontSize(zoomBase) }

// SetZoom gives the text the size that percent of the normal one names, as
// the status bar offers it.
func (a *App) SetZoom(percent int) {
	a.setFontSize(float32(zoomBase) * float32(percent) / 100)
}

// setFontSize gives every tab size, within what the window can show, and
// writes the settings when it changed something.
func (a *App) setFontSize(size float32) {
	size = min(max(size, store.MinFontSize), store.MaxFontSize)
	if size == a.settings.FontSize {
		return
	}
	a.settings.FontSize = size
	a.settingsChanged(false)
}

// zoomPercent is the size of the text as the status bar says it.
func zoomPercent(size float32) int {
	return int(math.Round(float64(size) / zoomBase * 100))
}
