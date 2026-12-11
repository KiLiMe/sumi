package app

import (
	"slices"
	"sort"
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
	sort.SliceStable(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	return names
})

// fontFamilyOptions are the choices of the font family line: the system's
// monospaced font first, then the installed ones. A family the settings
// keep but the machine no longer has stays in the list, so the line shows
// what the file says rather than quietly choosing another font.
func fontFamilyOptions(s store.Settings) []string {
	options := append([]string{i18n.T("settingSystemMonospace")}, fontNames()...)
	if s.FontFamily != "" && !slices.Contains(options, s.FontFamily) {
		options = append(options, s.FontFamily)
	}
	return options
}
