package app

import (
	"strings"

	"github.com/vivaui/viva/text"

	"sumi/internal/store"
)

type indentStyle struct {
	hard  bool
	width int
}

func (t *tab) tabWidth(settings store.Settings) int {
	if t.indent.width != 0 {
		return t.indent.width
	}
	return settings.TabSize
}

func (t *tab) detectIndent(settings store.Settings) indentStyle {
	fallback := indentStyle{hard: settings.HardTabs}
	if !settings.DetectIndent || t.path == "" {
		return fallback
	}
	value := t.doc.String()
	hard, width := text.DetectIndent(value)
	if hard {
		return indentStyle{hard: true}
	}
	if width == 4 && !hasFourSpaceStep(value) {
		return fallback
	}
	return indentStyle{width: width}
}

// Viva also returns four when no step wins. Check for a real four-space
// increase within the same sample, ignoring blank lines as Viva does.
func hasFourSpaceStep(value string) bool {
	value = value[:min(len(value), 256<<10)]
	previous := 0
	for lines := 0; lines < 4000 && value != ""; lines++ {
		var line string
		line, value, _ = strings.Cut(value, "\n")
		if strings.TrimLeft(line, " \t") == "" {
			continue
		}
		spaces := len(line) - len(strings.TrimLeft(line, " "))
		if spaces-previous == 4 {
			return true
		}
		previous = spaces
	}
	return false
}
