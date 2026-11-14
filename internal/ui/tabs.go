package ui

import (
	"github.com/egoist/mygo/ui"
)

// tabStrip is the row of tabs above the editor: the file in front stands
// out, the rest are muted while the pointer leaves them alone, and each
// has its own close button.
func tabStrip(c *ui.Context, s State, acts Actions) {
	t := c.Theme()
	ui.Row(c).FillWidth().Shrink(0).Gap(4).Padding(6, 8).AlignItems(ui.Center).
		Background(t.Surface).Children(func() {
		for i, tab := range s.Tabs {
			i, tab := i, tab
			front := i == s.Active
			face := t.Surface
			if front {
				face = t.Background
			}
			ui.Row(c).Gap(6).Padding(4, 10).Radius(6).Shrink(0).
				Background(face).
				OnClick(func() { acts.SelectTab(i) }).
				Children(func() {
					color := t.TextMuted
					if front {
						color = t.Text
					}
					ui.Text(c, tab.Title).FontSize(12).TextColor(color)
					if tab.Modified {
						ui.Text(c, "•").FontSize(12).TextColor(t.TextMuted)
					}
					// The close button is its own target: pressing it must
					// not first bring the tab to the front.
					ui.Box(c).Padding(0, 2).Radius(4).Shrink(0).
						OnClick(func() { acts.CloseTab(i) }).
						Children(func() {
							ui.Text(c, "×").FontSize(12).TextColor(t.TextMuted)
						})
				})
		}
		ui.Box(c).Grow(1)
		ui.Text(c, "+").FontSize(14).TextColor(t.TextMuted).
			OnClick(func() { acts.NewFile() })
	})
}
