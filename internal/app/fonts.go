package app

import (
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"

	"sumi/internal/i18n"
	"sumi/internal/store"
)

// fontNames lists the monospaced families the editor can use, sorted by
// name without regard to case. The list is made once: a font installed
// while the app runs shows after a restart, as mygo's family list does.
var fontNames = sync.OnceValue(func() []string {
	var names []string
	for _, f := range ui.FontFamilies() {
		if f.Monospaced {
			names = append(names, f.Name)
		}
	}
	slices.SortStableFunc(names, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return names
})

// fontFamilyChoices are the values the font family line steps through: the
// system's monospaced font as "", then the installed ones. A family the
// settings keep but the machine no longer has stays in the list, so the
// line shows what the file says rather than quietly choosing another font.
func fontFamilyChoices(s store.Settings) []string {
	choices := append([]string{""}, fontNames()...)
	if s.FontFamily != "" && !slices.Contains(choices, s.FontFamily) {
		choices = append(choices, s.FontFamily)
	}
	return choices
}

// fontFamilyName is the family as the settings page shows it.
func fontFamilyName(s store.Settings) string {
	if s.FontFamily == "" {
		return i18n.T("settingSystemMonospace")
	}
	return s.FontFamily
}
