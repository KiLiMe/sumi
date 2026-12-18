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
		ui.Text(side.Title).FontSize(11).Color(t.MutedForeground).PadSides(10, 8, 6, 8)
		ui.Scroll().Grow(1).FillWidth().Children(func() {
			ui.Column().FillWidth().Pad(4).Gap(1).Children(func() {
				for _, item := range side.Rows {
					row := item
					ui.Key(row.Path)
					arrow := "  "
					if row.Dir {
						arrow = "▸"
						if row.Open {
							arrow = "▾"
						}
					}
					color := t.Foreground
					if row.Dir {
						color = t.MutedForeground
					}
					if row.Active {
						color = t.Primary
					}
					pad := 6 + 14*float32(row.Depth)
					btn := ui.ButtonBase(row.Name).FillWidth().Height(24).Radius(4).
						PadLeft(pad).PadRight(6).Label(row.Name).Children(func() {
						ui.Row().FillWidth().Items(ui.Center).Gap(4).Children(func() {
							ui.Text(arrow).FontSize(10).Width(12).Color(t.MutedForeground)
							ui.Text(row.Name).FontSize(12).Color(color).Ellipsis()
						})
					})
					if row.Active {
						btn = btn.Background(t.Accent)
					} else {
						btn = btn.Hover(ui.Look{}.Background(t.Hover))
					}
					if btn.Clicked() {
						acts.Do("sideRow:" + row.Path)
					}
				}
			})
		})
	})
}
