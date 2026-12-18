package ui

import (
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

// sidePaneView draws the file tree beside the editor: a row per file and
// folder, the folders that are opened followed by what is in them. A press on
// a row goes back to the app through the dispatcher the menu uses, so the
// tree and the menu cannot drift apart, and which rows are open stays the
// app's.
func sidePaneView(m *Model, s State, acts Actions) {
	side := s.Side
	t := *ui.PageTheme()
	width := side.Split.Pos
	if width <= 0 {
		width = 220
	}
	ui.Column().Width(width).FillHeight().Background(t.Card).Children(func() {
		if side.Title == "" {
			ui.Column().Pad(12).Gap(8).Children(func() {
				ui.Text(i18n.T("sideNoFolder")).FontSize(11).Color(t.MutedForeground)
				if ui.Button(i18n.T("openFolder")).Outline().Small().Clicked() {
					acts.Do("openFolder")
				}
			})
			return
		}
		ui.Row().FillWidth().Items(ui.Center).Height(32).PadX(5).Children(func() {
			ui.Text(side.Title).FontSize(12).Bold().Color(t.Foreground).Grow(1).Ellipsis().EllipsisTooltip(true).PadLeft(5)
			toolButton(t, ReloadFile, i18n.T("refreshSide"), "F5", false, func() { acts.Do("refreshSide") })
			toolButton(t, collapseIcon, i18n.T("collapseSide"), "", false, func() { acts.Do("collapseSide") })
		})
		ui.Scroll().Grow(1).FillWidth().Children(func() {
			ui.Column().FillWidth().Pad(4).Gap(1).Children(func() {
				for _, item := range side.Rows {
					ui.Key(item.Path)
					arrow := "  "
					if item.Dir {
						arrow = "▸"
						if item.Open {
							arrow = "▾"
						}
					}
					color := t.Foreground
					if item.Dir {
						color = t.MutedForeground
					}
					if item.Active {
						color = t.Primary
					}
					pad := 6 + 14*float32(item.Depth)
					btn := ui.ButtonBase(item.Name).FillWidth().Height(24).Radius(4).
						PadLeft(pad).PadRight(6).Label(item.Name).Tooltip(item.Path).Children(func() {
						ui.Row().FillWidth().Items(ui.Center).Gap(4).Children(func() {
							ui.Text(arrow).FontSize(10).Width(12).Color(t.MutedForeground)
							ui.Text(item.Name).FontSize(12).Color(color).Ellipsis()
						})
					})
					if item.Active {
						btn = btn.Background(t.Accent)
					} else {
						btn = btn.Hover(ui.Look{}.Background(t.Hover))
					}
					ui.ContextMenu(btn, func(menu *ui.MenuItems) {
						command := func(label, id string) {
							if menu.Item(i18n.T(label)).Clicked() {
								acts.Do(id + ":" + item.Path)
							}
						}
						command("copyName", "sideCopyName")
						command("copyPath", "sideCopyPath")
						command("copyRelative", "sideCopyRelative")
						menu.Separator()
						if item.Dir {
							command("showFolder", "sideShowFolder")
						} else {
							command("revealFile", "sideReveal")
						}
						if menu.Item(i18n.T("refreshSide")).Clicked() {
							acts.Do("refreshSide")
						}
					})
					if btn.Clicked() {
						acts.Do("sideRow:" + item.Path)
					}
				}
			})
		})
	})
}
