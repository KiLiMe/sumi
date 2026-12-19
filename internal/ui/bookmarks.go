package ui

import (
	"strconv"

	"github.com/vivaui/viva/components"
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
	color := ui.PageTheme().Primary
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
	lane.left = d.Rect.X + d.Theme.Metrics.TextInsetX() + decorationWidth(snap) + foldWidth(snap)
	if !snap.MarkerGutter {
		return
	}
	cell, height := d.Canvas.MonoCellSize(snap.FontSize, snap.MonoFace)
	lineHeight := max(height, float32(int(snap.FontSize*1.5+0.5)))
	lane.right = lane.left + lineHeight*0.4 + cell
	digits := max(2, len(strconv.Itoa(s.view.Code.LineCount())))
	numberEnd := lane.right + float32(digits+1)*cell
	for _, label := range d.Canvas.Texts()[start:] {
		b := label.Bounds
		if b.X+b.Width < numberEnd-0.5 || b.X+b.Width > numberEnd+0.5 {
			break
		}
		line, err := strconv.Atoi(label.Value)
		if err != nil || line < 1 {
			break
		}
		top := b.Y + (b.Height-lineHeight)/2
		lane.rows = append(lane.rows, bookmarkRow{line - 1, top, top + lineHeight})
	}
}

func (s *EditorSurface) BookmarkAt(x, y float32) (int, bool) {
	lane := &s.bookmarkLane
	if x < lane.left || x >= lane.right {
		return 0, false
	}
	return lane.lineAt(y)
}

func (lane *bookmarkLane) lineAt(y float32) (int, bool) {
	for _, row := range lane.rows {
		if y >= row.top && y < row.bottom {
			return row.line, true
		}
	}
	return 0, false
}
