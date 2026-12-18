package app

import (
	"log"
	"slices"
	"strconv"
	"strings"

	vapp "github.com/vivaui/viva/app"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

func newApp() *App {
	s := store.Default()
	return &App{settings: s, lastSettings: s}
}

// loadSettings reads settings.json. A file that cannot be read or is not
// settings is logged and the defaults stand: the editor starts either way.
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
	a.lastSettings = s
}

// writeSettings is the one door to the settings file, a variable so that a
// test keeps the settings of the machine it runs on.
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
	a.sideWidthDirty = false
}

// pref is one field of settings.json as the window offers it.
type pref struct {
	name  string
	kind  uiw.SettingKind
	label string // the i18n key of the line's name
	// group is the i18n key of the heading above the field, "" for none.
	group  string
	number *numberField
	// options are the raw values and display labels of a choice.
	options func(*App) ([]string, []string)
	// bindBool and bindText return the field a switch or a choice writes
	// through directly, so the page needs no name mapping.
	bindBool func(*store.Settings) *bool
	bindText func(*store.Settings) *string
}

// prefs are the fields of settings.json, in the order the page lists them.
var prefs = []pref{
	{
		name: "fontFamily", kind: uiw.SettingChoice, label: "settingFontFamily",
		group:    "settingsAppearance",
		options:  (*App).fontFamilyChoices,
		bindText: func(s *store.Settings) *string { return &s.FontFamily },
	},
	{
		name: "fontSize", kind: uiw.SettingNumber, label: "settingFontSize",
		number: numeric(1, store.MinFontSize, store.MaxFontSize, func(s *store.Settings) *float32 { return &s.FontSize }),
	},
	{
		name: "lineHeight", kind: uiw.SettingNumber, label: "settingLineHeight",
		number: numeric(0.1, store.MinLineHeight, store.MaxLineHeight, func(s *store.Settings) *float32 { return &s.LineHeight }),
	},
	{
		name: "theme", kind: uiw.SettingChoice, label: "settingTheme",
		options:  func(*App) ([]string, []string) { return themeChoices() },
		bindText: func(s *store.Settings) *string { return &s.Theme },
	},
	{
		name: "language", kind: uiw.SettingChoice, label: "settingLanguage",
		options:  func(*App) ([]string, []string) { return languageChoices() },
		bindText: func(s *store.Settings) *string { return &s.Language },
	},
	{
		name: "tabSize", kind: uiw.SettingNumber, label: "settingTabSize",
		number: numeric(1, store.MinTabSize, store.MaxTabSize, func(s *store.Settings) *int { return &s.TabSize }),
		group:  "settingsEditor",
	},
	{
		name: "wrap", kind: uiw.SettingSwitch, label: "settingWrap",
		bindBool: func(s *store.Settings) *bool { return &s.Wrap },
	},
	{
		name: "lineNumbers", kind: uiw.SettingSwitch, label: "settingLineNumbers",
		bindBool: func(s *store.Settings) *bool { return &s.LineNumbers },
	},
	{
		name: "showWhitespace", kind: uiw.SettingSwitch, label: "settingWhitespace",
		bindBool: func(s *store.Settings) *bool { return &s.ShowWhitespace },
	},
	{
		name: "resumeSession", kind: uiw.SettingSwitch, label: "settingResume",
		group:    "settingsFiles",
		bindBool: func(s *store.Settings) *bool { return &s.ResumeSession },
	},
	{
		name: "keepUnsaved", kind: uiw.SettingSwitch, label: "settingKeepUnsaved",
		bindBool: func(s *store.Settings) *bool { return &s.KeepUnsaved },
	},
	{
		name: "backupOnSave", kind: uiw.SettingSwitch, label: "settingBackup",
		bindBool: func(s *store.Settings) *bool { return &s.BackupOnSave },
	},
	{
		name: "autoSaveMinutes", kind: uiw.SettingNumber, label: "settingAutoSave",
		number: numeric(1, store.MinAutoSaveMinutes, store.MaxAutoSaveMinutes, func(s *store.Settings) *int { return &s.AutoSaveMinutes }),
	},
}

func prefByName(name string) *pref {
	for i := range prefs {
		if prefs[i].name == name {
			return &prefs[i]
		}
	}
	return nil
}

// themeChoices are the values settings.json takes for the appearance, and
// what the page calls each of them.
func themeChoices() ([]string, []string) {
	raw := []string{"", "light", "dark"}
	labels := make([]string, len(raw))
	for i, v := range raw {
		labels[i] = themeName(v)
	}
	return raw, labels
}

// OpenSettings shows the settings page.
func (a *App) OpenSettings() {
	if a.settingsOpen {
		a.settingsWindow.raise()
		return
	}
	a.settingsGroup = "settingsAppearance"
	a.lastSettings = a.settings
	a.settingsOpen = true
	a.settingsQuery = ""
	a.numberInputs = make(map[string]*string)
	for _, p := range prefs {
		if p.number != nil {
			v := p.number.read(a.settings)
			a.numberInputs[p.name] = &v
		}
	}
	if !a.showSettingsWindow() {
		a.settingsOpen = false
		return
	}
	a.fonts.load(vapp.MonospaceFamilies, a.settingsWindow.invalid)
	a.redraw()
}

// changeSetting applies what the page or the menu sent: a field turns a
// switch over, and a field with a direction steps a number or a choice. The
// settings take the change and settings.json keeps it.
func (a *App) changeSetting(msg string) {
	name, arg, _ := strings.Cut(msg, ":")
	p := prefByName(name)
	if p == nil {
		return
	}
	dir, _ := strconv.Atoi(arg)
	before := a.settings
	s := before
	if arg == "default" {
		defaults := store.Default()
		switch {
		case p.number != nil:
			p.number.write(&s, p.number.read(defaults))
		case p.bindBool != nil:
			*p.bindBool(&s) = *p.bindBool(&defaults)
		case p.bindText != nil:
			*p.bindText(&s) = *p.bindText(&defaults)
		}
	} else if p.number != nil {
		input := a.numberInputs[name]
		if input != nil && !p.number.write(&s, *input) && arg == "apply" {
			return
		}
		if dir != 0 {
			p.number.step(&s, dir)
		}
	} else if p.options != nil {
		raw, _ := p.options(a)
		if !stepChoice(p.bindText(&s), raw, dir) {
			return
		}
	} else if p.bindBool != nil {
		b := p.bindBool(&s)
		*b = !*b
	}
	if input := a.numberInputs[name]; input != nil {
		*input = p.number.read(s)
	}
	if store.Equal(before, s) {
		a.redraw()
		return
	}
	a.settings = s
	a.settingsChanged(before)
}

// reconcileSettings applies what the settings page wrote directly into the
// settings: the controls bind to the fields, so a change is seen here on the
// next frame before the page is drawn.
func (a *App) reconcileSettings() {
	if store.Equal(a.settings, a.lastSettings) {
		return
	}
	before := a.lastSettings
	s, notes := store.Validate(a.settings)
	if note := store.Note(notes); note != "" {
		log.Print(fault.Line(fault.BadSettings, note))
	}
	a.settings = s
	a.settingsChanged(before)
}

// settingsChanged gives the window the new settings, writes them, and draws
// again: the one way a change of the settings reaches the window.
func (a *App) settingsChanged(before store.Settings) {
	if a.settings.Language != before.Language {
		i18n.SetLocale(a.settings.Language)
	}
	if a.settings.TabSize != before.TabSize {
		for _, t := range a.tabs {
			a.applyCode(t)
		}
	}
	if a.settings.AutoSaveMinutes != before.AutoSaveMinutes {
		a.armAutoSave()
	}
	if a.settings.KeepUnsaved != before.KeepUnsaved {
		a.keepUnsavedChanged()
	}
	a.lastSettings = a.settings
	a.saveSettings()
	a.redraw()
}

// settingRows is the settings page as the view draws it.
func (a *App) settingRows() []uiw.SettingRow {
	if !a.settingsOpen {
		return nil
	}
	rows := make([]uiw.SettingRow, 0, len(prefs))
	query := strings.ToLower(strings.TrimSpace(a.settingsQuery))
	group, key := "", ""
	for _, p := range prefs {
		if p.group != "" {
			key = p.group
			group = i18n.T(p.group)
		}
		if a.settingsQuery == "" && key != a.settingsGroup {
			continue
		}
		label := i18n.T(p.label)
		if query != "" && !strings.Contains(strings.ToLower(group+" "+label+" "+p.name), query) {
			continue
		}
		r := uiw.SettingRow{
			Name:  p.name,
			Label: label,
			Group: group,
			Kind:  p.kind,
		}
		if p.number != nil {
			r.Text = a.numberInputs[p.name]
			probe := a.settings
			r.Invalid = r.Text != nil && !p.number.write(&probe, *r.Text)
			r.Hint = p.number.hint
		}
		if p.name == "fontFamily" {
			select {
			case <-a.fonts.ready:
			default:
				r.Loading = true
			}
		}
		if p.bindBool != nil {
			r.Bool = p.bindBool(&a.settings)
		}
		if p.bindText != nil {
			r.Text = p.bindText(&a.settings)
		}
		if p.options != nil {
			r.Options, r.OptionLabels = p.options(a)
		}
		rows = append(rows, r)
	}
	return rows
}

// stepChoice turns v dir choices along choices, going round.
func stepChoice(v *string, choices []string, dir int) bool {
	if len(choices) == 0 || dir == 0 {
		return false
	}
	at := 0
	for i, c := range choices {
		if c == *v {
			at = i
			break
		}
	}
	n := len(choices)
	next := choices[((at+dir)%n+n)%n]
	if next == *v {
		return false
	}
	*v = next
	return true
}

func themeName(theme string) string {
	switch theme {
	case "light":
		return i18n.T("themeLight")
	case "dark":
		return i18n.T("themeDark")
	}
	return i18n.T("settingSystem")
}

// languageChoices are the languages the interface can speak, the system's
// own first, and what the page calls each of them.
func languageChoices() ([]string, []string) {
	raw := append([]string{""}, i18n.Languages()...)
	labels := make([]string, len(raw))
	for i, v := range raw {
		labels[i] = languageTagName(v)
	}
	return raw, labels
}

func languageTagName(tag string) string {
	if tag == "" {
		return i18n.T("settingSystem")
	}
	return tag
}

// Fontconfig may measure every installed family. Only the settings window
// needs the list, and it can show the current choice while the scan runs.
type fontList struct {
	ready chan struct{}
	names []string
}

func (f *fontList) load(list func() []string, invalid *vapp.Invalidator) {
	if f.ready != nil {
		// Reopening before discovery finishes creates a different invalidator.
		if invalid != nil {
			select {
			case <-f.ready:
			default:
				go func() { <-f.ready; invalid.Invalidate() }()
			}
		}
		return
	}
	f.ready = make(chan struct{})
	go func() {
		names := slices.Clone(list())
		slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
		f.names = names
		close(f.ready)
		if invalid != nil {
			invalid.Invalidate()
		}
	}()
}

func (f *fontList) available() []string {
	select {
	case <-f.ready:
		return f.names
	default:
		return nil
	}
}

// fontFamilyChoices are the values the font family line steps through: the
// system's monospaced font as "", then the installed ones. A family the
// settings keep but the machine no longer has stays in the list.
func (a *App) fontFamilyChoices() ([]string, []string) {
	s := a.settings
	raw := []string{""}
	labels := []string{i18n.T("settingSystemMonospace")}
	for _, name := range a.fonts.available() {
		raw = append(raw, name)
		labels = append(labels, name)
	}
	if s.FontFamily != "" && !slices.Contains(raw, s.FontFamily) {
		raw = append(raw, s.FontFamily)
		labels = append(labels, s.FontFamily)
	}
	return raw, labels
}
