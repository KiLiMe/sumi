package app

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/i18n"
	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

// applyEditorFont gives an editor the family of the settings: the one the page
// picks, or the system's monospaced one when it picks none. The size is not the
// settings' alone — it is that size times the zoom of the tab — so it is set in
// App.apply, after every field has had its say.
func applyEditorFont(st *editor.State, s store.Settings) {
	st.Font.Family = s.FontFamily
}

// themes are the values settings.json takes for the appearance, in the order
// the page steps through them: the system's first, as the default is.
var themes = []string{"", "light", "dark"}

// pref is one field of settings.json as the window offers it. It is named
// once, here: the page's line, the arrows that change it, the menu items and
// what the editor takes from it are the same field, so they cannot disagree
// about which fields there are, what they are called, or how far a press
// moves them.
type pref struct {
	// name is the field as settings.json spells it, and as the page's lines
	// and the actions of the window name it.
	name  string
	kind  uiw.SettingKind
	label string // the i18n key of the line's name
	// value is what is set now, as the page shows it.
	value func(store.Settings) string
	// change moves the field by dir steps — a number by that much, a choice by
	// that many values — or turns a switch over, and says whether the settings
	// changed: an end of a range holds, and nothing is written then.
	change func(s *store.Settings, dir int) bool
	// apply gives an editor the field, for the fields the editor has.
	apply func(st *editor.State, s store.Settings)
}

// prefs are the fields of settings.json, in the order the page lists them.
var prefs = []pref{
	{
		name: "fontFamily", kind: uiw.SettingChoice, label: "settingFontFamily",
		value: fontFamilyName,
		change: func(s *store.Settings, dir int) bool {
			return stepChoice(&s.FontFamily, fontFamilyChoices(*s), dir)
		},
		apply: applyEditorFont,
	},
	{
		name: "fontSize", kind: uiw.SettingNumber, label: "settingFontSize",
		value: func(s store.Settings) string { return decimal(s.FontSize) },
		change: numberStep(1, func(s *store.Settings) *float32 { return &s.FontSize },
			store.MinFontSize, store.MaxFontSize),
		apply: applyEditorFont,
	},
	{
		name: "lineHeight", kind: uiw.SettingNumber, label: "settingLineHeight",
		value: func(s store.Settings) string { return decimal(s.LineHeight) },
		change: numberStep(0.1, func(s *store.Settings) *float32 { return &s.LineHeight },
			store.MinLineHeight, store.MaxLineHeight),
		apply: func(st *editor.State, s store.Settings) { st.LineHeight = s.LineHeight },
	},
	{
		name: "tabSize", kind: uiw.SettingNumber, label: "settingTabSize",
		value: func(s store.Settings) string { return strconv.Itoa(s.TabSize) },
		change: func(s *store.Settings, dir int) bool {
			next := s.TabSize + dir
			if next < store.MinTabSize || next > store.MaxTabSize {
				return false
			}
			s.TabSize = next
			return true
		},
		apply: func(st *editor.State, s store.Settings) { st.TabSize = s.TabSize },
	},
	{
		name: "theme", kind: uiw.SettingChoice, label: "settingTheme",
		value: func(s store.Settings) string { return themeName(s.Theme) },
		change: func(s *store.Settings, dir int) bool {
			return stepChoice(&s.Theme, themes, dir)
		},
	},
	{
		name: "language", kind: uiw.SettingChoice, label: "settingLanguage",
		value: func(s store.Settings) string { return languageTagName(s.Language) },
		change: func(s *store.Settings, dir int) bool {
			return stepChoice(&s.Language, append([]string{""}, i18n.Languages()...), dir)
		},
	},
	{
		name: "wrap", kind: uiw.SettingSwitch, label: "settingWrap",
		value:  func(s store.Settings) string { return onOff(s.Wrap) },
		change: func(s *store.Settings, _ int) bool { s.Wrap = !s.Wrap; return true },
		apply:  func(st *editor.State, s store.Settings) { st.SoftWrap = s.Wrap },
	},
	{
		name: "lineNumbers", kind: uiw.SettingSwitch, label: "settingLineNumbers",
		value:  func(s store.Settings) string { return onOff(s.LineNumbers) },
		change: func(s *store.Settings, _ int) bool { s.LineNumbers = !s.LineNumbers; return true },
		apply: func(st *editor.State, s store.Settings) {
			st.LineNumbers = editor.LineNumbersOff
			if s.LineNumbers {
				st.LineNumbers = editor.LineNumbersOn
			}
		},
	},
	{
		name: "showWhitespace", kind: uiw.SettingSwitch, label: "settingWhitespace",
		value:  func(s store.Settings) string { return onOff(s.ShowWhitespace) },
		change: func(s *store.Settings, _ int) bool { s.ShowWhitespace = !s.ShowWhitespace; return true },
		apply: func(st *editor.State, s store.Settings) {
			st.Whitespace = editor.WhitespaceSelection
			if s.ShowWhitespace {
				st.Whitespace = editor.WhitespaceAll
			}
		},
	},
	{
		name: "resumeSession", kind: uiw.SettingSwitch, label: "settingResume",
		value:  func(s store.Settings) string { return onOff(s.ResumeSession) },
		change: func(s *store.Settings, _ int) bool { s.ResumeSession = !s.ResumeSession; return true },
	},
	{
		name: "keepUnsaved", kind: uiw.SettingSwitch, label: "settingKeepUnsaved",
		value:  func(s store.Settings) string { return onOff(s.KeepUnsaved) },
		change: func(s *store.Settings, _ int) bool { s.KeepUnsaved = !s.KeepUnsaved; return true },
	},
	{
		name: "backupOnSave", kind: uiw.SettingSwitch, label: "settingBackup",
		value:  func(s store.Settings) string { return onOff(s.BackupOnSave) },
		change: func(s *store.Settings, _ int) bool { s.BackupOnSave = !s.BackupOnSave; return true },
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

// prefByName is the field of that name, nil for a name no field has.
func prefByName(name string) *pref {
	for i := range prefs {
		if prefs[i].name == name {
			return &prefs[i]
		}
	}
	return nil
}

// numberStep is the change of a number: it moves the field by by per step,
// within lo and hi, and says whether it moved — a step past an end changes
// nothing. The result is rounded to tenths, so that a line height reads 1.5
// in the file rather than the 1.4999999 a float32 can spell.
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

// stepChoice turns v dir choices along choices, going round: the last choice
// leads back to the first, as a list of three does. It says whether v moved.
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

// decimal is a number of the settings as the page shows it: 13, 1.5, and not
// the 1.4999999 a float32 can spell.
func decimal(v float32) string { return strconv.FormatFloat(float64(v), 'g', -1, 32) }

// themeName is the appearance as the page says it.
func themeName(theme string) string {
	switch theme {
	case "light":
		return i18n.T("themeLight")
	case "dark":
		return i18n.T("themeDark")
	}
	return i18n.T("settingSystem")
}

// languageTagName is a language as the page says it: the system's, or the
// tag of the catalog, which is the name a translator writes in it.
func languageTagName(tag string) string {
	if tag == "" {
		return i18n.T("settingSystem")
	}
	return tag
}

// onOff is a switch as the page says it.
func onOff(on bool) string {
	if on {
		return i18n.T("settingOn")
	}
	return i18n.T("settingOff")
}
