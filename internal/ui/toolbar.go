package ui

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/action"
	"sumi/internal/i18n"
)

// Atlas columns must stay independent of the configured button order.
var toolbarItems = []struct {
	id   string
	icon gfx.Icon
}{
	{"newFile", NewFile}, {"openFile", OpenFile}, {"saveFile", SaveFile}, {"saveAllFiles", saveAllIcon}, {"reloadFile", ReloadFile},
	{"undo", Undo}, {"redo", Redo}, {"cut", Cut}, {"copy", Copy}, {"paste", Paste}, {"find", findIconGlyph}, {"replace", replaceIcon},
}

var toolbarActions = func() map[string]action.Action {
	byID := make(map[string]action.Action, len(action.All))
	for _, a := range action.All {
		byID[a.ID] = a
	}
	return byID
}()

const (
	toolGap     = 2
	toolDivider = 11
	toolArrow   = 16
	toolMore    = 28
)

type toolbarSplit struct {
	title   string
	choices []string
}

var toolbarSplits = map[string]toolbarSplit{
	"openFile":   {"fileLists", []string{"openFolder", "recentFiles", "favoriteFiles", "openSession"}},
	"toggleFold": {"foldMenu", []string{"toggleFold", "foldAll", "unfoldAll"}},
}

func (split toolbarSplit) menu(s State, acts Actions) func(*ui.MenuItems) {
	return func(menu *ui.MenuItems) {
		for _, id := range split.choices {
			menuAction(menu, toolbarActions[id], s, acts)
		}
	}
}

var toolbarKeys = func() map[string]string {
	keys := make(map[string]string)
	for _, a := range action.All {
		if a.Key != "" {
			keys[a.ID] = displayChord(a.Key)
		}
	}
	return keys
}()

type toolbarEntry struct {
	act     action.Action
	label   string
	width   float32
	divider bool
	split   toolbarSplit
}

func toolbarEntries(ids []string, size float32, text bool) []toolbarEntry {
	entries := make([]toolbarEntry, 0, len(ids))
	divider := false
	for _, id := range ids {
		if id == action.ToolbarSeparator {
			divider = len(entries) > 0
			continue
		}
		a, ok := toolbarActions[id]
		if !ok {
			continue
		}
		e := toolbarEntry{act: a, label: i18n.T(id), width: size + 10, divider: divider}
		if text || !hasToolbarIcon(id) {
			e.width += ui.Canvas().TextWidth(e.label, 12) + 8
		}
		e.split = toolbarSplits[id]
		entries = append(entries, e)
		divider = false
	}
	return entries
}

// Reserve the overflow trigger only after finding a button that won't fit.
func toolbarFit(entries []toolbarEntry, available float32) int {
	var used float32
	fit := 0
	for i, e := range entries {
		if i > 0 {
			used += toolGap
		}
		if e.divider {
			used += toolDivider
		}
		used += e.width
		if e.split.title != "" {
			used += toolArrow
		}
		if used > available {
			return fit
		}
		if used+toolGap+toolMore <= available {
			fit = i + 1
		}
	}
	return len(entries)
}

func (m *Model) toolbar(s State, acts Actions) {
	cfg := s.Toolbar
	if !cfg.Visible {
		return
	}
	t := *ui.PageTheme()
	size := float32(cfg.IconSize)
	if size <= 0 {
		size = 18
	}
	entries := toolbarEntries(cfg.Buttons, size, cfg.ShowText)
	n := toolbarFit(entries, ui.PageBounds().Width-12)
	customize := func(menu *ui.MenuItems) {
		for _, id := range []string{"customizeToolbar", "toggleToolbar"} {
			menuAction(menu, toolbarActions[id], s, acts)
		}
	}
	row := ui.Row().FillWidth().Height(size+18).PadX(6).Gap(0).Items(ui.Center).Background(t.Card).Hit(ui.ID(), i18n.T("toggleToolbar"))
	row.Children(func() {
		for i, e := range entries[:n] {
			if i > 0 {
				ui.Row().Width(toolGap)
			}
			if e.divider {
				ui.Row().Width(1).Height(size).MarginX(5).Background(t.Border)
			}
			id := e.act.ID
			disabled := !enabled(s, id)
			active := s.Checked != nil && s.Checked(id)
			color := t.Foreground
			if active {
				color = t.AccentForeground
			}
			if disabled {
				color = t.MutedForeground
			}
			icon := m.toolbarIcon(id, size, color)
			label := ""
			if cfg.ShowText || !hasToolbarIcon(id) {
				label = e.label
			}
			b := toolbarButton(e.label, toolbarKeys[id], label, icon, size, e.width, color, disabled, active)
			ui.ContextMenu(b, customize)
			if b.Clicked() {
				acts.Do(id)
			}
			if e.split.title != "" {
				toolbarDropdown(customize, id, i18n.T(e.split.title), chevronDown, toolArrow, size+10, e.split.menu(s, acts))
			}
		}
		if n < len(entries) {
			if n > 0 {
				ui.Row().Width(toolGap)
			}
			toolbarDropdown(customize, "more", "…", toolbarMoreIcon, toolMore, size+10, func(menu *ui.MenuItems) {
				for i, e := range entries[n:] {
					if i > 0 && e.divider {
						menu.Separator()
					}
					menuAction(menu, e.act, s, acts)
					if e.split.title != "" {
						menu.Sub(i18n.T(e.split.title), e.split.menu(s, acts))
					}
				}
			})
		}
	})
	ui.ContextMenu(row, customize)
	ui.Row().FillWidth().Height(1).Background(t.Border)
}

func toolbarDropdown(customize func(*ui.MenuItems), id, label string, icon gfx.Icon, w, h float32, body func(*ui.MenuItems)) {
	open := ui.State[bool]("toolbar." + id)
	b := ui.Button(label).Ghost().IconOnly().MinWidth(0).Width(w).Height(h).Pad(0).Radius(4).Tooltip(label).Children(func() { ui.Icon(icon).Size(14, 14).Color(ui.PageTheme().Foreground) })
	if b.Clicked() {
		*open = !*open
	}
	ui.Menu(b, open, body)
	ui.ContextMenu(b, customize)
}

func hasToolbarIcon(id string) bool {
	if _, ok := extraToolbarIcons[id]; ok {
		return true
	}
	for _, item := range toolbarItems {
		if item.id == id {
			return true
		}
	}
	return false
}

func (m *Model) toolbarIcon(id string, size float32, color gfx.Color) gfx.Icon {
	for i, item := range toolbarItems {
		if item.id == id {
			if size == 18 {
				return m.toolbarIcons.icon(i, ui.Canvas().PixelScale(), color)
			}
			return item.icon
		}
	}
	if icon, ok := extraToolbarIcons[id]; ok {
		return icon
	}
	return toolbarCommandIcon
}

func toolButton(t gfx.Theme, icon gfx.Icon, label, keys string, disabled bool, on func()) {
	color := t.Foreground
	if disabled {
		color = t.MutedForeground
	}
	if toolbarButton(label, keys, "", icon, 18, 28, color, disabled, false).Clicked() {
		on()
	}
}

func toolbarButton(title, keys, label string, icon gfx.Icon, size, width float32, color gfx.Color, disabled, active bool) ui.Box {
	tip := title
	if keys != "" {
		tip += "  " + keys
	}
	b := ui.Button(tip).Ghost().IconOnly().MinWidth(0).Width(width).Height(size + 10).Pad(0).Gap(5).Radius(4).Tooltip(tip).Disabled(disabled)
	if active {
		b.Background(ui.PageTheme().Accent)
	}
	return b.Children(func() {
		if icon.Bitmap == nil || float32(icon.Bitmap.Width) == size*ui.Canvas().PixelScale() {
			ui.Icon(icon).Size(size, size).Color(color)
		} else {
			bitmap := icon.Bitmap
			ui.Row().Size(size, size).Draw(func(d *ui.DrawContext) {
				// Fractional scales need an exact device-pixel origin to avoid resampling.
				side := float32(bitmap.Width) / d.Canvas.PixelScale()
				origin := gfx.Point{X: d.Rect.X + (d.Rect.Width-side)/2, Y: d.Rect.Y + (d.Rect.Height-side)/2}
				d.Canvas.DrawBitmapPixels(*bitmap, origin)
			})
		}
		if label != "" {
			ui.Text(label).FontSize(12).Color(color)
		}
	})
}
