package app

import (
	"net/url"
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
// turns a choice, "settingToggle:name" flips a switch, and
// "settingSelect:name:value" takes a choice from a drop-down. A line that
// names a field of another kind, or steps past the end of a range, changes
// nothing, which is what the second result says.
func changeSettings(s store.Settings, languages []string, msg string) (store.Settings, bool) {
	verb, rest, ok := strings.Cut(msg, ":")
	if !ok {
		return s, false
	}
	name, arg, _ := strings.Cut(rest, ":")
	p := prefByName(name)
	if p == nil {
		return s, false
	}
	if verb == "settingSelect" {
		if p.kind != uiw.SettingSelect || p.set == nil {
			return s, false
		}
		v, err := url.QueryUnescape(arg)
		if err != nil {
			return s, false
		}
		return s, p.set(&s, v)
	}
	dir, _ := strconv.Atoi(arg)
	var kind uiw.SettingKind
	switch verb {
	case "settingStep":
		kind = uiw.SettingNumber
	case "settingChoose":
		kind = uiw.SettingChoice
	case "settingToggle":
		kind = uiw.SettingSwitch
	default:
		return s, false
	}
	return s, p.press(&s, dir, kind, languages)
}

// adoptSettings makes s the settings of the window: every tab takes it, the
// file keeps it, and a change of the language makes the words and the menus
// again.
func (a *App) adoptSettings(s store.Settings) {
	relocalize := s.Language != a.settings.Language
	a.settings = s
	a.settingsChanged(relocalize)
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
	if changed {
		a.adoptSettings(s)
	}
}

// togglePref turns one switch of the settings over, as the menu does it, and
// leaves the window as the change says.
func (a *App) togglePref(name string) {
	p := prefByName(name)
	if p == nil {
		return
	}
	s := a.settings
	if p.press(&s, 0, uiw.SettingSwitch, i18n.Languages()) {
		a.adoptSettings(s)
	}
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
	// The checked marks of the menu follow the settings, and refresh draws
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
		if p.options != nil {
			rows[i].Options = p.options(a.settings)
		}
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
