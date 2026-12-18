package ui

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

type FontDialog struct{ Family, Size string }

func (f *FontDialog) Draw(names, labels []string, size float32, valid, loading bool, acts Actions) {
	t := ui.PageTheme()
	if ui.Shortcut(0, "escape") {
		acts.Do("fontClose")
		return
	}
	ui.Column().Fill().Background(t.Background).Pad(16).Gap(10).Children(func() {
		ui.Row().FillWidth().Items(ui.Center).Gap(8).Children(func() {
			label := i18n.T("settingFontFamily")
			ui.Text(label).Width(82)
			ui.Select(&f.Family, names, func(v string) string {
				for i, n := range names {
					if n == v {
						return labels[i]
					}
				}
				return v
			}).Grow(1).Label(label)
		})
		ui.Row().FillWidth().Items(ui.Center).Gap(8).Children(func() {
			label := i18n.T("settingFontSize")
			ui.Text(label).Width(82)
			if ui.TextField(&f.Size, label, "6–48").Width(90).Invalid(!valid).OnKey(func(e gfx.KeyEvent) gfx.EventResult {
				if !e.Release && e.Key == gfx.KeyEscape {
					acts.Do("fontClose")
					return gfx.EventResult{Handled: true}
				}
				return gfx.EventResult{}
			}).Submitted() && valid {
				acts.Do("fontApply")
			}
			if !valid {
				ui.Text("6–48").Color(t.Danger)
			} else if loading {
				ui.Text(i18n.T("fontsLoading")).FontSize(12)
			}
		})
		face := gfx.MonoSystem
		if f.Family != "" {
			face = gfx.MonoFamily(f.Family)
		}
		ui.Row().Grow(1).FillWidth().Background(t.Card).Radius(5).Center().Clip().Children(func() { ui.Text("Aa Bb 0O 1Il { } =>").MonoFace(face).FontSize(size) })
		ui.Row().FillWidth().Gap(8).Children(func() {
			ui.Row().Grow(1)
			if ui.Button(i18n.T("cancel")).Outline().Clicked() {
				acts.Do("fontClose")
			}
			if ui.Button(i18n.T("ok")).Disabled(!valid).Clicked() {
				acts.Do("fontApply")
			}
		})
	})
}
