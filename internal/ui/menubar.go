package ui

import (
	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/languages"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const (
	menuBarHeight = float32(32)
	menuBarPadX   = float32(6)
	menuBarGap    = float32(2)
	// A text button pads its label 14 pixels on each side; the extra room
	// keeps a platform font a little wider than the reference metrics from
	// clipping the label.
	menuTriggerPad = float32(32)
)

// menuBar is the row of menus at the top of the window, built from the
// action catalog: each group is one menu, and choosing an item runs the same
// action its shortcut does.
func menuBar(m *Model, s State, acts Actions) {
	t := *ui.PageTheme()
	var measure gfx.Canvas
	x := menuBarPadX
	ui.Row().FillWidth().Height(menuBarHeight).PadX(menuBarPadX).Gap(menuBarGap).Items(ui.Center).Background(t.Card).Children(func() {
		for i, g := range action.Groups {
			if i >= len(m.menuOpen) {
				break
			}
			index := i
			group := g
			label := i18n.T(string(g) + "Menu")
			width := max(48, measure.TextWidthWeight(label, t.Metrics.FontSizeM, gfx.WeightMedium)+menuTriggerPad)
			trigger := ui.Button(label).Text().Width(width)
			if index < len(m.menuRects) {
				m.menuRects[index] = gfx.Rect{X: x, Y: 0, Width: width, Height: menuBarHeight}
			}
			x += width + menuBarGap
			if trigger.Clicked() {
				if m.menuOpen[index] {
					m.menuOpen[index] = false
				} else {
					m.openMenu(index)
				}
			}
			ui.Menu(trigger, &m.menuOpen[index], func(menu *ui.MenuItems) {
				groupItems(menu, group, s, acts)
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
	for i := range action.Groups {
		if i >= len(m.menuRects) {
			break
		}
		r := m.menuRects[i]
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
	for _, act := range action.In(g) {
		if act.Separator {
			menu.Separator()
		}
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
	switch g {
	case action.GroupFormat:
		menu.Separator()
		encodingSubmenu(menu, s, acts)
	case action.GroupView:
		menu.Separator()
		languageSubmenu(menu, s, acts)
	}
}

// languageSubmenu lists the schemes the editor knows, plain text above them.
func languageSubmenu(menu *ui.MenuItems, s State, acts Actions) {
	sub := menu.Sub(i18n.T("languageMenu"), func(items *ui.MenuItems) {
		if items.Item(i18n.T("statusNoLanguage")).Chosen(s.ActiveLanguage == "").Clicked() {
			acts.Do("language:")
		}
		items.Separator()
		for _, l := range languages.All() {
			if items.Item(l.Name).Chosen(s.ActiveLanguage == l.Name).Clicked() {
				acts.Do("language:" + l.Name)
			}
		}
	})
	if !enabled(s, "language") {
		sub.Disabled(true)
	}
}

// encodingSubmenu lists the encodings a file can be written with.
func encodingSubmenu(menu *ui.MenuItems, s State, acts Actions) {
	sub := menu.Sub(i18n.T("encodingMenu"), func(items *ui.MenuItems) {
		for _, name := range s.Encodings {
			if items.Item(name).Chosen(s.ActiveEncoding == name).Clicked() {
				acts.Do("encoding:" + name)
			}
		}
	})
	if !enabled(s, "encoding") {
		sub.Disabled(true)
	}
}
