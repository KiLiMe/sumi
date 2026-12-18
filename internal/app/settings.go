package app

import (
	"log"
	"math"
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
	group string
	// value is what is set now, as the page shows it.
	value func(store.Settings) string
	// change moves the field by dir steps, or turns a switch over, and says
	// whether the settings changed.
	change func(s *store.Settings, dir int) bool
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
		value:    func(s store.Settings) string { return fontFamilyName(s) },
		options:  (*App).fontFamilyChoices,
		bindText: func(s *store.Settings) *string { return &s.FontFamily },
	},
	{
		name: "fontSize", kind: uiw.SettingNumber, label: "settingFontSize",
		value:  func(s store.Settings) string { return decimal(s.FontSize) },
		change: numberStep(1, func(s *store.Settings) *float32 { return &s.FontSize }, store.MinFontSize, store.MaxFontSize),
	},
	{
		name: "lineHeight", kind: uiw.SettingNumber, label: "settingLineHeight",
		value:  func(s store.Settings) string { return decimal(s.LineHeight) },
		change: numberStep(0.1, func(s *store.Settings) *float32 { return &s.LineHeight }, store.MinLineHeight, store.MaxLineHeight),
	},
	{
		name: "theme", kind: uiw.SettingChoice, label: "settingTheme",
		value:    func(s store.Settings) string { return themeName(s.Theme) },
		options:  func(*App) ([]string, []string) { return themeChoices() },
		bindText: func(s *store.Settings) *string { return &s.Theme },
	},
	{
		name: "language", kind: uiw.SettingChoice, label: "settingLanguage",
		value:    func(s store.Settings) string { return languageTagName(s.Language) },
		options:  func(*App) ([]string, []string) { return languageChoices() },
		bindText: func(s *store.Settings) *string { return &s.Language },
	},
	{
		name: "tabSize", kind: uiw.SettingNumber, label: "settingTabSize",
		group: "settingsEditor",
		value: func(s store.Settings) string { return strconv.Itoa(s.TabSize) },
		change: func(s *store.Settings, dir int) bool {
			next := s.TabSize + dir
			if next < store.MinTabSize || next > store.MaxTabSize {
				return false
			}
			s.TabSize = next
			return true
		},
	},
	{
		name: "wrap", kind: uiw.SettingSwitch, label: "settingWrap",
		value:    func(s store.Settings) string { return onOff(s.Wrap) },
		change:   func(s *store.Settings, _ int) bool { s.Wrap = !s.Wrap; return true },
		bindBool: func(s *store.Settings) *bool { return &s.Wrap },
	},
	{
		name: "lineNumbers", kind: uiw.SettingSwitch, label: "settingLineNumbers",
		value:    func(s store.Settings) string { return onOff(s.LineNumbers) },
		change:   func(s *store.Settings, _ int) bool { s.LineNumbers = !s.LineNumbers; return true },
		bindBool: func(s *store.Settings) *bool { return &s.LineNumbers },
	},
	{
		name: "showWhitespace", kind: uiw.SettingSwitch, label: "settingWhitespace",
		value:    func(s store.Settings) string { return onOff(s.ShowWhitespace) },
		change:   func(s *store.Settings, _ int) bool { s.ShowWhitespace = !s.ShowWhitespace; return true },
		bindBool: func(s *store.Settings) *bool { return &s.ShowWhitespace },
	},
	{
		name: "resumeSession", kind: uiw.SettingSwitch, label: "settingResume",
		group:    "settingsFiles",
		value:    func(s store.Settings) string { return onOff(s.ResumeSession) },
		change:   func(s *store.Settings, _ int) bool { s.ResumeSession = !s.ResumeSession; return true },
		bindBool: func(s *store.Settings) *bool { return &s.ResumeSession },
	},
	{
		name: "keepUnsaved", kind: uiw.SettingSwitch, label: "settingKeepUnsaved",
		value:    func(s store.Settings) string { return onOff(s.KeepUnsaved) },
		change:   func(s *store.Settings, _ int) bool { s.KeepUnsaved = !s.KeepUnsaved; return true },
		bindBool: func(s *store.Settings) *bool { return &s.KeepUnsaved },
	},
	{
		name: "backupOnSave", kind: uiw.SettingSwitch, label: "settingBackup",
		value:    func(s store.Settings) string { return onOff(s.BackupOnSave) },
		change:   func(s *store.Settings, _ int) bool { s.BackupOnSave = !s.BackupOnSave; return true },
		bindBool: func(s *store.Settings) *bool { return &s.BackupOnSave },
	},
	{
		name: "autoSaveMinutes", kind: uiw.SettingNumber, label: "settingAutoSave",
		value: func(s store.Settings) string {
			if s.AutoSaveMinutes == 0 {
				return i18n.T("settingOff")
			}
			return i18n.F("settingMinutes", map[string]any{"count": s.AutoSaveMinutes})
		},
		change: func(s *store.Settings, dir int) bool {
			next := s.AutoSaveMinutes + dir
			if next < store.MinAutoSaveMinutes || next > store.MaxAutoSaveMinutes {
				return false
			}
			s.AutoSaveMinutes = next
			return true
		},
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
	a.lastSettings = a.settings
	a.settingsOpen = true
	a.fonts.load(vapp.MonospaceFamilies, a.invalid)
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
	if p.options != nil {
		raw, _ := p.options(a)
		if !stepChoice(p.bindText(&s), raw, dir) {
			return
		}
	} else if !p.change(&s, dir) {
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
	rows := make([]uiw.SettingRow, len(prefs))
	for i, p := range prefs {
		r := uiw.SettingRow{
			Name:  p.name,
			Label: i18n.T(p.label),
			Kind:  p.kind,
			Value: p.value(a.settings),
		}
		if p.group != "" {
			r.Group = i18n.T(p.group)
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
		rows[i] = r
	}
	return rows
}

// numberStep is the change of a number: it moves the field by by per step,
// within lo and hi, and says whether it moved.
func numberStep(by float32, field func(*store.Settings) *float32, lo, hi float32) func(*store.Settings, int) bool {
	return func(s *store.Settings, dir int) bool {
		v := field(s)
		next := float32(math.Round(float64(*v+by*float32(dir))*10) / 10)
		next = min(max(next, lo), hi)
		if next == *v {
			return false
		}
		*v = next
		return true
	}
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

func decimal(v float32) string { return strconv.FormatFloat(float64(v), 'g', -1, 32) }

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

func onOff(on bool) string {
	if on {
		return i18n.T("settingOn")
	}
	return i18n.T("settingOff")
}

// Fontconfig may measure every installed family. Only the settings window
// needs the list, and it can show the current choice while the scan runs.
type fontList struct {
	ready chan struct{}
	names []string
}

func (f *fontList) load(list func() []string, invalid *vapp.Invalidator) {
	if f.ready != nil {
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

// fontFamilyName is the family as the settings page shows it.
func fontFamilyName(s store.Settings) string {
	if s.FontFamily == "" {
		return i18n.T("settingSystemMonospace")
	}
	return s.FontFamily
}
