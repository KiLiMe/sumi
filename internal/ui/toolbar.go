package ui

import (
	"github.com/egoist/mygo/ui"

	"sumi/internal/action"
	"sumi/internal/i18n"
)

// toolbar follows the action catalog so the menu and toolbar share the same commands.
func toolbar(c *ui.Context, acts Actions, enabled func(string) bool) {
	t := c.Theme()
	ui.Row(c).FillWidth().Shrink(0).Height(40).Gap(2).Padding(0, 8).
		AlignItems(ui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		group := action.Group("")
		for _, act := range action.All {
			svg, ok := iconOf(act.ID)
			if !ok {
				continue
			}
			if group != "" && act.Group != group {
				// The rule keeps its distance from the buttons beside it by
				// margin rather than padding: the box paints its background
				// over its padding, which would widen the line.
				ui.Box(c).Width(1).Height(18).Background(t.Border).Margin(0, 6)
			}
			group = act.Group
			c.Key(act.ID)
			toolButton(c, t, svg, i18n.T(act.ID), act.Shortcut(), enabled != nil && !enabled(act.ID), func() { acts.Do(act.ID) })
		}
	})
}

// toolButton is one button of the toolbar: its icon, its name and key in
// the tooltip, and a face of its own under the pointer.
func toolButton(c *ui.Context, t *ui.Theme, svg *ui.SVG, label, keys string, disabled bool, on func()) {
	tip := label
	if keys != "" {
		tip += "  " + keys
	}
	b := ui.ButtonBase(c).Size(32, 32).Padding(0).Radius(t.Radius).Shrink(0).
		Label(label).Disabled(disabled).Tooltip(tip).OnClick(on)
	b.Background(fluentButtonFace(b, t, ui.Transparent)).Children(func() {
		color := t.Text
		if disabled {
			color = t.TextMuted
		}
		ui.Icon(c, svg).Size(16, 16).TextColor(color)
	})
}
