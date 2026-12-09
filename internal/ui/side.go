package ui

import (
	"github.com/egoist/mygo/ui"

	"sumi/internal/i18n"
)

// fileTree draws the folder beside the editor: a row per file and folder,
// the folders that are opened followed by what is in them. A press on a row
// goes back to the app through the dispatcher the menu uses, so the tree and
// the menu cannot drift apart, and which rows are open stays the app's.
func fileTree(c *ui.Context, s State, acts Actions) {
	t := c.Theme()
	side := s.Side
	ui.Column(c).Fill().Background(t.Surface).Children(func() {
		if side.Title == "" {
			// No folder yet: the pane says where one comes from.
			ui.Text(c, i18n.T("sideNoFolder")).FontSize(11).SingleLine().TextColor(t.TextMuted).Padding(10, 8)
			return
		}
		ui.Text(c, side.Title).FontSize(11).SingleLine().TextColor(t.TextMuted).Padding(10, 8)
		tree := ui.TreeBase(c)
		// The tree opens and closes a folder on Right and Left, on the bool
		// it was given; what it made of it is told from what the app said it
		// was, and goes back as the same press a click is.
		type folder struct {
			path string
			open *bool
			was  bool
		}
		folders := make([]folder, 0, len(side.Rows)/4)
		tree.Root.Gap(1).Padding(4).Children(func() {
			for _, row := range side.Rows {
				path := row.Path
				c.Key(path)
				var open *bool
				if row.Dir {
					opened := row.Open
					open = &opened
					folders = append(folders, folder{path: path, open: open, was: row.Open})
				}
				item := tree.Item(open)
				item.Row.Height(24).Padding(0, 6).PaddingStart(6 + 14*float32(item.Depth())).Radius(4)
				if item.Row.FocusVisible() || item.Row.Hovered() {
					item.Row.Background(t.Border)
				}
				item.Row.Children(func() {
					arrow := " "
					if row.Dir {
						arrow = "▸"
						if row.Open {
							arrow = "▾"
						}
					}
					ui.Text(c, arrow).FontSize(10).Width(12).SingleLine().TextColor(t.TextMuted)
					color := t.Text
					if row.Dir {
						color = t.TextMuted
					}
					if row.Active {
						color = t.Accent
					}
					ui.Text(c, row.Name).FontSize(12).SingleLine().TextColor(color)
				})
				if item.Row.Clicked() {
					acts.Do("sideRow:" + path)
				}
			}
		})
		for _, f := range folders {
			if *f.open != f.was {
				acts.Do("sideRow:" + f.path)
			}
		}
	})
}
