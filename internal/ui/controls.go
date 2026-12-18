package ui

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

// emptyHint fills the window while no file is open: the one thing to do
// next, with the key that does it.
func emptyHint(acts Actions) {
	t := *ui.PageTheme()
	ui.Column().Grow(1).FillWidth().Center().Gap(12).Children(func() {
		ui.Text(i18n.T("appName")).FontSize(20).Bold().Color(t.MutedForeground)
		ui.Text(i18n.F("emptyHint", map[string]any{"keys": "Ctrl+O"})).FontSize(12).Color(t.MutedForeground)
		if ui.Button(i18n.T("openFile")).Clicked() {
			acts.Do("openFile")
		}
	})
}

// PaletteItem is one thing the command palette offers.
type PaletteItem struct {
	Title    string
	Detail   string
	Disabled bool
}

// paletteModal is the command palette over the window: a query field and the
// items it keeps under it.
func paletteModal(s State, acts Actions) {
	t := *ui.PageTheme()
	ui.Modal(s.PaletteOpen, i18n.T("paletteTitle"), ui.ModalSpec{Width: 560}, func() {
		ui.Column().Gap(6).Children(func() {
			field := ui.TextField(s.PaletteQuery, i18n.T("paletteTitle"), i18n.T("palettePlaceholder")).
				FillWidth().NavigationKeys().AutoFocus().
				OnKey(func(ev gfx.KeyEvent) gfx.EventResult {
					handled := gfx.EventResult{Handled: true, Repaint: true}
					switch ev.Key {
					case gfx.KeyUp:
						acts.Do("paletteMove:-1")
					case gfx.KeyDown:
						acts.Do("paletteMove:1")
					case gfx.KeyPageUp:
						acts.Do("paletteMove:-8")
					case gfx.KeyPageDown:
						acts.Do("paletteMove:8")
					case gfx.KeyEnter:
						acts.Do("palettePick:" + fmt.Sprint(s.PaletteSelected))
					case gfx.KeyEscape:
						acts.Do("paletteClose")
					default:
						return gfx.EventResult{}
					}
					return handled
				})
			if field.Submitted() {
				acts.Do("palettePick:" + fmt.Sprint(s.PaletteSelected))
			}
			if len(s.PaletteItems) == 0 {
				ui.Text(i18n.T("paletteEmpty")).FontSize(13).Color(t.MutedForeground).Pad(8)
			} else {
				ui.Scroll().Height(360).Children(func() {
					for i, it := range s.PaletteItems {
						index, item := i, it
						ui.Key(item.Title)
						row := ui.ButtonBase(item.Title).FillWidth().Height(30).PadX(8).Radius(4).
							Disabled(item.Disabled).Children(func() {
							ui.Row().FillWidth().Items(ui.Center).Children(func() {
								title := item.Title
								if item.Disabled {
									title += ""
								}
								ui.Text(title).FontSize(13).Color(t.Foreground).Grow(1).Ellipsis()
								if item.Detail != "" {
									ui.Text(item.Detail).FontSize(11).Color(t.MutedForeground)
								}
							})
						})
						if index == s.PaletteSelected {
							row = row.Background(t.Accent)
						} else {
							row = row.Hover(ui.Look{}.Background(t.Hover))
						}
						if row.Clicked() {
							acts.Do("palettePick:" + fmt.Sprint(index))
						}
					}
				})
			}
			if s.PaletteHint != "" {
				ui.Text(s.PaletteHint).FontSize(11).Color(t.MutedForeground)
			}
		})
	}, nil)
}
