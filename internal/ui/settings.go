package ui

import (
	"strconv"

	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

// settingsPage is the settings as a modal over the window: a line per field
// of settings.json, named in the language of the window, and the file they
// are kept in.
func settingsPage(s State, acts Actions) {
	t := *ui.PageTheme()
	ui.Modal(s.SettingsOpen, i18n.T("settingsTitle"), ui.ModalSpec{Width: 620, Height: 600}, func() {
		ui.Column().FillWidth().FillHeight().Children(func() {
			ui.Scroll().Grow(1).FillWidth().Children(func() {
				ui.Column().FillWidth().Gap(4).PadX(12).Children(func() {
					lastGroup := ""
					for _, row := range s.SettingsRows {
						if row.Group != "" && row.Group != lastGroup {
							lastGroup = row.Group
							ui.Text(row.Group).FontSize(12).Bold().Color(t.Primary).PadTop(8).PadBottom(2)
						}
						settingLine(row, acts)
					}
					if s.SettingsFile != "" {
						ui.Text(i18n.T("settingFileLabel") + " " + s.SettingsFile).
							FontSize(11).Color(t.MutedForeground).Ellipsis().PadTop(8)
					}
				})
			})
		})
	}, func() {
		if s.SettingsFile != "" {
			if ui.Button(i18n.T("openSettingsFile")).Outline().Clicked() {
				acts.Do("openSettingsFile")
			}
			if ui.Button(i18n.T("copySettingsPath")).Outline().Clicked() {
				acts.Do("copySettingsPath")
			}
		}
		if ui.Button(i18n.T("settingsDone")).Clicked() {
			*s.SettingsOpen = false
		}
	})
}

// settingLine draws one field of the settings page and binds it directly to
// the setting it changes: the app applies what moved on the next frame.
func settingLine(row SettingRow, acts Actions) {
	t := *ui.PageTheme()
	ui.Row().FillWidth().Height(44).PadX(8).Items(ui.Center).Gap(12).Children(func() {
		ui.Text(row.Label).FontSize(13).Color(t.Foreground).Grow(1).Ellipsis()
		switch row.Kind {
		case SettingSwitch:
			ui.Switch(row.Bool, row.Label)
		case SettingChoice:
			options := row.Options
			labels := row.OptionLabels
			ui.Select(row.Text, options, func(v string) string {
				for i, o := range options {
					if o == v && i < len(labels) {
						return labels[i]
					}
				}
				return v
			}).Width(210).Label(row.Label)
		case SettingNumber:
			if ui.Button("−").Outline().Small().Label(i18n.T("settingDecrease")).Clicked() {
				acts.Do("setting:" + row.Name + ":-1")
			}
			ui.Text(row.Value).FontSize(12).Width(68).TextCenter().Color(t.Foreground)
			if ui.Button("+").Outline().Small().Label(i18n.T("settingIncrease")).Clicked() {
				acts.Do("setting:" + row.Name + ":1")
			}
		}
	})
}

// dialogModal is the question over the window, answered by one of its
// buttons or dismissed as a cancel.
func dialogModal(s State, acts Actions) {
	d := s.Dialog
	ui.Modal(s.DialogOpen, d.Title, ui.ModalSpec{Description: d.Message, Width: 480, NoClose: true}, nil, func() {
		for i, b := range d.Buttons {
			var btn ui.Box
			switch {
			case b.Danger:
				btn = ui.Button(b.Label).Danger()
			case b.Primary:
				btn = ui.Button(b.Label)
			default:
				btn = ui.Button(b.Label).Outline()
			}
			if btn.Clicked() {
				acts.Do("dialog:" + strconv.Itoa(i))
			}
		}
	})
}
