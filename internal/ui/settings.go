package ui

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

type SettingsState struct {
	SettingsRows  []SettingRow
	SettingsQuery *string
	PreviewSize   float32
	SettingsFile  string
	Group         *string
}

func settingsFieldKey(acts Actions) func(gfx.KeyEvent) gfx.EventResult {
	return func(ev gfx.KeyEvent) gfx.EventResult {
		if !ev.Release && ev.Key == gfx.KeyEscape {
			acts.Do("settingsClose")
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{}
	}
}

func SettingsPage(s SettingsState, acts Actions) {
	t := *ui.PageTheme()
	if ui.Shortcut(0, "escape") {
		acts.Do("settingsClose")
		return
	}
	ui.Column().Fill().Background(t.Background).Pad(12).Gap(10).Children(func() {
		label := i18n.T("settingsSearch")
		ui.TextField(s.SettingsQuery, label, label).OnKey(settingsFieldKey(acts)).AutoFocus().FillWidth()
		ui.Row().FillWidth().Height(ui.PageBounds().Height - 108).Gap(8).Children(func() {
			if *s.SettingsQuery == "" {
				ui.Column().Width(min(166, ui.PageBounds().Width/4)).Gap(3).Children(func() {
					for _, key := range []string{"settingsAppearance", "settingsEditor", "settingsFiles"} {
						label := i18n.T(key)
						b := ui.Button(label).Ghost().FillWidth().PadX(6).Tooltip(label)
						if *s.Group == key {
							b = b.Background(t.Accent)
						}
						if b.Clicked() {
							*s.Group = key
						}
					}
				})
				ui.Column().Width(1).FillHeight().Background(t.Border)
			}
			ui.Key(*s.Group + ":" + *s.SettingsQuery)
			ui.Scroll().Grow(1).FillHeight().Scrollbars().Children(func() {
				ui.Column().FillWidth().Gap(4).PadX(4).Children(func() {
					if len(s.SettingsRows) == 0 {
						ui.Text(i18n.T("settingsNoMatches")).Color(t.MutedForeground).Pad(10)
					}
					lastGroup := ""
					for _, row := range s.SettingsRows {
						if *s.SettingsQuery != "" && row.Group != "" && row.Group != lastGroup {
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
		ui.Row().FillWidth().Items(ui.Center).Gap(8).Children(func() {
			if s.SettingsFile != "" {
				if ui.Button(i18n.T("openSettingsFile")).Outline().Clicked() {
					acts.Do("openSettingsFile")
				}
				if ui.Button(i18n.T("copySettingsPath")).Outline().Clicked() {
					acts.Do("copySettingsPath")
				}
			}
			ui.Row().Grow(1)
			if ui.Button(i18n.T("settingsDone")).Clicked() {
				acts.Do("settingsDone")
			}
		})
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
			}).Width(min(210, ui.PageBounds().Width/3)).Label(row.Label)
		case SettingNumber:
			step := func(mark, key, dir string) {
				label := i18n.T(key)
				if ui.Button(label).Ghost().IconOnly().Width(28).Height(28).Pad(0).Tooltip(label).Children(func() { ui.Text(mark).FontSize(16).Color(t.Foreground) }).Clicked() {
					acts.Do("setting:" + row.Name + ":" + dir)
				}
			}
			step("−", "settingDecrease", "-1")
			if ui.TextField(row.Text, row.Label, row.Hint).OnKey(settingsFieldKey(acts)).Width(74).Invalid(row.Invalid).Tooltip(row.Hint).Submitted() {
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
