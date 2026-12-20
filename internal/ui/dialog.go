package ui

import (
	"strconv"

	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

// dialogModal is the question over the window, answered by one of its
// buttons or dismissed as a cancel.
func dialogModal(s State, acts Actions) {
	d := s.Dialog
	spec := ui.ModalSpec{Description: d.Message, Width: 480, NoClose: true}
	var body func()
	selected := len(d.Choices) == 0
	if len(d.Fields) > 0 {
		body = func() {
			ui.Column().FillWidth().Gap(6).Children(func() {
				for i := range d.Fields {
					f := &d.Fields[i]
					ui.Key(f.Label)
					ui.Text(f.Label).FontSize(12)
					field := ui.TextField(&f.Value, f.Label, "").FillWidth()
					if i == 0 {
						field = field.AutoFocus()
					}
					if field.Submitted() {
						acts.Do("dialog:0")
					}
				}
			})
		}
	} else if len(d.Choices) > 0 || d.CanKeepDrafts {
		if len(d.Choices) > 0 {
			spec.Height = min(480, 250+float32(len(d.Choices))*34)
			spec.Width = 580
		}
		body = func() {
			if len(d.Choices) > 0 {
				ui.Scroll().Grow(1).FillWidth().AlwaysScrollbars().MarginBottom(6).Children(func() {
					for i := range d.Choices {
						c := &d.Choices[i]
						ui.Key(strconv.Itoa(i))
						ui.Row().FillWidth().Height(34).Gap(8).Items(ui.Center).Children(func() {
							ui.Checkbox(&c.Save, c.Title).MaxWidth(205).Clip()
							selected = selected || c.Save
							ui.Text(c.Path).Grow(1).Ellipsis().EllipsisTooltip(true).FontSize(11).Color(ui.PageTheme().MutedForeground)
						})
					}
				})
			}
			if d.CanKeepDrafts {
				ui.Key("keep-drafts-exit")
				if ui.Button(i18n.T("keepDraftsExit")).Outline().Small().Clicked() {
					acts.Do("dialog:keepDrafts")
				}
			}
		}
	}
	ui.Modal(s.DialogOpen, d.Title, spec, body, func() {
		for i, b := range d.Buttons {
			ui.Key("dialog-button-" + strconv.Itoa(i))
			var btn ui.Box
			switch {
			case b.Danger:
				btn = ui.Button(b.Label).Outline()
			case b.Primary:
				btn = ui.Button(b.Label).Disabled(!selected)
				if len(d.Choices) > 0 || d.CanKeepDrafts {
					btn = btn.AutoFocus()
				}
			default:
				btn = ui.Button(b.Label).Outline()
			}
			if btn.Clicked() {
				acts.Do("dialog:" + strconv.Itoa(i))
			}
		}
	})
}
