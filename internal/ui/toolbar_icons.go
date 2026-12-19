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

// Each polyline starts a separate stroke on the same 16-point grid.
func toolbarLines(lines ...[]float32) gfx.Icon {
	var path []gfx.PathCommand
	for _, p := range lines {
		path = append(path, gfx.MoveTo(p[0], p[1]))
		for i := 2; i < len(p); i += 2 {
			path = append(path, gfx.LineTo(p[i], p[i+1]))
		}
	}
	return lineIcon(path...)
}

func toolbarZoom(mark ...gfx.PathCommand) gfx.Icon {
	return lineIcon(append(append([]gfx.PathCommand{}, findIconGlyph.Commands...), mark...)...)
}

var toolbarMoreIcon = toolbarLines([]float32{3, 4, 7, 8, 3, 12}, []float32{9, 4, 13, 8, 9, 12})
var toolbarCommandIcon = toolbarLines([]float32{2, 4, 6, 8, 2, 12}, []float32{8, 12, 14, 12})
var toolbarStar = toolbarLines([]float32{8, 1, 10, 5.5, 15, 6, 11.3, 9.5, 12.3, 14.5, 8, 12, 3.7, 14.5, 4.7, 9.5, 1, 6, 6, 5.5, 8, 1})
var toolbarSliders = toolbarLines([]float32{2, 4, 5, 4}, []float32{8, 4, 14, 4}, []float32{5, 2, 8, 2, 8, 6, 5, 6, 5, 2}, []float32{2, 12, 9, 12}, []float32{12, 12, 14, 12}, []float32{9, 10, 12, 10, 12, 14, 9, 14, 9, 10})
var toolbarStrip = toolbarLines([]float32{1, 4, 15, 4, 15, 12, 1, 12, 1, 4}, []float32{4, 7, 4, 9}, []float32{8, 7, 8, 9}, []float32{12, 7, 12, 9})
var extraToolbarIcons = map[string]gfx.Icon{
	"newWindow":      toolbarLines([]float32{7, 14, 2, 14, 2, 2, 14, 2, 14, 7}, []float32{2, 5, 14, 5}, []float32{11.5, 9, 11.5, 14}, []float32{9, 11.5, 14, 11.5}),
	"openFolder":     toolbarLines([]float32{1.5, 13, 1.5, 3, 6, 3, 8, 5, 14.5, 5, 14.5, 13, 1.5, 13}, []float32{2, 7.5, 14, 7.5}),
	"toggleFavorite": toolbarStar, "favoriteFiles": toolbarStar,
	"recentFiles":       lineIcon(gfx.MoveTo(14, 8), gfx.CubicTo(14, 16, 2, 16, 2, 8), gfx.CubicTo(2, 0, 14, 0, 14, 8), gfx.ClosePath(), gfx.MoveTo(8, 4), gfx.LineTo(8, 8), gfx.LineTo(11, 10)),
	"saveFileAs":        toolbarLines([]float32{5, 14, 2, 14, 2, 2, 11, 2, 14, 5, 14, 6}, []float32{5, 2, 5, 6, 10, 6, 10, 2}, []float32{7, 14, 8, 11, 12, 7, 14, 9, 10, 13, 7, 14}),
	"saveCopy":          toolbarLines([]float32{2, 6, 2, 14, 10, 14}, []float32{5, 2, 11, 2, 14, 5, 14, 11, 5, 11, 5, 2}, []float32{7, 5, 10, 5}, []float32{7, 8, 12, 8}),
	"printFile":         toolbarLines([]float32{4, 5, 4, 2, 12, 2, 12, 5}, []float32{4, 11, 1, 11, 1, 5, 15, 5, 15, 11, 12, 11}, []float32{4, 9, 12, 9, 12, 14, 4, 14, 4, 9}, []float32{11, 7, 12, 7}),
	"launchFile":        toolbarLines([]float32{4, 2, 14, 8, 4, 14, 4, 2}),
	"closeTab":          toolbarLines([]float32{3, 3, 13, 13}, []float32{3, 13, 13, 3}),
	"quit":              toolbarLines([]float32{7, 2, 2, 2, 2, 14, 7, 14}, []float32{6, 8, 15, 8}, []float32{11, 4, 15, 8, 11, 12}),
	"delete":            toolbarLines([]float32{2, 4, 14, 4}, []float32{6, 4, 6, 2, 10, 2, 10, 4}, []float32{4, 4, 4.5, 14, 11.5, 14, 12, 4}, []float32{7, 7, 7, 11}, []float32{9, 7, 9, 11}),
	"selectAll":         toolbarLines([]float32{2, 5, 2, 2, 5, 2}, []float32{11, 2, 14, 2, 14, 5}, []float32{2, 11, 2, 14, 5, 14}, []float32{11, 14, 14, 14, 14, 11}, []float32{5, 5, 11, 5, 11, 11, 5, 11, 5, 5}),
	"findNext":          toolbarLines([]float32{8, 2, 8, 14}, []float32{3, 9, 8, 14, 13, 9}),
	"findPrevious":      toolbarLines([]float32{8, 14, 8, 2}, []float32{3, 7, 8, 2, 13, 7}),
	"goToLine":          toolbarLines([]float32{2, 3, 14, 3}, []float32{2, 13, 14, 13}, []float32{9, 8, 14, 8}, []float32{1, 8, 6, 8}, []float32{4, 6, 6, 8, 4, 10}),
	"toggleWrap":        lineIcon(gfx.MoveTo(2, 3), gfx.LineTo(14, 3), gfx.MoveTo(2, 7), gfx.LineTo(11, 7), gfx.CubicTo(15, 7, 15, 12, 11, 12), gfx.LineTo(7, 12), gfx.MoveTo(9, 10), gfx.LineTo(7, 12), gfx.LineTo(9, 14), gfx.MoveTo(2, 12), gfx.LineTo(4, 12)),
	"toggleFold":        collapseIcon,
	"zoomIn":            toolbarZoom(gfx.MoveTo(4.5, 6.5), gfx.LineTo(8.5, 6.5), gfx.MoveTo(6.5, 4.5), gfx.LineTo(6.5, 8.5)),
	"zoomOut":           toolbarZoom(gfx.MoveTo(4.5, 6.5), gfx.LineTo(8.5, 6.5)),
	"zoomReset":         toolbarZoom(gfx.MoveTo(4.5, 5.3), gfx.LineTo(8.5, 5.3), gfx.MoveTo(4.5, 7.7), gfx.LineTo(8.5, 7.7)),
	"language":          toolbarLines([]float32{5, 4, 1, 8, 5, 12}, []float32{11, 4, 15, 8, 11, 12}, []float32{9, 2, 7, 14}),
	"customizeSyntax":   toolbarLines([]float32{5, 2, 1, 6, 5, 10}, []float32{9, 2, 12, 5}, []float32{6, 14, 7, 11, 13, 5, 15, 7, 9, 13, 6, 14}),
	"alwaysOnTop":       toolbarLines([]float32{4, 2, 12, 2}, []float32{5, 2, 5, 7, 3, 10, 13, 10, 11, 7, 11, 2}, []float32{8, 10, 8, 15}),
	"reopenTab":         toolbarLines([]float32{3, 6, 3, 2, 14, 2, 14, 13, 8, 13}, []float32{1, 11, 5, 7, 5, 15, 1, 11}, []float32{5, 11, 10, 11, 10, 7}),
	"toggleBookmark":    toolbarLines([]float32{4, 2, 12, 2, 12, 14, 8, 11, 4, 14, 4, 2}),
	"previousBookmark":  toolbarLines([]float32{2, 2, 8, 2, 8, 13, 5, 10, 2, 13, 2, 2}, []float32{10, 7, 12, 4, 15, 7}, []float32{12, 4, 12, 13}),
	"nextBookmark":      toolbarLines([]float32{2, 2, 8, 2, 8, 13, 5, 10, 2, 13, 2, 2}, []float32{10, 9, 12, 12, 15, 9}, []float32{12, 3, 12, 12}),
	"toggleSide":        toolbarLines([]float32{1.5, 3, 14.5, 3, 14.5, 13, 1.5, 13, 1.5, 3}, []float32{6, 3, 6, 13}),
	"toggleLineNumbers": toolbarLines([]float32{2, 3, 3, 2, 3, 6}, []float32{2, 9, 4, 9, 4, 11, 2, 13, 4, 13}, []float32{7, 4, 14, 4}, []float32{7, 11, 14, 11}),
	"toggleWhitespace":  lineIcon(gfx.MoveTo(13, 2), gfx.LineTo(6, 2), gfx.CubicTo(1, 2, 1, 9, 6, 9), gfx.LineTo(7, 9), gfx.MoveTo(7, 2), gfx.LineTo(7, 14), gfx.MoveTo(11, 2), gfx.LineTo(11, 14)),
	"commandPalette":    toolbarCommandIcon, "preferences": toolbarSliders, "customizeToolbar": toolbarSliders, "toggleToolbar": toolbarStrip,
}
