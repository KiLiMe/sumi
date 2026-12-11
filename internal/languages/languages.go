// Package languages is the languages the editor highlights: mygo's, plus
// the INI family, which mygo folds into TOML.
package languages

import (
	"path"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui/editor"
)

// ini is the language of INI files. mygo maps .ini and its relatives to
// TOML because both use [tables] and key=value; INI also assigns with :
// and comments with ; and !, which TOML's highlighter does not color.
var ini = &editor.Language{
	Name:        "INI",
	Extensions:  []string{".ini", ".inf", ".reg", ".properties", ".editorconfig"},
	Filenames:   []string{".gitconfig"},
	LineComment: ";",
	WordChars:   "-._",
	TabSize:     4,
	Tokenizer:   editor.TokenizerFunc(tokenizeINI),
}

var all = sync.OnceValue(func() []*editor.Language {
	base := editor.Languages()
	out := make([]*editor.Language, 0, len(base)+1)
	inserted := false
	for _, l := range base {
		if strings.EqualFold(l.Name, ini.Name) {
			continue
		}
		out = append(out, l)
		if !inserted && l.Name == "TOML" {
			out = append(out, ini)
			inserted = true
		}
	}
	if !inserted {
		out = append(out, ini)
	}
	return out
})

// All lists the languages, with INI after TOML.
func All() []*editor.Language { return all() }

// ForText returns the language of a file by its name, as For does, else by
// its first line: INI's names are sumi's, so mygo's .ini-to-TOML alias never
// gets the last word.
func ForText(filename, text string) *editor.Language {
	if l := For(filename); l != nil {
		return l
	}
	return editor.LanguageForText(filename, text)
}

// For returns the language of a file by its name, nil when sumi knows none
// for it.
func For(filename string) *editor.Language {
	base := path.Base(strings.ReplaceAll(filename, "\\", "/"))
	ext := strings.ToLower(path.Ext(base))
	for _, e := range ini.Extensions {
		if e == ext {
			return ini
		}
	}
	for _, f := range ini.Filenames {
		if f == base {
			return ini
		}
	}
	return nil
}

// Named returns the language named name, as the menus and a Markdown fence
// name it, ignoring case and usual aliases. INI is checked before mygo's
// aliases, where "ini" means TOML.
func Named(name string) *editor.Language {
	if strings.EqualFold(strings.TrimSpace(name), ini.Name) {
		return ini
	}
	return editor.LanguageNamed(name)
}
