package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"sumi/internal/action"
	"sumi/internal/i18n"
)

// toolbar follows the action catalog so the menu and toolbar share the same commands.
func toolbar(acts Actions) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(40), s.Gap(2), s.Padding(0, 8), s.Align(s.Center),
		s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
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
				ui.Box().Style(s.Width(1), s.Height(18), s.Background(s.Palette.Border), s.Margin(0, 6))
			}
			group = act.Group
			toolButton(act.ID, svg, i18n.T(act.ID), act.Key, func() { acts.Do(act.ID) })
		}
	})
}

// toolButton is one button of the toolbar: its icon, its name and key in
// the tooltip, and a face of its own under the pointer.
func toolButton(id string, svg *ui.SVG, label, keys string, on func()) {
	tip := label
	if keys != "" {
		tip += "  " + keys
	}
	ui.ButtonBase().Key(id).
		Style(s.Width(32), s.Height(32), s.Padding(0), s.Radius(4), s.NoShrink(true), s.Cursor(s.CursorPointer),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Background(s.Palette.SurfacePressed))).
		Label(label).Tooltip(tip).OnClick(on).Children(func() {
		ui.Icon(svg).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
	})
}
