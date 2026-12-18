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

// toolbar is the row of icon buttons under the menu bar.
func toolbar(s State, acts Actions) {
	t := *ui.PageTheme()
	ui.Row().FillWidth().Height(36).PadX(6).Gap(2).Items(ui.Center).Background(t.Card).Children(func() {
		group := action.Group("")
		for _, act := range action.All {
			icon, ok := toolbarIcons[act.ID]
			if !ok {
				continue
			}
			if group != "" && (act.Group != group || act.ID == "cut") {
				ui.Row().Width(1).Height(16).Background(t.Border).MarginX(6)
			}
			group = act.Group
			toolButton(t, icon, i18n.T(act.ID), displayChord(act.Key), !enabled(s, act.ID), func() {
				acts.Do(act.ID)
			})
		}
	})
	ui.Row().FillWidth().Height(1).Background(t.Border)
}

// toolButton is one button of the toolbar: its icon, its name and key in
// the tooltip, and the ghost face of a button without a border.
func toolButton(t gfx.Theme, icon gfx.Icon, label, keys string, disabled bool, on func()) {
	tip := label
	if keys != "" {
		tip += "  " + keys
	}
	btn := ui.Button(tip).Ghost().IconOnly().Width(28).Height(28).Pad(5).Radius(4).Tooltip(tip).Disabled(disabled).Children(func() {
		color := t.Foreground
		if disabled {
			color = t.MutedForeground
		}
		ui.Icon(icon).Size(18, 18).Color(color)
	})
	if btn.Clicked() {
		on()
	}
}
