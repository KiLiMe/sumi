package ui

import (
	"strconv"

	"github.com/vivaui/viva/ui"
)

type bookmarkRow struct {
	line        int
	top, bottom float32
}

// bookmarkLane is the strip inside the gutter's bookmark-and-fold lane where
// bookmarks are painted and clicked. Its zero width keeps that strip inactive
// while the component's own gutter is in charge.
type bookmarkLane struct {
	left, right float32
	rows        []bookmarkRow
}

// setBookmarks keeps the logical lines to paint; the component's marker gutter
// is not used because its lane sits before the line numbers.
func (s *EditorSurface) setBookmarks(lines []int) {
	s.bookmarks = lines
}

// layoutGutter measures the lanes and rows the component just painted so the
// custom bookmark and fold controls replace its drawing on the same geometry.
// Only the first visual row has a line number; its painted bounds keep wrapped
// continuations and blank space below the document out of the hit areas.
func (s *EditorSurface) layoutGutter(d *ui.DrawContext, start int) {
	lane := &s.bookmarkLane
	lane.rows = lane.rows[:0]
	lane.left, lane.right = 0, 0
	s.foldLaneLeft, s.foldLaneRight = 0, 0
	snap := &s.view.Snapshot
	inset := decorationWidth(snap)
	if snap.Gutter == nil {
		inset += d.Theme.Metrics.TextInsetX()
	}
	base := d.Rect.X + inset
	numberRight := float32(-1)
	if snap.LineNumbers {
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
	s.textLeft = base
	if snap.Gutter == nil {
		// The component's own gutter puts the fold lane first, at the text inset.
		if hasFoldLane(snap) {
			s.foldLaneLeft = base
			s.foldLaneRight = base + gutterComponentFold
			s.textLeft = s.foldLaneRight
		}
		return
	}
	numbersEnd := base
	if numberRight >= 0 {
		numbersEnd = numberRight + snap.Gutter.LineNumberPadding
	}
	laneWidth := snap.Gutter.Fold
	if laneWidth <= 0 {
		s.textLeft = numbersEnd
		return
	}
	// The component reserves one lane for the fold controls; the bookmark strip
	// takes its leading edge so the order reads line numbers, bookmarks, folds.
	combined := numbersEnd + laneWidth
	lane.left = numbersEnd
	lane.right = min(numbersEnd+gutterMarkerWidth, combined)
	s.foldLaneLeft = lane.right
	s.foldLaneRight = combined
	s.textLeft = combined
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
