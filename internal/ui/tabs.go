package ui

import (
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

// tabStrip is the row of tabs above the editor: the file in front stands
// out, the rest are muted while the pointer leaves them alone, and each
// carries its close button. The row scrolls sideways once the tabs outgrow
// the window.
func tabStrip(m *Model, s State, acts Actions) {
	t := *ui.PageTheme()
	ui.Row().FillWidth().Height(30).PadX(4).Gap(1).Items(ui.Center).Background(t.Card).Children(func() {
		for i, tab := range s.Tabs {
			ui.Key(tab.Key)
			front := i == s.Active
			row := ui.Row().Height(26).Radius(3).Items(ui.Center).Gap(2).PadLeft(6).PadRight(4).
				Hover(ui.Look{}.Background(t.Hover))
			if front {
				row = row.Background(t.Background)
			}
			row.Children(func() {
				title := tab.Title
				if tab.Modified {
					title = "• " + title
				}
				btn := ui.Button(tab.Title).Text().Label(tab.Title).Children(func() {
					ui.Text(title).FontSize(12).Color(t.Foreground)
				})
				if btn.Clicked() {
					acts.SelectTab(i)
				}
				if btn.Shortcut(0, "mouse_middle") {
					acts.CloseTab(i)
				}
				ui.ContextMenu(btn, func(menu *ui.MenuItems) {
					item := func(id string, disabled bool) {
						it := menu.Item(i18n.T(id))
						if disabled {
							it = it.Disabled(true)
						}
						if !it.Clicked() {
							return
						}
						if id == "closeTab" {
							acts.CloseTab(i)
							return
						}
						if i != s.Active {
							acts.SelectTab(i)
						}
						acts.Do(id)
					}
					noPath := tab.Path == ""
					item("closeTab", false)
					item("closeOtherTabs", len(s.Tabs) < 2)
					item("closeTabsLeft", i == 0)
					item("closeTabsRight", i == len(s.Tabs)-1)
					item("closeAllTabs", false)
					menu.Separator()
					item("copyName", noPath)
					item("copyPath", noPath)
					item("revealFile", noPath)
				})
				closeBtn := ui.Button(i18n.T("closeTab")).Ghost().IconOnly().Width(20).Height(20).Radius(3).Tooltip(i18n.T("closeTab")).Children(func() {
					color := t.MutedForeground
					if front {
						color = t.Foreground
					}
					ui.Text("×").FontSize(15).Color(color)
				})
				if closeBtn.Clicked() {
					acts.CloseTab(i)
				}
			})
		}
		ui.Row().Grow(1)
		label := i18n.T("newFile")
		newTab := ui.Button(label).Ghost().IconOnly().Label(label).Tooltip(label).Children(func() {
			ui.Icon(NewTab).Size(14, 14)
		})
		if newTab.Clicked() {
			acts.Do("newFile")
		}
	})
	ui.Row().FillWidth().Height(1).Background(t.Border)
}
