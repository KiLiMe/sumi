package ui

import (
	"github.com/vivaui/viva/gfx"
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
			label := i18n.T("settingsSearch")
			ui.TextField(s.SettingsQuery, label, label).AutoFocus().FillWidth()
			ui.Key(*s.SettingsQuery)
			ui.Scroll().Grow(1).FillWidth().Scrollbars().Children(func() {
				ui.Column().FillWidth().Gap(4).PadX(12).Children(func() {
					if len(s.SettingsRows) == 0 {
						ui.Text(i18n.T("settingsNoMatches")).Color(t.MutedForeground).Pad(10)
					}
					lastGroup := ""
					for _, row := range s.SettingsRows {
						if row.Group != "" && row.Group != lastGroup {
							lastGroup = row.Group
							ui.Text(row.Group).FontSize(12).Bold().Color(t.Primary).PadTop(8).PadBottom(2)
						}
						ui.Key(row.Name)
						settingLine(row, acts)
						if row.Invalid {
							ui.Text(i18n.T("numberRange") + " " + row.Hint).FontSize(12).Color(t.Danger).PadX(8)
						}
						if row.Name == "fontFamily" {
							if row.Loading {
								ui.Text(i18n.T("fontsLoading")).FontSize(12).Color(t.MutedForeground)
							} else {
								face := gfx.MonoSystem
								if *row.Text != "" {
									face = gfx.MonoFamily(*row.Text)
								}
								ui.Text(i18n.T("fontPreview") + "   Aa Bb  0O  1Il  { }  =>").MonoFace(face).FontSize(s.PreviewSize).Color(t.Foreground).FillWidth().Ellipsis().PadX(8)
							}
						}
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
			acts.Do("settingsDone")
		}
	})
}

// settingLine draws one field of the settings page and binds it directly to
// the setting it changes: the app applies what moved on the next frame.
func settingLine(row SettingRow, acts Actions) {
	t := *ui.PageTheme()
	ui.Row().FillWidth().Height(44).PadX(8).Items(ui.Center).Gap(6).Children(func() {
		ui.Text(row.Label).FontSize(13).Color(t.Foreground).Grow(1).Ellipsis().EllipsisTooltip(true)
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
			step := func(mark, key, dir string) {
				label := i18n.T(key)
				if ui.Button(label).Ghost().IconOnly().Width(28).Height(28).Pad(0).Tooltip(label).Children(func() { ui.Text(mark).FontSize(16).Color(t.Foreground) }).Clicked() {
					acts.Do("setting:" + row.Name + ":" + dir)
				}
			}
			step("−", "settingDecrease", "-1")
			if ui.TextField(row.Text, row.Label, row.Hint).Width(74).Invalid(row.Invalid).Tooltip(row.Hint).Submitted() {
				acts.Do("setting:" + row.Name + ":apply")
			}
			step("+", "settingIncrease", "1")
		}
		label := i18n.T("resetSetting")
		if ui.Button(label).Ghost().IconOnly().Width(26).Height(26).Tooltip(label).Children(func() { ui.Text("↺").FontSize(16).Color(t.MutedForeground) }).Clicked() {
			acts.Do("setting:" + row.Name + ":default")
		}
	})
}
