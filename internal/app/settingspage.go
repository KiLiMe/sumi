package app

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo"

	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// changeSettings is what a line of the settings page sent, done to the
// settings: "settingStep:name:dir" moves a number, "settingChoose:name:dir"
// turns a choice, "settingToggle:name" flips a switch. A line that names a
// field of another kind, or steps past the end of a range, changes nothing,
// which is what the second result says.
func changeSettings(s store.Settings, languages []string, msg string) (store.Settings, bool) {
	kind, rest, ok := strings.Cut(msg, ":")
	if !ok {
		return s, false
	}
	name, arg, _ := strings.Cut(rest, ":")
	p := prefByName(name)
	if p == nil {
		return s, false
	}
	dir, _ := strconv.Atoi(arg)
	changed := false
	switch {
	case kind == "settingStep" && p.kind == uiw.SettingNumber:
		changed = p.step(&s, dir, languages)
	case kind == "settingChoose" && p.kind == uiw.SettingChoice:
		changed = p.step(&s, dir, languages)
	case kind == "settingToggle" && p.kind == uiw.SettingSwitch:
		changed = p.toggle(&s)
	}
	return s, changed
}

// ToggleSettings opens the settings page, or closes it: the menu item and the
// page's own button are one action, so they cannot leave it open twice.
func (a *App) ToggleSettings() {
	a.settingsOpen = !a.settingsOpen
	a.redraw()
}

// changeSetting applies what the page sent: the settings take the change,
// every tab takes it, and settings.json keeps it, whether or not the page is
// closed after it.
func (a *App) changeSetting(msg string) {
	s, changed := changeSettings(a.settings, i18n.Languages(), msg)
	if !changed {
		return
	}
	relocalize := s.Language != a.settings.Language
	a.settings = s
	a.settingsChanged(relocalize)
}

// changePref changes one field of the settings, by the step of its arrows, as
// the page and the menu both do it, and leaves the window as the change says.
func (a *App) changePref(name string, dir int, toggle bool) {
	before := a.settings
	p := prefByName(name)
	if p == nil {
		return
	}
	var changed bool
	if toggle && p.kind == uiw.SettingSwitch {
		changed = p.toggle(&a.settings)
	} else if !toggle && p.kind != uiw.SettingSwitch {
		changed = p.step(&a.settings, dir, i18n.Languages())
	}
	if !changed {
		a.settings = before
		return
	}
	a.settingsChanged(p.name == "language")
}

// settingsChanged gives every tab the new settings, writes them, and draws
// again: the one way a change of the settings reaches the window. A change of
// the language is the words of the window and of its menus too, which both
// are made again as a restart would make them.
func (a *App) settingsChanged(relocalize bool) {
	for _, t := range a.tabs {
		a.apply(t)
	}
	a.saveSettings()
	if relocalize {
		mygo.App.SetLocale(a.settings.Language)
	}
	// The checked marks of the menu follow the settings, and showTabs draws
	// the window again.
	a.refresh()
}

// settingsPage is the settings page as the view draws it: a line per field
// of settings.json, named in the language of the window, and the file they
// are kept in.
func (a *App) settingsPage() *uiw.SettingsPage {
	rows := make([]uiw.Setting, len(prefs))
	for i, p := range prefs {
		rows[i] = uiw.Setting{Name: p.name, Label: i18n.T(p.label), Value: p.value(a.settings), Kind: p.kind}
	}
	page := &uiw.SettingsPage{
		Title:     i18n.T("settingsTitle"),
		Rows:      rows,
		Done:      i18n.T("settingsDone"),
		FileLabel: i18n.T("settingFileLabel"),
	}
	if path, err := sys.SettingsFile(); err == nil {
		page.File = path
	}
	return page
}
