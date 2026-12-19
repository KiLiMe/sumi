package ui

import (
	"strconv"
	"strings"

	"sumi/internal/action"
	"sumi/internal/i18n"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const (
	menuBarHeight = float32(28)
	menuBarPadX   = float32(6)
	menuLabelPad  = float32(7)
)

// menuBar is the row of menus at the top of the window, built from the
// action catalog: each group is one menu, and choosing an item runs the same
// action its shortcut does.
func menuBar(m *Model, s State, acts Actions) {
	t := *ui.PageTheme()
	var measure gfx.Canvas
	x := menuBarPadX
	clear(m.menuRects)
	limit := ui.PageBounds().Width - menuBarPadX
	widths := make([]float32, len(action.Groups))
	total := x
	for i, g := range action.Groups {
		widths[i] = measure.TextWidthWeight(i18n.T(string(g)+"Menu"), t.Metrics.FontSizeM, gfx.WeightMedium) + 2*menuLabelPad
		total += widths[i]
	}
	count := len(action.Groups)
	if total > limit {
		for count > 0 && total+32 > limit {
			count--
			total -= widths[count]
		}
	}
	for i := count; i < len(action.Groups); i++ {
		m.menuOpen[i] = false
	}
	if count == len(action.Groups) {
		m.menuOpen[count] = false
	}
	ui.Row().FillWidth().Height(menuBarHeight).PadX(menuBarPadX).Gap(0).Items(ui.Center).Background(t.Card).Children(func() {
		for i, g := range action.Groups[:count] {
			label := i18n.T(string(g) + "Menu")
			width := widths[i]
			trigger := ui.Button(label).Text().PadX(4).MinWidth(0).Width(width).Height(menuBarHeight)
			m.menuRects[i] = gfx.Rect{X: x, Y: 0, Width: width, Height: menuBarHeight}
			x += width
			if trigger.Clicked() {
				if m.menuOpen[i] {
					m.menuOpen[i] = false
				} else {
					m.openMenu(i)
				}
			}
			ui.Menu(trigger, &m.menuOpen[i], func(menu *ui.MenuItems) {
				groupItems(menu, g, s, acts)
			})
		}
		if count < len(action.Groups) {
			i := len(action.Groups)
			trigger := ui.Button("»").Text().MinWidth(0).Width(32).Height(menuBarHeight).Tooltip(i18n.T("more"))
			m.menuRects[i] = gfx.Rect{X: x, Width: 32, Height: menuBarHeight}
			if trigger.Clicked() {
				m.openMenu(i)
			}
			ui.Menu(trigger, &m.menuOpen[i], func(menu *ui.MenuItems) {
				for _, g := range action.Groups[count:] {
					menu.Sub(i18n.T(string(g)+"Menu"), func(sub *ui.MenuItems) { groupItems(sub, g, s, acts) })
				}
			})
		}
	})
	ui.Row().FillWidth().Height(1).Background(t.Border)
}

// MenuPointer lets a menu follow the pointer across the menu bar: while one
// menu is open its dismiss backdrop takes every hit in the window, so the
// trigger buttons themselves see neither hover nor clicks. Moving over another
// trigger switches the open menu, and a press on a trigger toggles or switches
// it directly.
func (m *Model) MenuPointer(ev gfx.PointerEvent) gfx.EventResult {
	if !anyMenuOpen(m) {
		return gfx.EventResult{}
	}
	index := -1
	for i, r := range m.menuRects {
		if r.Width <= 0 || r.Height <= 0 {
			continue
		}
		if ev.X >= r.X && ev.X < r.X+r.Width && ev.Y >= r.Y && ev.Y < r.Y+r.Height {
			index = i
			break
		}
	}
	if index < 0 {
		return gfx.EventResult{}
	}
	switch ev.Kind {
	case gfx.PointerMove:
		if m.menuOpen[index] {
			return gfx.EventResult{}
		}
		m.openMenu(index)
		return gfx.EventResult{Repaint: true}
	case gfx.PointerDown:
		if ev.Button != gfx.PointerButtonPrimary {
			return gfx.EventResult{}
		}
		if m.menuOpen[index] {
			m.menuOpen[index] = false
		} else {
			m.openMenu(index)
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	return gfx.EventResult{}
}

// openMenu closes every other menu and opens the one at index.
func (m *Model) openMenu(index int) {
	for j := range m.menuOpen {
		m.menuOpen[j] = j == index
	}
}

// groupItems declares the menu of one group: the catalog's actions in
// catalog order, then the choices the catalog cannot carry.
func groupItems(menu *ui.MenuItems, g action.Group, s State, acts Actions) {
	menu.RowHeight(25)
	items := action.In(g)
	// A tall popup overlaps its own triggers. Keep the tail accessible in short windows.
	budget := max(4, int((ui.PageBounds().Height-60)/26))
	if g == action.GroupSettings {
		budget -= 2
	}
	if g == action.GroupTab {
		budget--
	}
	groupedItems(menu, items, budget, s, acts)
	if g == action.GroupSyntax {
		if ui.PageBounds().Height < 390 {
			menu.Sub(i18n.T("syntaxGroups"), func(sub *ui.MenuItems) { syntaxMenus(sub, s, acts) })
		} else {
			syntaxMenus(menu, s, acts)
		}
	}
	if g == action.GroupTab && len(s.Tabs) > 0 {
		menu.Sub(i18n.T("windowList"), func(list *ui.MenuItems) {
			for i, tab := range s.Tabs {
				if list.Item(strconv.Itoa(i+1) + "  " + tab.Title).Chosen(i == s.Active).Clicked() {
					acts.SelectTab(i)
				}
			}
		})
	}
}

func groupedItems(menu *ui.MenuItems, items []action.Action, budget int, s State, acts Actions) {
	for len(items) > 0 {
		if budget == 1 && len(items) > 1 && (items[0].Submenu == "" || items[0].Submenu != items[len(items)-1].Submenu) {
			menu.Sub(i18n.T("more"), func(sub *ui.MenuItems) { groupedItems(sub, items, len(items), s, acts) })
			return
		}
		budget--
		act := items[0]
		if act.Separator {
			menu.Separator()
		}
		if act.Submenu != "" {
			n := 1
			for n < len(items) && items[n].Submenu == act.Submenu {
				n++
			}
			group := items[:n]
			items = items[n:]
			menu.Sub(i18n.T(act.Submenu), func(sub *ui.MenuItems) {
				for _, entry := range group {
					menuAction(sub, entry, s, acts)
				}
			})
			continue
		}
		items = items[1:]
		menuAction(menu, act, s, acts)
		if act.ID == "chooseFont" {
			settingsSubmenus(menu, s, acts)
		}
	}
}

func settingsSubmenus(menu *ui.MenuItems, s State, acts Actions) {
	menu.Sub(i18n.T("settingTheme"), func(items *ui.MenuItems) {
		for _, option := range []struct{ value, label string }{{"", "settingSystem"}, {"light", "themeLight"}, {"dark", "themeDark"}} {
			if items.Item(i18n.T(option.label)).Chosen(s.Theme == option.value).Clicked() {
				acts.Do("theme:" + option.value)
			}
		}
	})
	menu.Sub(i18n.T("settingLanguage"), func(items *ui.MenuItems) {
		for _, tag := range append([]string{""}, i18n.Languages()...) {
			label := tag
			if tag == "" {
				label = i18n.T("settingSystem")
			}
			if items.Item(label).Chosen(s.InterfaceLanguage == tag).Clicked() {
				acts.Do("interfaceLanguage:" + tag)
			}
		}
	})
}

func menuAction(menu *ui.MenuItems, act action.Action, s State, acts Actions) {
	item := menu.Item(i18n.T(act.ID))
	if mods, key, ok := chord(act.Key); ok {
		item = item.Keys(mods, key)
	}
	if !enabled(s, act.ID) {
		item = item.Disabled(true)
	}
	if s.Checked != nil && s.Checked(act.ID) {
		item = item.Checked(true)
	}
	if item.Clicked() {
		acts.Do(act.ID)
	}
}

func syntaxMenus(menu *ui.MenuItems, s State, acts Actions) {
	tab, ok := activeTab(s)
	if !ok || tab.Loading {
		return
	}
	group := func(key string, names []string) {
		if len(names) == 0 {
			return
		}
		menu.Sub(i18n.T(key), func(sub *ui.MenuItems) {
			sub.RowHeight(25)
			for _, name := range names {
				if sub.Item(name).Chosen(name == tab.Language).Clicked() {
					acts.Do("language:" + name)
				}
			}
		})
	}
	if s.SyntaxGroups != nil {
		common, recent := s.SyntaxGroups()
		group("syntaxRecent", recent)
		group("syntaxCommon", common)
	}
	group("syntaxProgramming", strings.Fields("C C++ C# Dart Go Java Kotlin R Rust Scala Swift Zig"))
	group("syntaxWeb", strings.Fields("CSS GraphQL HTML JavaScript PHP TypeScript"))
	group("syntaxMarkup", strings.Fields("Diff Markdown XML"))
	group("syntaxData", strings.Fields("HCL INI JSON Nix Protobuf SQL TOML YAML"))
	group("syntaxScript", strings.Fields("Dockerfile Lua Makefile Python Ruby Shell"))
}
