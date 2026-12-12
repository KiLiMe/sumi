package app

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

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

func (a *App) OpenSettings() {
	if a.win == nil {
		return
	}
	if w := a.settingsWindow; w != nil {
		w.Focus()
		return
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: i18n.T("settingsTitle"), Width: 600, Height: 640,
		MinWidth: 520, MinHeight: 320, UseContentSize: true,
		Parent: a.win, SkipTaskbar: true, AutoHideMenuBar: true, DisableMinimize: true,
		Content: ui.View(func(c *ui.Context) {
			uiw.SettingsView(c, a.settingsPage(), a.settings.Theme, a, func() {
				if w := a.settingsWindow; w != nil {
					w.Update(w.Close)
				}
			})
		}),
	})
	a.settingsWindow = w
	w.OnClosed(func() {
		if a.settingsWindow == w {
			a.settingsWindow = nil
		}
	})
}

func (a *App) closeSettings() {
	if w := a.settingsWindow; w != nil {
		w.Close()
	}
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
	if w := a.settingsWindow; w != nil {
		w.SetTitle(i18n.T("settingsTitle"))
		w.Invalidate()
	}
	a.redrawSearch()
	a.refresh()
}

// settingsPage is the settings page as the view draws it: a line per field
// of settings.json, named in the language of the window, and the file they
// are kept in.
func (a *App) settingsPage() *uiw.SettingsPage {
	rows := make([]uiw.Setting, len(prefs))
	for i, p := range prefs {
		rows[i] = settingRow(p, a.settings)
	}
	page := &uiw.SettingsPage{
		Rows:      rows,
		Done:      i18n.T("settingsDone"),
		FileLabel: i18n.T("settingFileLabel"),
	}
	if path, err := sys.SettingsFile(); err == nil {
		page.File = path
	}
	return page
}

func settingRow(p pref, s store.Settings) uiw.Setting {
	r := uiw.Setting{Name: p.name, Label: i18n.T(p.label), Value: p.value(s), Kind: p.kind}
	switch p.name {
	case "fontFamily":
		r.Group = i18n.T("settingsAppearance")
		r.Options = fontFamilyChoices(s)
		r.Options[0] = i18n.T("settingSystemMonospace")
		r.Searchable = true
	case "theme":
		for _, v := range themes {
			r.Options = append(r.Options, themeName(v))
		}
	case "language":
		r.Options = append([]string{languageTagName("")}, i18n.Languages()...)
	case "fontSize":
		r.Number = uiw.NumberSetting{Value: float64(s.FontSize), Min: store.MinFontSize, Max: store.MaxFontSize, Step: 1}
	case "lineHeight":
		r.Number = uiw.NumberSetting{Value: float64(s.LineHeight), Min: store.MinLineHeight, Max: store.MaxLineHeight, Step: 0.1}
	case "tabSize":
		r.Group = i18n.T("settingsEditor")
		r.Number = uiw.NumberSetting{Value: float64(s.TabSize), Min: store.MinTabSize, Max: store.MaxTabSize, Step: 1}
	case "wrap":
		r.On = s.Wrap
	case "lineNumbers":
		r.On = s.LineNumbers
	case "showWhitespace":
		r.On = s.ShowWhitespace
	case "keepUnsaved":
		r.On = s.KeepUnsaved
	case "backupOnSave":
		r.On = s.BackupOnSave
	case "resumeSession":
		r.On = s.ResumeSession
		r.Group = i18n.T("settingsFiles")
	case "autoSaveMinutes":
		r.Number = uiw.NumberSetting{Value: float64(s.AutoSaveMinutes), Min: store.MinAutoSaveMinutes, Max: store.MaxAutoSaveMinutes, Step: 1}
	}
	return r
}
