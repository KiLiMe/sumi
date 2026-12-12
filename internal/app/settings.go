package app

import (
	"log"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
)

func newApp() *App { return &App{settings: store.Default()} }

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
		return
	}
	// The file just written holds every setting, the width of the pane among
	// them, so the window no longer has a width to write on its way out.
	a.sideWidthDirty = false
}

// apply gives one tab the options of the settings: the fields the editor has,
// each set by the field that names it, and then the size of the text, which is
// the size of the settings times the zoom of the tab and so is nobody's field
// alone (ADR-025).
func (a *App) apply(t *tab) {
	for _, p := range prefs {
		if p.apply != nil {
			p.apply(t.st, a.settings)
		}
	}
	t.st.Font.Size = t.fontSize(a.settings)
}

// ToggleWrap, ToggleLineNumbers and ToggleWhitespace turn a switch of the
// settings over, for every tab, and keep the choice: the setting outlives
// the window.
func (a *App) ToggleWrap()        { a.changeSetting("wrap") }
func (a *App) ToggleLineNumbers() { a.changeSetting("lineNumbers") }
func (a *App) ToggleWhitespace()  { a.changeSetting("showWhitespace") }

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
