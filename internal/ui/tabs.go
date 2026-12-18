package ui

import (
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

const tabWidth = 164

// tabStrip is the row of tabs above the editor: the file in front stands
// out, the rest are muted while the pointer leaves them alone, and each
// carries its close button. The row scrolls sideways once the tabs outgrow
// the window.
func tabStrip(m *Model, s State, acts Actions) {
	t := *ui.PageTheme()
	const newWidth = 30
	const inset = 4
	const gap = 1
	ui.Row().FillWidth().Height(30).PadX(inset).Gap(gap).Items(ui.Center).Background(t.Card).Children(func() {
		viewport := ui.PageBounds().Width - 2*inset - newWidth - gap
		overflow := float32(len(s.Tabs)*tabWidth) > viewport
		if overflow {
			viewport -= newWidth + gap
		} else {
			m.tabMenuOpen = false
		}
		strip := ui.Scroll().Sideways().Scrollbars().ScrollbarSize(3).Grow(1).Height(30)
		// Reveal on selection and resize only, so manual scrolling stays put.
		if tab, ok := activeTab(s); ok && (m.tabFront != tab.Key || m.tabIndex != s.Active || m.tabViewport != viewport) {
			state := strip.ScrollState()
			left := float32(s.Active) * tabWidth
			state.ScrollToX(max(left+tabWidth-viewport, min(left, state.OffsetX)))
			m.tabFront, m.tabIndex, m.tabViewport = tab.Key, s.Active, viewport
		}
		strip.Children(func() {
			ui.Row().Height(27).Items(ui.Center).Children(func() {
				for i, tab := range s.Tabs {
					tabButton(s, acts, i, tab)
				}
			})
		})
		if overflow {
			label := i18n.T("openTabs")
			list := ui.Button(label).Ghost().IconOnly().Width(newWidth).Shrink(0).Tooltip(label).Children(func() { ui.Icon(chevronDown).Size(15, 15) })
			if list.Clicked() {
				m.tabMenuOpen = !m.tabMenuOpen
			}
			ui.Menu(list, &m.tabMenuOpen, func(menu *ui.MenuItems) {
				for i, tab := range s.Tabs {
					title := tab.Title
					if tab.Modified {
						title = "• " + title
					}
					if menu.Item(title).Chosen(i == s.Active).Clicked() {
						m.tabMenuOpen = false
						acts.SelectTab(i)
					}
				}
			})
		}
		label := i18n.T("newFile")
		newTab := ui.Button(label).Ghost().IconOnly().Width(newWidth).Shrink(0).Label(label).Tooltip(label).Children(func() {
			ui.Icon(NewTab).Size(14, 14)
		})
		if newTab.Clicked() {
			acts.Do("newFile")
		}
	})
	ui.Row().FillWidth().Height(1).Background(t.Border)
}

func tabButton(s State, acts Actions, i int, tab Tab) {
	t := *ui.PageTheme()
	ui.Key(tab.Key)
	front := i == s.Active
	row := ui.Row().Width(tabWidth).Shrink(0).Height(26).Radius(3).Items(ui.Center).Gap(2).PadLeft(6).PadRight(4).
		Hover(ui.Look{}.Background(t.Hover))
	if front {
		row = row.Background(t.Background)
	}
	row.Children(func() {
		if tab.Modified {
			ui.Text("•").Width(9).Color(t.Primary)
		}
		tip := tab.Path
		if tip == "" {
			tip = tab.Title
		}
		btn := ui.ButtonBase(tab.Title).Grow(1).Height(26).Clip().Label(tab.Title).Tooltip(tip).Children(func() {
			title := ui.Text(tab.Title).FillWidth().Ellipsis().FontSize(12)
			if front {
				title.Bold().Color(t.Primary)
			} else {
				title.Color(t.Foreground)
			}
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
		closeBtn := ui.Button(i18n.T("closeTab")).Ghost().IconOnly().Width(20).Shrink(0).Height(20).Radius(3).Tooltip(i18n.T("closeTab")).Children(func() {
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
