package ui

import (
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const (
	gutterFoldWidth   = float32(19)
	gutterMarkerWidth = float32(16)
	gutterBadgeSize   = float32(11)
)

func (s *EditorSurface) drawINISectionTail(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot, bounds gfx.Rect) {
	if len(s.iniSectionLines) == 0 || !snapshot.LineNumbers || len(s.bookmarkLane.rows) == 0 {
		return
	}
	color := iniSectionBackground()
	for _, line := range s.iniSectionLines {
		for _, row := range s.bookmarkLane.rows {
			if row.line != line {
				continue
			}
			for _, label := range d.Canvas.Texts() {
				if label.Bounds.Y != row.top || !strings.HasPrefix(strings.TrimSpace(label.Value), "[") {
					continue
				}
				x := label.Bounds.X + label.Bounds.Width
				d.Canvas.Fill(gfx.Rect{X: x, Y: row.top, Width: max(0, bounds.X+bounds.Width-x), Height: row.bottom - row.top}, color)
				break
			}
			break
		}
	}
}

func (s *EditorSurface) drawBookmarks(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot) {
	if !snapshot.MarkerGutter || len(snapshot.GutterMarkers) == 0 || len(s.bookmarkLane.rows) == 0 {
		return
	}
	color := gfx.RGB(215, 62, 62)
	for _, marker := range snapshot.GutterMarkers {
		for _, row := range s.bookmarkLane.rows {
			if row.line != marker.Line {
				continue
			}
			size := float32(9)
			d.Canvas.Fill(gfx.Rect{
				X:     s.bookmarkLane.left + (s.bookmarkLane.right-s.bookmarkLane.left-size)/2,
				Y:     row.top + (row.bottom-row.top-size)/2,
				Width: size, Height: size,
			}, color)
			break
		}
	}
}

func (s *EditorSurface) drawGutter(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot) {
	if !snapshot.LineNumbers {
		return
	}
	rows := s.bookmarkLane.rows
	if len(rows) == 0 {
		return
	}

	foldLeft := s.foldLaneLeft
	foldLaneWidth := foldWidth(snapshot)
	foldRight := foldLeft + foldLaneWidth
	markerLeft := d.Rect.X
	markerRight := markerLeft + gutterMarkerWidth
	lineHeight := rows[0].bottom - rows[0].top

	// Cover the framework's default fold chevrons and bookmark dots before
	// painting the compact Notepad4-style controls on the same lanes.
	d.Canvas.Fill(gfx.Rect{X: markerLeft, Y: d.Rect.Y, Width: markerRight - markerLeft, Height: d.Rect.Height}, d.Theme.Background)
	d.Canvas.Fill(gfx.Rect{X: foldLeft, Y: d.Rect.Y, Width: foldRight - foldLeft, Height: d.Rect.Height}, d.Theme.Background)

	foldColor := gfx.RGB(92, 92, 92)
	lineColor := gfx.RGB(122, 122, 122)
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
		lastLine := foldLastLine(snapshot, marker.Line)
		for _, row := range rows {
			if row.line > marker.Line && row.line <= lastLine {
				end = row.bottom
			}
		}
		x := foldLeft + gutterFoldWidth/2
		d.Canvas.Fill(gfx.Rect{X: x, Y: start + lineHeight/2, Width: 2, Height: max(0, end-start-lineHeight/2)}, lineColor)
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
		size := float32(9)
		d.Canvas.Fill(gfx.Rect{
			X:      markerLeft + (markerRight-markerLeft-size)/2,
			Y:      top + (lineHeight-size)/2,
			Width:  size,
			Height: size,
		}, bookmarkColor)
	}
}

func foldLastLine(snapshot *components.CodeEditorSnapshot, header int) int {
	for _, line := range snapshot.FoldedLines {
		if line.Header == header {
			return line.LastLine
		}
	}
	if strings.EqualFold(snapshot.Language, "INI") || strings.EqualFold(snapshot.Language, "properties") {
		last := strings.Count(snapshot.Value, "\n")
		for _, marker := range snapshot.FoldMarkers {
			if marker.Line > header && marker.Line-1 < last {
				last = marker.Line - 1
				break
			}
		}
		return last
	}
	return header
}
