package ui

import (
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

// The bar spans the whole window so a wide file tree cannot squeeze the fields.
func findBar(tab Tab, s State, acts Actions) {
	f := tab.Find
	t := *ui.PageTheme()
	canFind := !f.Session.Empty() && f.Session.Err() == nil
	ui.Key(tab.Key)
	ui.Column().FillWidth().Background(t.Card).PadX(8).PadY(5).Gap(4).Children(func() {
		ui.Row().FillWidth().Height(32).Gap(4).Items(ui.Center).Children(func() {
			toggle, arrow := "searchSwitchToReplace", "›"
			if f.Replacing {
				toggle, arrow = "searchSwitchToFind", "⌄"
			}
			findIcon(toggle, arrow, true, func() {
				if f.Replacing {
					acts.Do("find")
				} else {
					acts.Do("replace")
				}
			})
			ui.Row().Grow(1).Children(func() { searchInput(f, acts, false) })
			historyButton(f, s, acts, false)
			status, danger := findStatus(f, tab)
			color := t.MutedForeground
			if danger {
				color = t.Danger
			}
			ui.Text(status).Color(color).FontSize(12).Width(min(180, ui.PageBounds().Width/5)).Ellipsis().EllipsisTooltip(true)
			if ui.PageBounds().Width >= 760 {
				options := &f.Session.Options
				findToggle("searchMatchCase", "Aa", &options.CaseSensitive)
				findToggle("searchWholeWord", "ab", &options.WholeWord)
				findToggle("searchRegexp", ".*", &options.Regexp)
			}
			findIcon("findPrevious", "↑", canFind, func() { acts.Do("findPrevious") })
			findIcon("findNext", "↓", canFind, func() { acts.Do("findNext") })
			findIcon("advancedFind", "…", true, func() {
				ui.After(func() {
					f.Advanced = true
					f.FocusQuery = true
					f.FindHistoryOpen = false
					f.ReplaceHistoryOpen = false
				})
			})
			findIcon("searchClose", "×", true, func() { acts.Do("findClose") })
		})
		if f.Replacing {
			ui.Row().FillWidth().Height(32).Gap(4).PadLeft(32).Items(ui.Center).Children(func() {
				ui.Row().Grow(1).Children(func() { searchInput(f, acts, true) })
				historyButton(f, s, acts, true)
				if ui.Button(i18n.T("searchReplace")).Outline().Disabled(!canFind || tab.ReadOnly).Clicked() {
					acts.Do("findReplace")
				}
				if ui.Button(i18n.T("searchReplaceAll")).Outline().Disabled(!canFind || tab.ReadOnly).Clicked() {
					acts.Do("findReplaceAll")
				}
			})
		}
	})
	ui.Row().FillWidth().Height(1).Background(t.Border)
}

func findIcon(key, icon string, enabled bool, run func()) {
	label := i18n.T(key)
	b := ui.Button(label).Ghost().IconOnly().Width(28).Height(28).Tooltip(label).Disabled(!enabled).Children(func() { ui.Text(icon).FontSize(17) })
	if b.Clicked() {
		run()
	}
}

func findToggle(key, mark string, on *bool) {
	t := ui.PageTheme()
	label := i18n.T(key)
	b := ui.Button(label).Ghost().IconOnly().Tooltip(label).Width(28).Height(28)
	color := t.Foreground
	if *on {
		b = b.Background(t.Primary)
		color = t.PrimaryForeground
	}
	if b.Children(func() { ui.Text(mark).FontSize(13).Color(color) }).Clicked() {
		*on = !*on
	}
}
