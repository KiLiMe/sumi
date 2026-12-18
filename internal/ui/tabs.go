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
	ui.Row().FillWidth().Height(36).PadX(6).Gap(2).Items(ui.Center).Background(t.Card).Children(func() {
		for i, tab := range s.Tabs {
			index, item := i, tab
			ui.Key(item.Key)
			front := index == s.Active
			row := ui.Row().Height(32).Radius(4).Items(ui.Center).Gap(2).PadLeft(6).PadRight(4).
				Hover(ui.Look{}.Background(t.Hover))
			if front {
				row = row.Background(t.Background)
			}
			row.Children(func() {
				title := item.Title
				if item.Modified {
					title = "• " + title
				}
				btn := ui.Button(item.Title).Text().Label(item.Title).Children(func() {
					ui.Text(title).FontSize(12).Color(t.Foreground)
				})
				if btn.Clicked() {
					acts.SelectTab(index)
				}
				if btn.Shortcut(0, "mouse_middle") {
					acts.CloseTab(index)
				}
				ui.ContextMenu(btn, func(menu *ui.MenuItems) {
					for _, id := range []string{"closeTab", "closeOtherTabs", "closeTabsLeft", "closeTabsRight", "closeAllTabs", "copyName", "copyPath", "revealFile"} {
						if id == "copyName" {
							menu.Separator()
						}
						disabled := false
						switch id {
						case "closeOtherTabs":
							disabled = len(s.Tabs) < 2
						case "closeTabsLeft":
							disabled = index == 0
						case "closeTabsRight":
							disabled = index == len(s.Tabs)-1
						case "copyName", "copyPath", "revealFile":
							disabled = item.Path == ""
						}
						it := menu.Item(i18n.T(id))
						if disabled {
							it = it.Disabled(true)
						}
						if it.Clicked() {
							if id == "closeTab" {
								acts.CloseTab(index)
								return
							}
							if index != s.Active {
								acts.SelectTab(index)
							}
							acts.Do(id)
							return
						}
					}
				})
				closeBtn := ui.Button(i18n.T("closeTab")).Ghost().IconOnly().Tooltip(i18n.T("closeTab")).Children(func() {
					ui.Text("×").FontSize(14).Color(t.MutedForeground)
				})
				if closeBtn.Clicked() {
					acts.CloseTab(index)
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
