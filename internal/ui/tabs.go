package ui

import (
	"github.com/egoist/mygo/ui"

	"sumi/internal/i18n"
)

// tabStrip is the row of tabs above the editor: the file in front stands
// out, the rest are muted while the pointer leaves them alone, and each
// carries its close button. The row scrolls sideways once the tabs outgrow
// the window, and the one in front comes into view when it changes.
func tabStrip(c *ui.Context, s State, acts Actions, scroll *ui.ScrollState, reveal bool) {
	t := c.Theme()
	ui.Row(c).FillWidth().Shrink(0).Padding(4, 8).AlignItems(ui.Center).
		Background(t.Surface).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		strip := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Gap(4).TrackScroll(scroll)
		strip.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputScroll || ev.Precise || ev.DY == 0 || ev.Mods != 0 {
				return false
			}
			if ev.DY > 0 {
				acts.Do("nextTab")
			} else {
				acts.Do("previousTab")
			}
			return true
		})
		strip.Children(func() {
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
				if tab.Path != "" {
					row.Tooltip(tab.Path)
				}
				row.HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind != ui.InputPointerDown || ev.Button != 2 {
						return false
					}
					acts.CloseTab(i)
					return true
				})
				row.ContextMenu(func(m *ui.Menu) { tabMenu(m, s, i, acts) })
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
					if tab.Modified {
						ui.Text(c, "•").FontSize(14).TextColor(t.Accent).Shrink(0)
					}
					name := ui.Text(c, tab.Title).FontSize(12).SingleLine().TruncateMiddle().TextColor(t.TextMuted)
					if front {
						name.TextColor(t.Text).FontWeight(600)
						ui.Box(c).Absolute().Left(8).Right(8).Bottom(0).Height(2).Radius(1).
							Background(t.Accent).IgnoreInput(true).AccessHidden(true)
					}
					close := ui.ButtonBase(c).Size(22, 22).Padding(0).Radius(t.Radius).Shrink(0).
						Label(i18n.T("closeTab")).OnClick(func() { acts.CloseTab(i) })
					close.Background(fluentButtonFace(close, t, ui.Transparent)).Children(func() {
						ui.Text(c, "×").FontSize(14).TextColor(t.TextMuted)
					})
				})
			}
		})
		if strip.DoubleClicked() {
			acts.Do("newFile")
		}
		if scroll.MaxX > 0 {
			label := i18n.T("listTabs")
			list := ui.ButtonBase(c).Size(28, 28).Shrink(0).Radius(t.Radius).Label(label).Tooltip(label)
			list.Background(fluentButtonFace(list, t, ui.Transparent)).Children(func() { ui.Text(c, "⌄").TextColor(t.TextMuted) })
			list.Menu(func(m *ui.Menu) {
				for i, tab := range s.Tabs {
					if m.Item(tab.Title).Radio(i == s.Active).Chosen() {
						acts.SelectTab(i)
					}
				}
			})
		}
		label := i18n.T("newFile")
		newTab := ui.ButtonBase(c).Size(28, 28).Padding(0).Radius(t.Radius).Shrink(0).
			Label(label).Tooltip(label).OnClick(func() { acts.Do("newFile") })
		newTab.Background(fluentButtonFace(newTab, t, ui.Transparent)).Children(func() {
			ui.Icon(c, newTabIcon()).Size(16, 16).TextColor(t.TextMuted)
		})
	})
}

func tabMenu(m *ui.Menu, s State, i int, acts Actions) {
	for _, id := range []string{"closeTab", "closeOtherTabs", "closeTabsLeft", "closeTabsRight", "closeAllTabs", "copyName", "copyPath", "revealFile"} {
		disabled := false
		switch id {
		case "closeOtherTabs":
			disabled = len(s.Tabs) < 2
		case "closeTabsLeft":
			disabled = i == 0
		case "closeTabsRight":
			disabled = i == len(s.Tabs)-1
		case "copyName", "copyPath", "revealFile":
			if id == "copyName" {
				m.Separator()
			}
			disabled = s.Tabs[i].Path == ""
		}
		if m.Item(i18n.T(id)).Disabled(disabled).Chosen() {
			if id == "closeTab" {
				acts.CloseTab(i)
				return
			}
			if i != s.Active {
				acts.SelectTab(i)
			}
			acts.Do(id)
			return
		}
	}
}
