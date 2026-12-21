package ui

import (
	"strconv"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

type bookmarkRow struct {
	line        int
	top, bottom float32
}

type bookmarkLane struct {
	left, right float32
	rows        []bookmarkRow
}

func (s *EditorSurface) showBookmarks(lines []int) {
	snap := &s.view.Snapshot
	snap.MarkerGutter = snap.LineNumbers
	snap.GutterMarkers = snap.GutterMarkers[:0]
	if !snap.MarkerGutter {
		return
	}
	color := gfx.RGB(215, 62, 62)
	for _, line := range lines {
		snap.GutterMarkers = append(snap.GutterMarkers, components.CodeEditorGutterMarker{Line: line, Color: color})
	}
}

// Only the first visual row has a line number. Use its painted bounds so a
// wrapped continuation or blank space below the document cannot toggle a mark.
func (s *EditorSurface) bookmarkRows(d *ui.DrawContext, start int) {
	lane := &s.bookmarkLane
	lane.rows = lane.rows[:0]
	snap := &s.view.Snapshot
	lane.left = d.Rect.X + d.Theme.Metrics.TextInsetX() + decorationWidth(snap)
	cell, _ := d.Canvas.MonoCellSize(snap.FontSize, snap.MonoFace)
	lane.right = lane.left + gutterMarkerWidth
	digits := max(2, len(strconv.Itoa(s.view.Code.LineCount())))
	if snap.Gutter != nil && snap.Gutter.FoldLast {
		s.foldLaneLeft = lane.right + float32(digits+4)*cell
		s.foldLaneRight = s.foldLaneLeft + gutterFoldWidth
	} else {
		s.foldLaneLeft = lane.left - gutterFoldWidth
		s.foldLaneRight = lane.left
	}
	if !snap.MarkerGutter {
		return
	}
	numberRight := float32(-1)
	for _, label := range d.Canvas.Texts()[start:] {
		b := label.Bounds
		line, err := strconv.Atoi(label.Value)
		if err != nil || line < 1 {
			continue
		}
		if numberRight < 0 {
			numberRight = b.X + b.Width
		}
		if absFloat32(b.X+b.Width-numberRight) > 1 {
			continue
		}
		top := b.Y
		lane.rows = append(lane.rows, bookmarkRow{line - 1, top, top + b.Height})
	}
}

func (s *EditorSurface) BookmarkAt(x, y float32) (int, bool) {
	lane := &s.bookmarkLane
	if x < lane.left || x >= lane.right {
		return 0, false
	}
	return lane.lineAt(y)
}

func absFloat32(value float32) float32 {
	if value < 0 {
		return -value
	}
	return value
}

func (lane *bookmarkLane) lineAt(y float32) (int, bool) {
	for _, row := range lane.rows {
		if y >= row.top && y < row.bottom {
			return row.line, true
		}
	}
	return 0, false
}
