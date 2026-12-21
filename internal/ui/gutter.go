package ui

import (
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const (
	gutterFoldWidth   = float32(16)
	gutterMarkerWidth = float32(16)
	gutterBadgeSize   = float32(9)
)

func (s *EditorSurface) drawGutter(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot) {
	if !snapshot.LineNumbers {
		return
	}
	rows := s.bookmarkLane.rows
	if len(rows) == 0 {
		return
	}

	foldLeft := d.Rect.X + d.Theme.Metrics.TextInsetX() + decorationWidth(snapshot)
	foldLaneWidth := foldWidth(snapshot)
	foldRight := foldLeft + foldLaneWidth
	markerLeft := foldRight
	markerRight := markerLeft + s.bookmarkLane.right - s.bookmarkLane.left
	lineHeight := rows[0].bottom - rows[0].top

	// Cover the framework's default fold chevrons and bookmark dots before
	// painting the compact Notepad4-style controls on the same lanes.
	d.Canvas.Fill(gfx.Rect{X: foldLeft, Y: d.Rect.Y, Width: foldLaneWidth + markerRight - markerLeft, Height: d.Rect.Height}, d.Theme.Background)

	foldColor := d.Theme.MutedForeground
	foldColor.Alpha *= 0.8
	lineColor := d.Theme.MutedForeground
	lineColor.Alpha *= 0.35
	bookmarkColor := gfx.RGB(215, 62, 62)

	rowY := make(map[int]float32, len(rows))
	for _, row := range rows {
		rowY[row.line] = row.top
	}

	// Draw the fold hierarchy line behind the buttons. The visible rows are
	// used so collapsed ranges naturally stop at the last painted row.
	for _, marker := range snapshot.FoldMarkers {
		start, ok := rowY[marker.Line]
		if !ok {
			continue
		}
		end := start + lineHeight
		for _, row := range rows {
			if row.line > marker.Line && row.line <= foldLastLine(snapshot.FoldedLines, marker.Line) {
				end = row.bottom
			}
		}
		x := foldLeft + gutterFoldWidth/2
		d.Canvas.Fill(gfx.Rect{X: x, Y: start + lineHeight/2, Width: 1, Height: max(0, end-start-lineHeight/2)}, lineColor)
	}

	for _, marker := range snapshot.FoldMarkers {
		top, ok := rowY[marker.Line]
		if !ok {
			continue
		}
		button := gfx.Rect{
			X:      foldLeft + (gutterFoldWidth-gutterBadgeSize)/2,
			Y:      top + (lineHeight-gutterBadgeSize)/2,
			Width:  gutterBadgeSize,
			Height: gutterBadgeSize,
		}
		d.Canvas.Fill(gfx.Rect{X: button.X, Y: button.Y, Width: button.Width, Height: 1}, foldColor)
		d.Canvas.Fill(gfx.Rect{X: button.X, Y: button.Y + button.Height - 1, Width: button.Width, Height: 1}, foldColor)
		d.Canvas.Fill(gfx.Rect{X: button.X, Y: button.Y, Width: 1, Height: button.Height}, foldColor)
		d.Canvas.Fill(gfx.Rect{X: button.X + button.Width - 1, Y: button.Y, Width: 1, Height: button.Height}, foldColor)
		centerX := button.X + button.Width/2
		centerY := button.Y + button.Height/2
		d.Canvas.Fill(gfx.Rect{X: button.X + 2, Y: centerY - 0.5, Width: button.Width - 4, Height: 1}, foldColor)
		if marker.Collapsed {
			d.Canvas.Fill(gfx.Rect{X: centerX - 0.5, Y: button.Y + 2, Width: 1, Height: button.Height - 4}, foldColor)
		}
	}

	for _, marker := range snapshot.GutterMarkers {
		top, ok := rowY[marker.Line]
		if !ok {
			continue
		}
		size := gutterBadgeSize
		d.Canvas.Fill(gfx.Rect{
			X:      markerLeft + (markerRight-markerLeft-size)/2,
			Y:      top + (lineHeight-size)/2,
			Width:  size,
			Height: size,
		}, bookmarkColor)
	}
}

func foldLastLine(ranges []components.CodeEditorFoldRange, header int) int {
	for _, r := range ranges {
		if r.Header == header {
			return r.LastLine
		}
	}
	return header
}
