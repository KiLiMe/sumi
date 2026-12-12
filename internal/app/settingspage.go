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

// changeSettings does what a line of the settings page sent: a field turns a
// switch over, and a field with a direction steps a number or a choice. A
// message that names no field of the page changes nothing, which is what the
// second result says.
func changeSettings(s store.Settings, msg string) (store.Settings, bool) {
	name, arg, _ := strings.Cut(msg, ":")
	p := prefByName(name)
	if p == nil {
		return s, false
	}
	dir, _ := strconv.Atoi(arg)
	if !p.change(&s, dir) {
		return s, false
	}
	return s, true
}

// ToggleSettings opens the settings page, or closes it: the menu item and the
// page's own button are one action, so they cannot leave it open twice.
func (a *App) ToggleSettings() {
	a.settingsOpen = !a.settingsOpen
	a.redraw()
}

// changeSetting applies what the page or the menu sent: the settings take the
// change, every tab takes it, and settings.json keeps it, whether or not the
// page is closed after it.
func (a *App) changeSetting(msg string) {
	before := a.settings
	s, changed := changeSettings(before, msg)
	if !changed {
		return
	}
	a.settings = s
	if s.Language != before.Language {
		// The words of the window and of its menus are made again as a restart
		// would make them.
		mygo.App.SetLocale(s.Language)
	}
	if s.KeepUnsaved != before.KeepUnsaved {
		a.keepUnsavedChanged()
	}
	if s.AutoSaveMinutes != before.AutoSaveMinutes {
		a.armAutoSave()
	}
	a.settingsChanged()
}

// settingsChanged gives every tab the new settings, writes them, and draws
// again: the one way a change of the settings reaches the window.
func (a *App) settingsChanged() {
	for _, t := range a.tabs {
		a.apply(t)
	}
	a.saveSettings()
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
