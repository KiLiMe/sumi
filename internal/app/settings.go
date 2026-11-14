package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"wtedit/internal/fault"
	"wtedit/internal/i18n"
	"wtedit/internal/store"
	"wtedit/internal/sys"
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

// saveSettings writes settings.json whole, and says when it could not.
func (a *App) saveSettings() {
	data, err := store.Marshal(a.settings)
	if err != nil {
		a.say(fault.Line(fault.SettingsWrite, err.Error()))
		return
	}
	if err := sys.WriteSettings(data); err != nil {
		a.say(i18n.F("settingsFailed", map[string]any{"detail": err.Error()}))
	}
}

// apply gives one tab the options of the settings.
func (a *App) apply(t *tab) {
	t.st.Font = ui.Font{Size: a.settings.FontSize}
	t.st.LineHeight = a.settings.LineHeight
	t.st.TabSize = a.settings.TabSize
	t.st.SoftWrap = a.settings.Wrap
}

// ToggleWrap turns soft wrap on or off, for every tab, and keeps the
// choice: the setting outlives the window.
func (a *App) ToggleWrap() {
	a.settings.Wrap = !a.settings.Wrap
	for _, t := range a.tabs {
		t.st.SoftWrap = a.settings.Wrap
	}
	a.saveSettings()
	if a.win != nil {
		// The checked mark of the menu item follows the setting.
		mygo.App.SetMenu(a.menu())
	}
	a.redraw()
}
