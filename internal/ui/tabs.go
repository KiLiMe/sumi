package ui

import (
	"github.com/egoist/mygo/ui"

	"sumi/internal/i18n"
)

// tabStrip is the row of tabs above the editor: the file in front stands
// out, the rest are muted while the pointer leaves them alone, and each
// carries its close button. The row scrolls sideways once the tabs outgrow
// the window, and the one in front comes into view when it changes.
func tabStrip(c *ui.Context, s State, acts Actions, reveal bool) {
	t := c.Theme()
	ui.Row(c).FillWidth().Shrink(0).Padding(4, 8).AlignItems(ui.Center).
		Background(t.Surface).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).Gap(4).Children(func() {
			for i, tab := range s.Tabs {
				i, tab := i, tab
				front := i == s.Active
				// Bound the width so short names have a usable target and long names leave room for other tabs.
				row := ui.ButtonBase(c).Gap(6).Height(32).Padding(0, 8).Radius(t.Radius).Shrink(0).
					MinWidth(76).MaxWidth(180).Role(ui.RoleTab).Label(tab.Title).AccessSelected(front).
					OnClick(func() { acts.SelectTab(i) })
				// A tab drags to another's place, which is how the row is
				// ordered: the value is the tab's index, and the tab it is let
				// go on says where it goes.
				row.Drag(i)
				if from, ok := ui.Drop[int](row); ok {
					acts.MoveTab(from, i)
				}
				over := false
				if from, ok := ui.DragOver[int](row); ok && from != i {
					over = true
				}
				face := ui.Transparent
				if front {
					face = t.Background
				}
				row.Background(fluentButtonFace(row, t, face))
				if over {
					row.BorderWidth(1).BorderColor(t.Accent)
				}
				if front && reveal {
					row.ScrollIntoView()
				}
				row.Children(func() {
					name := ui.Text(c, tab.Title).FontSize(12).SingleLine().TruncateMiddle().TextColor(t.TextMuted)
					if front {
						name.TextColor(t.Text).FontWeight(600)
						ui.Box(c).Absolute().Left(8).Right(8).Bottom(0).Height(2).Radius(1).
							Background(t.Accent).IgnoreInput(true).AccessHidden(true)
					}
					// Reserve the close target's width even when it shows only the unsaved mark.
					close := ui.ButtonBase(c).Size(22, 22).Padding(0).Radius(t.Radius).Shrink(0).
						Label(i18n.T("closeTab")).OnClick(func() { acts.CloseTab(i) })
					close.Background(fluentButtonFace(close, t, ui.Transparent)).Children(func() {
						switch {
						case row.Hovered() || close.Hovered() || row.Focused() || close.Focused():
							ui.Text(c, "×").FontSize(14).TextColor(t.TextMuted)
						case tab.Modified:
							ui.Text(c, "•").FontSize(14).TextColor(t.Accent)
						}
					})
				})
			}
			// The button that opens a tab stands after the last one, in the
			// strip the tabs scroll in, rather than at the window's edge: it
			// belongs to the tabs, not to the bar.
			label := i18n.T("newFile")
			newTab := ui.ButtonBase(c).Size(28, 28).Padding(0).Radius(t.Radius).Shrink(0).
				Label(label).Tooltip(label).OnClick(func() { acts.Do("newFile") })
			newTab.Background(fluentButtonFace(newTab, t, ui.Transparent)).Children(func() {
				ui.Icon(c, newTabIcon()).Size(16, 16).TextColor(t.TextMuted)
			})
		})
	})
}
