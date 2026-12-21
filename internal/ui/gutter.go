package ui

import (
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const (
	gutterFoldWidth     = float32(16)
	gutterMarkerWidth   = float32(11)
	gutterBadgeSize     = float32(13)
	gutterSquareSize    = float32(9)
	gutterNumberPadding = float32(4)
	// gutterComponentFold is the fold lane the component lays out on its own
	// when no custom gutter is set.
	gutterComponentFold = float32(16)
)

type foldSpan struct {
	first, last int
}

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

func (s *EditorSurface) drawGutter(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot) {
	if !snapshot.LineNumbers {
		return
	}
	rows := s.bookmarkLane.rows
	if len(rows) == 0 {
		return
	}

	foldLeft, foldRight := s.foldLaneLeft, s.foldLaneRight
	foldLaneWidth := foldRight - foldLeft
	rowHeight := rows[0].bottom - rows[0].top
	pitch := rowHeight
	if len(rows) > 1 {
		pitch = rows[1].top - rows[0].top
	}
	rowY := make(map[int]float32, len(rows))
	for _, row := range rows {
		rowY[row.line] = row.top
	}
	spans := make([]foldSpan, len(snapshot.FoldMarkers))
	for i, marker := range snapshot.FoldMarkers {
		spans[i] = foldSpan{marker.Line, foldLastLine(snapshot, marker.Line)}
	}

	// The component paints its fold controls across the lane it reserved, so
	// mask that lane wherever a fold range shows before drawing our own.
	if foldLaneWidth > 0 {
		s.maskFoldLane(d, snapshot, rows, spans, pitch)
	}

	foldColor := gfx.RGB(92, 92, 92)
	lineColor := gfx.RGB(122, 122, 122)

	if foldLaneWidth > 0 {
		badges := make(map[int]gfx.Rect, len(snapshot.FoldMarkers))
		for _, marker := range snapshot.FoldMarkers {
			top, ok := rowY[marker.Line]
			if !ok {
				continue
			}
			badges[marker.Line] = gfx.Rect{
				X:      foldLeft + float32(int((foldLaneWidth-gutterBadgeSize)/2)),
				Y:      top + float32(int((rowHeight-gutterBadgeSize)/2)),
				Width:  gutterBadgeSize,
				Height: gutterBadgeSize,
			}
		}
		// Draw the fold hierarchy line behind the buttons, below each header's
		// button box and only across visible rows so collapsed ranges stop at
		// the last painted row.
		lineX := foldLeft + float32(int((foldLaneWidth-gutterBadgeSize)/2)) + (gutterBadgeSize-1)/2
		for i, marker := range snapshot.FoldMarkers {
			start := rows[0].top - 1
			if badge, ok := badges[marker.Line]; ok {
				start = badge.Y + badge.Height
			} else if marker.Line > rows[0].line {
				continue
			}
			end := start
			for _, row := range rows {
				if row.line > marker.Line && row.line <= spans[i].last {
					end = row.top + pitch
				}
			}
			d.Canvas.Fill(gfx.Rect{X: lineX, Y: start, Width: 1, Height: max(0, end-start)}, lineColor)
		}
		for _, marker := range snapshot.FoldMarkers {
			button, ok := badges[marker.Line]
			if !ok {
				continue
			}
			d.Canvas.Fill(gfx.Rect{X: button.X, Y: button.Y, Width: button.Width, Height: 1}, foldColor)
			d.Canvas.Fill(gfx.Rect{X: button.X, Y: button.Y + button.Height - 1, Width: button.Width, Height: 1}, foldColor)
			d.Canvas.Fill(gfx.Rect{X: button.X, Y: button.Y, Width: 1, Height: button.Height}, foldColor)
			d.Canvas.Fill(gfx.Rect{X: button.X + button.Width - 1, Y: button.Y, Width: 1, Height: button.Height}, foldColor)
			midX := button.X + (button.Width-1)/2
			midY := button.Y + (button.Height-1)/2
			d.Canvas.Fill(gfx.Rect{X: button.X + 2, Y: midY, Width: button.Width - 4, Height: 1}, foldColor)
			if marker.Collapsed {
				d.Canvas.Fill(gfx.Rect{X: midX, Y: button.Y + 2, Width: 1, Height: button.Height - 4}, foldColor)
			}
		}
	}

	bookmarkColor := gfx.RGB(215, 62, 62)
	lane := s.bookmarkLane
	for _, line := range s.bookmarks {
		top, ok := rowY[line]
		if !ok {
			continue
		}
		d.Canvas.Fill(gfx.Rect{
			X:      lane.left + float32(int((lane.right-lane.left-gutterSquareSize)/2)),
			Y:      top + float32(int((rowHeight-gutterSquareSize)/2)),
			Width:  gutterSquareSize,
			Height: gutterSquareSize,
		}, bookmarkColor)
	}
}

// maskFoldLane covers the component's blue fold controls on the rows a fold
// range spans, leaving clear rows' tint alone and the editor border untouched.
func (s *EditorSurface) maskFoldLane(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot, rows []bookmarkRow, spans []foldSpan, pitch float32) {
	left := s.bookmarkLane.left
	width := s.foldLaneRight - left
	top, bottom := float32(-1), float32(-1)
	flush := func() {
		if bottom > top {
			s.coverGutterLane(d, snapshot, gfx.Rect{X: left, Y: top, Width: width, Height: bottom - top})
		}
		top, bottom = -1, -1
	}
	for _, row := range rows {
		covered := false
		for _, span := range spans {
			if row.line >= span.first && row.line <= span.last {
				covered = true
				break
			}
		}
		if !covered {
			flush()
			continue
		}
		rowTop := max(row.top-1, d.Rect.Y+2)
		rowBottom := min(row.top+pitch+1, d.Rect.Y+d.Rect.Height-2)
		if top < 0 || rowTop > bottom {
			flush()
			top = rowTop
		}
		bottom = rowBottom
	}
	flush()
}

// coverGutterLane masks one lane the component painted and restores the caret
// row's tint, which the component fills across the whole gutter.
func (s *EditorSurface) coverGutterLane(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot, area gfx.Rect) {
	d.Canvas.Fill(area, d.Theme.Background)
	if !snapshot.CurrentLine || snapshot.SelectionStart != snapshot.SelectionEnd || len(snapshot.SelectionRanges) > 0 {
		return
	}
	caret, ok := s.view.Code.CaretBounds()
	if !ok {
		return
	}
	top, bottom := max(area.Y, caret.Y), min(area.Y+area.Height, caret.Y+caret.Height)
	if bottom <= top {
		return
	}
	tint := d.Theme.Foreground
	tint.Alpha *= 0.05
	d.Canvas.Fill(gfx.Rect{X: area.X, Y: top, Width: area.Width, Height: bottom - top}, tint)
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
