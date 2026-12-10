package ui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"sumi/internal/i18n"
)

// fileTree draws the folder beside the editor: a row per file and folder,
// the folders that are opened followed by what is in them. A press on a row
// goes back to the app through the dispatcher the menu uses, so the tree and
// the menu cannot drift apart, and which rows are open stays the app's.
func fileTree(side *Side, acts Actions) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Surface)).Children(func() {
		ui.Show(func() bool { return side.Title.Get() == "" }, func() {
			// No folder yet: the pane says where one comes from.
			ui.Text(i18n.T("sideNoFolder")).Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.TextMuted), s.Padding(10, 8))
		})
		ui.Text(side.Title).Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.TextMuted), s.Padding(10, 8))
		children := side.Children
		if children == nil {
			// A tree of folders nobody can open still draws the rows at its
			// top.
			children = func(TreeRow) []TreeRow { return nil }
		}
		tree := ui.TreeBase(side.Roots, func(r TreeRow) string { return r.Path }, children,
			func(r TreeRow, row ui.TreeRow) {
				row.Element().OnClick(func() { acts.Do("sideRow:" + r.Path) })
				ui.Text(r.Name).Style(s.FontSize(12), s.SingleLine(true),
					s.TextColor(func() s.Color {
						switch {
						case r.Active:
							return s.Palette.Accent
						case r.Dir:
							return s.Palette.TextMuted
						}
						return s.Palette.Text
					}))
			}).Expanded(side.Expanded)
		tree.RowStyle(s.Of(s.Height(24), s.Padding(0, 6), s.Radius(4),
			s.Hover(s.Background(s.Palette.Border)),
			s.FocusVisible(s.Background(s.Palette.Border))))
		tree.Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
		// A folder is read as it opens rather than with the whole tree, so
		// a large folder costs what it shows: the keys are the app's, and
		// the app does the reading.
		ui.WatchFunc(func() []string { return side.Expanded.Keys() }, func(keys, _ []string) {
			for _, path := range keys {
				if side.Read != nil {
					side.Read(path)
				}
			}
		}, slices.Equal)
	})
}
