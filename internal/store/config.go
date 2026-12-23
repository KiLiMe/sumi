package store

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/pelletier/go-toml/v2"

	"sumi/internal/languages"
)

// Only user preferences belong in the hand-edited file. In particular, moving
// a window or remembering a search must not dirty an open config buffer.
type config struct {
	Toolbar    Toolbar `toml:"toolbar"`
	Appearance struct {
		HideMenu   bool   `toml:"hide_menu"`
		HideStatus bool   `toml:"hide_status"`
		Theme      string `toml:"theme" comment:"system, light, dark"`
		Language   string `toml:"language" comment:"system, zh-Hans, en"`
	} `toml:"appearance"`
	Font struct {
		Family     string  `toml:"family" comment:"Leave empty for the system monospace font."`
		Size       float32 `toml:"size" comment:"6 to 48"`
		LineHeight float32 `toml:"line_height" comment:"0.8 to 4"`
	} `toml:"font"`
	Editor struct {
		HideOccurrences bool `toml:"hide_occurrences"`
		IndentGuides    bool `toml:"indent_guides"`
		ShowEOL         bool `toml:"show_eol"`
		WrapSymbols     bool `toml:"wrap_symbols"`
		ColumnGuide     bool `toml:"column_guide"`
		ChangeHistory   bool `toml:"change_history"`
		AutoComplete    bool `toml:"auto_complete"`
		GuideColumn     int  `toml:"guide_column" comment:"Guide position, 1 to 1000 columns."`

		DefaultSyntax  string `toml:"default_syntax" comment:"New documents. Leave empty for plain text."`
		AutoSyntax     bool   `toml:"auto_syntax" comment:"Detect syntax by filename, shebang and content."`
		TabSize        int    `toml:"tab_size" comment:"1 to 16 columns"`
		HardTabs       bool   `toml:"hard_tabs" comment:"Insert a tab instead of spaces."`
		DetectIndent   bool   `toml:"detect_indent" comment:"Use indentation detected in existing files."`
		Wrap           bool   `toml:"wrap"`
		LineNumbers    bool   `toml:"line_numbers"`
		ShowWhitespace bool   `toml:"show_whitespace"`
	} `toml:"editor"`
	Files struct {
		DefaultEncoding        string `toml:"default_encoding" comment:"New documents only. Use the encoding name, e.g. UTF-8 BOM."`
		DefaultLineEnding      string `toml:"default_line_ending" comment:"New documents only: system, lf, crlf."`
		TrimTrailingWhitespace bool   `toml:"trim_trailing_whitespace" comment:"Remove trailing spaces and tabs on save."`
		InsertFinalNewline     bool   `toml:"insert_final_newline" comment:"Terminate nonempty files on save."`
		ResumeSession          bool   `toml:"resume_session"`
		KeepUnsaved            bool   `toml:"keep_unsaved" comment:"Disabling recovery removes existing drafts."`
		BackupOnSave           bool   `toml:"backup_on_save"`
		AutoSaveMinutes        int    `toml:"auto_save_minutes" comment:"0 disables automatic saving. Otherwise use 1 to 60 minutes."`
	} `toml:"files"`
	Search SearchSettings `toml:"search" comment:"Regular expressions disable wildcard search and escape conversion."`
}

func preferences(s Settings) config {
	var c config
	c.Editor.HideOccurrences = s.HideOccurrences
	c.Toolbar = s.Toolbar
	c.Appearance.HideMenu, c.Appearance.HideStatus = s.HideMenu, s.HideStatus
	c.Appearance.Theme = s.Theme
	if s.Theme == "" {
		c.Appearance.Theme = "system"
	}
	c.Appearance.Language = s.Language
	if s.Language == "" {
		c.Appearance.Language = "system"
	}
	c.Font.Family, c.Font.Size, c.Font.LineHeight = s.FontFamily, s.FontSize, s.LineHeight
	c.Editor.IndentGuides = s.IndentGuides
	c.Editor.ShowEOL = s.ShowEOL
	c.Editor.WrapSymbols = s.WrapSymbols
	c.Editor.ColumnGuide = s.ColumnGuide
	c.Editor.ChangeHistory = s.ChangeHistory
	c.Editor.AutoComplete = s.AutoComplete
	c.Editor.GuideColumn = s.GuideColumn
	c.Editor.DefaultSyntax, c.Editor.AutoSyntax = s.DefaultSyntax, s.AutoSyntax
	c.Editor.HardTabs, c.Editor.DetectIndent = s.HardTabs, s.DetectIndent
	c.Files.DefaultEncoding, c.Files.DefaultLineEnding = s.DefaultEncoding, s.DefaultLineEnding
	c.Files.TrimTrailingWhitespace, c.Files.InsertFinalNewline = s.TrimTrailingWhitespace, s.InsertFinalNewline
	c.Editor.TabSize, c.Editor.Wrap = s.TabSize, s.Wrap
	c.Editor.LineNumbers, c.Editor.ShowWhitespace = s.LineNumbers, s.ShowWhitespace
	c.Files.ResumeSession, c.Files.KeepUnsaved = s.ResumeSession, s.KeepUnsaved
	c.Files.BackupOnSave, c.Files.AutoSaveMinutes = s.BackupOnSave, s.AutoSaveMinutes
	c.Search = s.Search
	return c
}

func ConfigText(s Settings) ([]byte, error) { return toml.Marshal(preferences(s)) }

// ParseConfig resets omitted preferences while retaining runtime state.
func ParseConfig(data []byte, s Settings) (Settings, error) {
	c := preferences(Default())
	if err := toml.NewDecoder(bytes.NewReader(data)).Decode(&c); err != nil {
		var e *toml.DecodeError
		if errors.As(err, &e) {
			row, col := e.Position()
			return s, fmt.Errorf("sumi.toml:%d:%d: %w", row, col, e)
		}
		return s, err
	}
	next := s
	next.HideOccurrences = c.Editor.HideOccurrences
	next.Toolbar = c.Toolbar
	next.HideMenu, next.HideStatus = c.Appearance.HideMenu, c.Appearance.HideStatus
	next.Theme, next.Language = c.Appearance.Theme, c.Appearance.Language
	if next.Theme == "system" {
		next.Theme = ""
	}
	if next.Language == "system" {
		next.Language = ""
	}
	if next.Language != "" && next.Language != "en" && next.Language != "zh-Hans" {
		return s, fmt.Errorf("sumi.toml: appearance.language: %q", next.Language)
	}
	next.FontFamily, next.FontSize, next.LineHeight = c.Font.Family, c.Font.Size, c.Font.LineHeight
	next.IndentGuides = c.Editor.IndentGuides
	next.ShowEOL = c.Editor.ShowEOL
	next.WrapSymbols = c.Editor.WrapSymbols
	next.ColumnGuide = c.Editor.ColumnGuide
	next.ChangeHistory = c.Editor.ChangeHistory
	next.AutoComplete = c.Editor.AutoComplete
	if c.Editor.GuideColumn == 0 {
		return s, fmt.Errorf("sumi.toml: editor.guide_column: 0")
	}
	next.GuideColumn = c.Editor.GuideColumn
	next.DefaultSyntax, next.AutoSyntax = c.Editor.DefaultSyntax, c.Editor.AutoSyntax
	if next.DefaultSyntax != "" {
		l := languages.Named(next.DefaultSyntax)
		if l == nil {
			return s, fmt.Errorf("sumi.toml: editor.default_syntax: %q", next.DefaultSyntax)
		}
		next.DefaultSyntax = l.Name
	}
	next.HardTabs, next.DetectIndent = c.Editor.HardTabs, c.Editor.DetectIndent
	next.DefaultEncoding, next.DefaultLineEnding = c.Files.DefaultEncoding, c.Files.DefaultLineEnding
	next.TrimTrailingWhitespace, next.InsertFinalNewline = c.Files.TrimTrailingWhitespace, c.Files.InsertFinalNewline
	next.TabSize, next.Wrap = c.Editor.TabSize, c.Editor.Wrap
	next.LineNumbers, next.ShowWhitespace = c.Editor.LineNumbers, c.Editor.ShowWhitespace
	next.ResumeSession, next.KeepUnsaved = c.Files.ResumeSession, c.Files.KeepUnsaved
	next.BackupOnSave, next.AutoSaveMinutes = c.Files.BackupOnSave, c.Files.AutoSaveMinutes
	next.Search = c.Search
	next, notes := Validate(next)
	if len(notes) > 0 {
		return s, fmt.Errorf("sumi.toml: %s", Note(notes))
	}
	return next, nil
}
