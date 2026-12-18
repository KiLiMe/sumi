package ui

import "github.com/vivaui/viva/gfx"

func lineIcon(commands ...gfx.PathCommand) gfx.Icon {
	return gfx.Icon{ViewBox: 16, Stroke: 1.25, Cap: gfx.CapRound, Join: gfx.JoinRound, Commands: commands}
}

var findIconGlyph = lineIcon(
	gfx.MoveTo(11, 6.5), gfx.CubicTo(11, 12.5, 2, 12.5, 2, 6.5), gfx.CubicTo(2, 0.5, 11, 0.5, 11, 6.5), gfx.ClosePath(), gfx.MoveTo(10, 10), gfx.LineTo(14, 14),
)
var replaceIcon = lineIcon(
	gfx.MoveTo(2, 5), gfx.LineTo(14, 5), gfx.LineTo(11, 2), gfx.MoveTo(14, 11), gfx.LineTo(2, 11), gfx.LineTo(5, 14),
)
var collapseIcon = lineIcon(
	gfx.MoveTo(4, 2), gfx.LineTo(8, 6), gfx.LineTo(12, 2), gfx.MoveTo(4, 14), gfx.LineTo(8, 10), gfx.LineTo(12, 14),
)
var saveAllIcon = lineIcon(
	gfx.MoveTo(2, 5), gfx.LineTo(2, 14), gfx.LineTo(11, 14), gfx.MoveTo(5, 2), gfx.LineTo(11, 2), gfx.LineTo(14, 5), gfx.LineTo(14, 11), gfx.LineTo(5, 11), gfx.ClosePath(), gfx.MoveTo(7, 11), gfx.LineTo(7, 7), gfx.LineTo(12, 7), gfx.LineTo(12, 11), gfx.MoveTo(8, 2), gfx.LineTo(8, 4),
)
