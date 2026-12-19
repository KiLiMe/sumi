// Package store parses and validates preferences and runtime state. It is a pure
// package: it takes bytes and gives bytes back, and internal/sys does the
// reading and the writing.
package store

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"

	"sumi/internal/codec"
)

// SearchSettings is how the find and replace dialog reads a pattern, as
// the config keeps it between runs. The fields are the dialog's check boxes.
type SearchSettings struct {
	CaseSensitive        bool `json:"caseSensitive" toml:"case_sensitive"`
	WholeWord            bool `json:"wholeWord" toml:"whole_word"`
	WordStart            bool `json:"wordStart" toml:"word_start"`
	Regexp               bool `json:"regexp" toml:"regexp"`
	DotAll               bool `json:"dotAll" toml:"dot_all"`
	TransformBackslashes bool `json:"transformBackslashes" toml:"transform_backslashes"`
	Wildcard             bool `json:"wildcard" toml:"wildcard"`
	NoWrap               bool `json:"noWrap" toml:"no_wrap"`
	CloseAfter           bool `json:"closeAfter" toml:"close_after_find"`
	CloseAfterReplace    bool `json:"closeAfterReplace" toml:"close_after_replace"`
	Monospace            bool `json:"monospace" toml:"monospace"`
}

// Limits of the search and replacement history, matching Notepad4's find
// dialog: newest first, each entry shorter than the limit.
const (
	MaxSearchHistory      = 32
	MaxSearchHistoryRunes = 2048
)

// WindowBounds stores floating geometry in logical pixels. A zero width
// leaves initial window placement to the desktop.
type WindowBounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Older configurations used a single switch for both modes. An explicit
// false for replacements must still override a true search preference.
func (s *SearchSettings) UnmarshalJSON(data []byte) error {
	type options SearchSettings
	value := struct {
		*options
		Replace *bool `json:"closeAfterReplace"`
	}{options: (*options)(s)}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	s.CloseAfterReplace = s.CloseAfter
	if value.Replace != nil {
		s.CloseAfterReplace = *value.Replace
	}
	return nil
}

// Settings combines preferences and local state. Zero values are not the defaults:
// Default fills them, and Parse starts from it so a file that names one
// field keeps the rest.
type Settings struct {
	HideOccurrences bool    `json:"hideOccurrences"`
	Toolbar         Toolbar `json:"toolbar"`
	HideMenu        bool    `json:"hideMenu"`
	HideStatus      bool    `json:"hideStatus"`

	IndentGuides  bool `json:"indentGuides"`
	ShowEOL       bool `json:"showEOL"`
	WrapSymbols   bool `json:"wrapSymbols"`
	ColumnGuide   bool `json:"columnGuide"`
	ChangeHistory bool `json:"changeHistory"`
	AutoComplete  bool `json:"autoComplete"`
	GuideColumn   int  `json:"guideColumn"`

	RecentFiles    []string     `json:"-"`
	Favorites      []string     `json:"-"`
	SettingsWindow WindowBounds `json:"settingsWindow,omitzero"`
	FindWindow     WindowBounds `json:"findWindow,omitzero"`
	// Wrap wraps long lines at the window's width.
	Wrap bool `json:"wrap"`
	// FontFamily is the family of the editor's text, "" for the system's
	// monospaced font.
	FontFamily string `json:"fontFamily"`
	// FontSize is the size of the editor's text, in DIPs.
	FontSize float32 `json:"fontSize"`
	// LineHeight is the height of a line as a multiple of the font's size.
	LineHeight float32 `json:"lineHeight"`
	// TabSize is how many columns a tab and a level of indentation take.
	TabSize                int    `json:"tabSize"`
	HardTabs               bool   `json:"hardTabs"`
	DetectIndent           bool   `json:"detectIndent"`
	DefaultEncoding        string `json:"defaultEncoding"`
	DefaultLineEnding      string `json:"defaultLineEnding"`
	TrimTrailingWhitespace bool   `json:"trimTrailingWhitespace"`
	InsertFinalNewline     bool   `json:"insertFinalNewline"`
	// Theme is "light", "dark", or "" for the system's appearance.
	Theme string `json:"theme"`
	// Language is the language of the interface, "" for the system's.
	Language string `json:"language"`
	// ResumeSession opens the files the window had open when it last
	// closed, each with its caret where it was (see lastSessionFile).
	ResumeSession bool `json:"resumeSession"`
	// LineNumbers shows the numbers of the lines in the gutter. It is on
	// by default: a text without them cannot be talked about by line.
	LineNumbers bool `json:"lineNumbers"`
	// ShowWhitespace draws every space and tab, rather than only those of
	// the selection.
	ShowWhitespace bool           `json:"showWhitespace"`
	DefaultSyntax  string         `json:"defaultSyntax,omitempty"`
	AutoSyntax     bool           `json:"autoSyntax"`
	EncodingWindow WindowBounds   `json:"-"`
	EncodingUses   map[string]int `json:"-"`
	SyntaxWindow   WindowBounds   `json:"-"`
	SyntaxUses     map[string]int `json:"-"`
	// SideWidth is the width of the file tree, in DIPs: the divider keeps it
	// while the window is open, and it is written when the window closes.
	SideWidth float32 `json:"sideWidth"`
	// KeepUnsaved keeps the text that was not saved in a recovery copy, so
	// that a crash or a forced quit does not lose it (ADR-024).
	KeepUnsaved bool `json:"keepUnsaved"`
	// BackupOnSave copies the file to <path>.bak before a save writes over it:
	// the one copy, of the version before the save.
	BackupOnSave bool `json:"backupOnSave"`
	// AutoSaveMinutes is how often a text with changes is written to its own
	// file, in minutes. 0, the default, writes only when the user asks.
	AutoSaveMinutes int `json:"autoSaveMinutes"`
	// Search keeps the find/replace dialog's options between runs.
	Search SearchSettings `json:"search"`
	// SearchFindHistory and SearchReplaceHistory are recent queries and
	// replacements, newest first.
	SearchFindHistory    []string `json:"searchFindHistory,omitempty"`
	SearchReplaceHistory []string `json:"searchReplaceHistory,omitempty"`
}

// Equal says whether two settings hold the same values; the histories make
// Settings not comparable with ==.
func Equal(a, b Settings) bool {
	findA, replaceA := a.SearchFindHistory, a.SearchReplaceHistory
	findB, replaceB := b.SearchFindHistory, b.SearchReplaceHistory
	a.SearchFindHistory, a.SearchReplaceHistory = nil, nil
	b.SearchFindHistory, b.SearchReplaceHistory = nil, nil
	return reflect.DeepEqual(a, b) && equalStrings(findA, findB) && equalStrings(replaceA, replaceB)
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// RememberSearch puts value at the front of history as the find dialog's
// combo box does: newest first, no duplicate, within the limit.
func RememberSearch(history []string, value string) []string {
	if value == "" || utf8.RuneCountInString(value) > MaxSearchHistoryRunes {
		return history
	}
	out := make([]string, 0, min(len(history)+1, MaxSearchHistory))
	out = append(out, value)
	for _, entry := range history {
		if entry == value || entry == "" || len(out) >= MaxSearchHistory {
			continue
		}
		out = append(out, entry)
	}
	return out
}

// Default is the settings of a machine that never ran the editor.
func Default() Settings {
	// The tabs of the last window come back by default, as FeatherPad's do:
	// the window the user left is the one they expect to find.
	return Settings{Toolbar: DefaultToolbar(), GuideColumn: 80, DefaultEncoding: "UTF-8", DefaultLineEnding: "system", AutoSyntax: true, FontSize: 13, LineHeight: 1.5, TabSize: 4, ResumeSession: true, LineNumbers: true, SideWidth: 220, KeepUnsaved: true}
}

// Limits the numbers of the settings are kept within: a hand-edited file
// may say anything, and the window clamps rather than refusing to start.
const (
	MinFontSize   = 6
	MaxFontSize   = 48
	MinLineHeight = 0.8
	MaxLineHeight = 4
	MinTabSize    = 1
	MaxTabSize    = 16
	// The file tree keeps two levels of names in view at its narrowest, and
	// leaves the text most of the window at its widest.
	MinSideWidth float32 = 120
	MaxSideWidth float32 = 800
	// A periodic save may be off, or an hour apart at most: an editor that
	// writes a file the user is not looking at should not be in a hurry.
	MinAutoSaveMinutes = 0
	MaxAutoSaveMinutes = 60
)

// Parse reads legacy settings.json. A file that is not JSON, or says a field of
// the wrong type, is an error; a field that is out of range is clamped by
// Validate.
func Parse(data []byte) (Settings, error) {
	s := Default()
	if err := json.Unmarshal(data, &s); err != nil {
		return Default(), err
	}
	return s, nil
}

// Marshal writes the settings as the file holds them, one field per line
// and a newline at the end.
func Marshal(s Settings) ([]byte, error) {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Validate clamps the settings to what the window can show, and says which
// fields it had to change, as "fontSize 90 → 48": the settings page and the
// log say the same sentence.
func Validate(s Settings) (Settings, []string) {
	var notes []string
	clamp := func(name string, v, lo, hi float64, set func(float64)) {
		w := v
		switch {
		case v != v: // a hand-edited file may spell a number as NaN
			w = lo
		case v < lo:
			w = lo
		case v > hi:
			w = hi
		default:
			return
		}
		notes = append(notes, fmt.Sprintf("%s %v → %v", name, v, w))
		set(w)
	}
	if s.Toolbar.IconSize == 0 && s.Toolbar.Buttons == nil {
		s.Toolbar = DefaultToolbar()
	}
	clamp("toolbar.icon_size", float64(s.Toolbar.IconSize), 16, 32, func(v float64) { s.Toolbar.IconSize = int(v) })
	if _, ok := codec.Named(s.DefaultEncoding); !ok {
		if s.DefaultEncoding != "" {
			notes = append(notes, fmt.Sprintf("files.default_encoding %q → UTF-8", s.DefaultEncoding))
		}
		s.DefaultEncoding = string(codec.UTF8)
	}
	switch s.DefaultLineEnding {
	case "system", "lf", "crlf":
	default:
		if s.DefaultLineEnding != "" {
			notes = append(notes, fmt.Sprintf("files.default_line_ending %q → system", s.DefaultLineEnding))
		}
		s.DefaultLineEnding = "system"
	}
	if s.GuideColumn == 0 {
		s.GuideColumn = 80
	}
	clamp("editor.guide_column", float64(s.GuideColumn), 1, 1000, func(v float64) { s.GuideColumn = int(v) })
	s.FontFamily = strings.TrimSpace(s.FontFamily)
	clamp("fontSize", float64(s.FontSize), MinFontSize, MaxFontSize, func(v float64) { s.FontSize = float32(v) })
	clamp("lineHeight", float64(s.LineHeight), MinLineHeight, MaxLineHeight, func(v float64) { s.LineHeight = float32(v) })
	clamp("tabSize", float64(s.TabSize), MinTabSize, MaxTabSize, func(v float64) { s.TabSize = int(v) })
	clamp("sideWidth", float64(s.SideWidth), float64(MinSideWidth), float64(MaxSideWidth),
		func(v float64) { s.SideWidth = float32(v) })
	clamp("autoSaveMinutes", float64(s.AutoSaveMinutes), MinAutoSaveMinutes, MaxAutoSaveMinutes,
		func(v float64) { s.AutoSaveMinutes = int(v) })
	switch s.Theme {
	case "", "light", "dark":
	default:
		notes = append(notes, fmt.Sprintf("theme %q → \"\"", s.Theme))
		s.Theme = ""
	}
	s.Search = normalizeSearch(s.Search)
	s.SearchFindHistory = cleanHistory(s.SearchFindHistory)
	s.SearchReplaceHistory = cleanHistory(s.SearchReplaceHistory)
	return s, notes
}

// normalizeSearch drops the options that cannot work together: a regular
// expression wins over wildcards and backslash transformation.
func normalizeSearch(s SearchSettings) SearchSettings {
	if s.Regexp {
		s.TransformBackslashes = false
		s.Wildcard = false
	}
	return s
}

func cleanHistory(history []string) []string {
	var out []string
	for _, value := range history {
		if value == "" || utf8.RuneCountInString(value) > MaxSearchHistoryRunes {
			continue
		}
		found := false
		for _, kept := range out {
			if kept == value {
				found = true
				break
			}
		}
		if found {
			continue
		}
		if len(out) == MaxSearchHistory {
			break
		}
		out = append(out, value)
	}
	return out
}

// Note joins what Validate changed into one line, "" when it changed
// nothing.
func Note(notes []string) string { return strings.Join(notes, ", ") }
