package ui

import (
	"strconv"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/ui"
)

type gutterRow struct {
	line        int
	top, bottom float32
}

type gutterLane struct {
	left, right float32
}

// Geometry is shared by painting and hit testing, so lane changes cannot
// leave click targets at the previous frame's coordinates.
type gutterLayout struct {
	bookmark, fold gutterLane
	textLeft       float32
	rows           []gutterRow
}

// layoutGutter measures the lanes and rows the component just painted so the
// custom bookmark and fold controls replace its drawing on the same geometry.
// Only the first visual row has a line number; its painted bounds keep wrapped
// continuations and blank space below the document out of the hit areas.
func (s *EditorSurface) layoutGutter(d *ui.DrawContext, start int) {
	layout := &s.gutter
	lane := &layout.bookmark
	layout.rows = layout.rows[:0]
	lane.left, lane.right = 0, 0
	layout.fold.left, layout.fold.right = 0, 0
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
			layout.rows = append(layout.rows, gutterRow{line - 1, top, top + b.Height})
		}
	}
	layout.textLeft = base
	if snap.Gutter == nil {
		// The component's own gutter puts the fold lane first, at the text inset.
		if hasFoldLane(snap) {
			layout.fold.left = base
			layout.fold.right = base + gutterComponentFold
			layout.textLeft = layout.fold.right
		}
		return
	}
	numbersEnd := base
	if numberRight >= 0 {
		numbersEnd = numberRight + snap.Gutter.LineNumberPadding
	}
	laneWidth := snap.Gutter.Fold
	if laneWidth <= 0 {
		layout.textLeft = numbersEnd
		return
	}
	// The component reserves one lane for the fold controls; the bookmark strip
	// takes its leading edge so the order reads line numbers, bookmarks, folds.
	combined := numbersEnd + laneWidth
	lane.left = numbersEnd
	lane.right = min(numbersEnd+gutterMarkerWidth, combined)
	layout.fold.left = lane.right
	layout.fold.right = combined
	layout.textLeft = combined
}

func absFloat32(value float32) float32 {
	if value < 0 {
		return -value
	}
	return value
}

func configureGutter(snap *components.CodeEditorSnapshot) {
	snap.Gutter = nil
	snap.FoldGutter = false
	snap.MarkerGutter = false
	snap.GutterMarkers = snap.GutterMarkers[:0]
	if snap.LineNumbers {
		lane := gutterMarkerWidth
		if len(snap.FoldMarkers) > 0 {
			lane += gutterFoldWidth
		}
		// One reserved lane holds the bookmark strip and the fold lane after
		// the line numbers, as Notepad4 orders its margins.
		snap.Gutter = &components.CodeEditorGutter{
			LineNumberPadding: gutterNumberPadding,
			Fold:              lane,
			FoldLast:          true,
		}
		snap.FoldGutter = true
	}
}

func (layout *gutterLayout) lineAt(y float32) (int, bool) {
	for _, row := range layout.rows {
		if y >= row.top && y < row.bottom {
			return row.line, true
		}
	}
	return 0, false
}
