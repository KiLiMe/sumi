package ui

import (
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
	"sumi/internal/languages"
)

type SyntaxStyle struct {
	Color  gfx.Color
	Italic bool
}
type SyntaxStyles [languages.Meta + 1]SyntaxStyle

var styleLabels = [...]string{
	languages.Keyword:  "syntaxKeyword",
	languages.Type:     "syntaxType",
	languages.Constant: "syntaxConstant",
	languages.Function: "syntaxFunction",
	languages.String:   "syntaxString",
	languages.Number:   "syntaxNumber",
	languages.Comment:  "syntaxComment",
	languages.Operator: "syntaxOperator",
	languages.Property: "syntaxProperty",
	languages.Heading:  "syntaxHeading",
	languages.Add:      "syntaxAdd",
	languages.Remove:   "syntaxRemove",
	languages.Meta:     "syntaxMeta",
}

func (styles *SyntaxStyles) Defaults(dark bool) {
	p := paletteFor(dark)
	for k := languages.Keyword; k <= languages.Meta; k++ {
		styles[k] = SyntaxStyle{p.color(k), k == languages.Comment}
	}
}

func (styles *SyntaxStyles) Normalize(dark bool) {
	var defaults SyntaxStyles
	defaults.Defaults(dark)
	for k, s := range styles {
		c := s.Color
		if c.Alpha != 1 || c.Red < 0 || c.Red > 1 || c.Blue < 0 || c.Blue > 1 || c.Green < 0 || c.Green > 1 {
			styles[k] = defaults[k]
		}
	}
	styles[languages.Plain] = SyntaxStyle{}
}

func (styles *SyntaxStyles) highlight(language, line string, dst []components.CodeEditorRun) []components.CodeEditorRun {
	ini := strings.EqualFold(language, "INI") || strings.EqualFold(language, "properties")
	if ini {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") && len(trimmed) >= 3 {
			start := len(line) - len(strings.TrimLeft(line, " \t"))
			return append(dst, components.CodeEditorRun{Start: start, End: len(line), Color: gfx.RGB(20, 20, 20), Weight: gfx.WeightBold})
		}
	}
	spans := languages.Highlight(language, line)
	if ini {
		plain := gfx.RGB(20, 20, 20)
		property := gfx.RGB(176, 96, 0)
		at := 0
		for _, sp := range spans {
			if sp.Start > at {
				dst = append(dst, components.CodeEditorRun{Start: at, End: sp.Start, Color: plain})
			}
			color := plain
			if sp.Kind == languages.Property {
				color = property
			}
			dst = append(dst, components.CodeEditorRun{Start: sp.Start, End: sp.End, Color: color})
			at = sp.End
		}
		if at < len(line) {
			dst = append(dst, components.CodeEditorRun{Start: at, End: len(line), Color: plain})
		}
		return dst
	}
	for _, sp := range spans {
		s := styles[sp.Kind]
		if s.Color.Alpha != 0 {
			dst = append(dst, components.CodeEditorRun{Start: sp.Start, End: sp.End, Color: s.Color, Italic: s.Italic})
		}
	}
	return dst
}

type SyntaxStyleDialog struct {
	Styles               SyntaxStyles
	Dark, Common, Recent bool
	pickers              [languages.Meta + 1]ui.ColorPickerState
}

func (d *SyntaxStyleDialog) draw(acts Actions) {
	open := false
	for i := range d.pickers {
		open = open || d.pickers[i].Open()
	}
	if !open && ui.Shortcut(0, "escape") {
		acts.Do("syntaxCancel")
		return
	}
	theme := "syntaxStyleLight"
	if d.Dark {
		theme = "syntaxStyleDark"
	}
	ui.Column().Fill().Pad(16).Gap(12).Children(func() {
		ui.Row().FillWidth().Items(ui.Center).Children(func() {
			ui.Text(i18n.T(theme)).Grow(1)
			if ui.Button(i18n.T("syntaxStyleReset")).Outline().Clicked() {
				d.Styles.Defaults(d.Dark)
			}
		})
		ui.Row().FillWidth().Gap(24).Children(func() {
			for _, start := range []languages.Kind{languages.Keyword, languages.Operator} {
				ui.Column().Grow(1).Gap(8).Children(func() {
					for k := start; k < start+7 && k <= languages.Meta; k++ {
						label := i18n.T(styleLabels[k])
						style := &d.Styles[k]
						ui.Key(styleLabels[k])
						ui.Row().FillWidth().Gap(8).Items(ui.Center).Children(func() {
							ui.ColorPicker(&d.pickers[k], &style.Color, label)
							ui.Text(label).Grow(1).Color(style.Color)
							ui.Checkbox(&style.Italic, i18n.T("syntaxItalic"))
						})
					}
				})
			}
		})
		ui.Checkbox(&d.Common, i18n.T("syntaxShowCommon"))
		ui.Checkbox(&d.Recent, i18n.T("syntaxShowRecent"))
		ui.Row().Grow(1)
		ui.Row().FillWidth().Gap(8).Children(func() {
			ui.Row().Grow(1)
			if ui.Button(i18n.T("ok")).Clicked() {
				acts.Do("syntaxApply")
			}
			if ui.Button(i18n.T("cancel")).Outline().Clicked() {
				acts.Do("syntaxCancel")
			}
		})
	})
}
