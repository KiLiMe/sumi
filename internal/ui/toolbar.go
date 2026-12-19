package ui

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/action"
	"sumi/internal/i18n"
)

// toolbarIcons are the toolbar's icons, by the id of the action each stands
// for: an action without an icon stays in the menu. The toolbar shows them in
// the catalog's order, so the catalog stays the one place that says where an
// action sits.
var toolbarIcons = map[string]gfx.Icon{
	"newFile":      NewFile,
	"openFile":     OpenFile,
	"saveFile":     SaveFile,
	"saveAllFiles": saveAllIcon,
	"reloadFile":   ReloadFile,
	"find":         findIconGlyph,
	"replace":      replaceIcon,
	"undo":         Undo,
	"redo":         Redo,
	"cut":          Cut,
	"copy":         Copy,
	"paste":        Paste,
}

type toolbarItem struct {
	id, keys  string
	icon      gfx.Icon
	separator bool
}

var toolbarItems = func() []toolbarItem {
	var items []toolbarItem
	var group action.Group
	for _, act := range action.All {
		icon, ok := toolbarIcons[act.ID]
		if !ok {
			continue
		}
		items = append(items, toolbarItem{
			id: act.ID, keys: displayChord(act.Key), icon: icon,
			separator: group != "" && (act.Group != group || act.ID == "cut"),
		})
		group = act.Group
	}
	return items
}()

// toolbar is the row of icon buttons under the menu bar.
func (m *Model) toolbar(s State, acts Actions) {
	t := *ui.PageTheme()
	scale := ui.Canvas().PixelScale()
	ui.Row().FillWidth().Height(36).PadX(6).Gap(2).Items(ui.Center).Background(t.Card).Children(func() {
		for i, item := range toolbarItems {
			if item.separator {
				ui.Row().Width(1).Height(16).Background(t.Border).MarginX(6)
			}
			disabled := !enabled(s, item.id)
			icon := m.toolbarIcons.icon(i, scale, toolColor(t, disabled))
			toolButton(t, icon, i18n.T(item.id), item.keys, disabled, func() {
				acts.Do(item.id)
			})
		}
	})
	ui.Row().FillWidth().Height(1).Background(t.Border)
}

func toolColor(t gfx.Theme, disabled bool) gfx.Color {
	if disabled {
		return t.MutedForeground
	}
	return t.Foreground
}

// toolButton is one button of the toolbar: its icon, its name and key in
// the tooltip, and the ghost face of a button without a border.
func toolButton(t gfx.Theme, icon gfx.Icon, label, keys string, disabled bool, on func()) {
	tip := label
	if keys != "" {
		tip += "  " + keys
	}
	btn := ui.Button(tip).Ghost().IconOnly().Width(28).Height(28).Pad(5).Radius(4).Tooltip(tip).Disabled(disabled).Children(func() {
		if icon.Bitmap == nil || float32(icon.Bitmap.Width) == 18*ui.Canvas().PixelScale() {
			ui.Icon(icon).Size(18, 18).Color(toolColor(t, disabled))
			return
		}
		bitmap := icon.Bitmap
		ui.Row().Size(18, 18).Draw(func(d *ui.DrawContext) {
			// Keep the bitmap on device pixels: rounding its bounds to logical
			// pixels would resample a 23px icon at 125% scale.
			size := float32(bitmap.Width) / d.Canvas.PixelScale()
			origin := gfx.Point{X: d.Rect.X + (d.Rect.Width-size)/2, Y: d.Rect.Y + (d.Rect.Height-size)/2}
			d.Canvas.DrawBitmapPixels(*bitmap, origin)
		})
	})
	if btn.Clicked() {
		on()
	}
}
