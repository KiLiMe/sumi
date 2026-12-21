package ui

import (
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/languages"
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

type gutterFold struct {
	first, last           int
	button                gfx.Rect
	visible, collapsed    bool
	guideTop, guideBottom float32
}

func (s *EditorSurface) drawGutter(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot) {
	if !snapshot.LineNumbers {
		return
	}
	rows := s.gutter.rows
	if len(rows) == 0 {
		return
	}

	foldLeft, foldRight := s.gutter.fold.left, s.gutter.fold.right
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
	folds := s.gutterFolds(snapshot, rowY, rowHeight, pitch)
	if foldLaneWidth > 0 {
		// The component still paints this lane, so clear it before applying
		// the application's fold style without disturbing the editor border.
		s.maskFoldLane(d, snapshot, rows, folds, pitch)
		lineX := foldLeft + float32(int((foldLaneWidth-gutterBadgeSize)/2)) + (gutterBadgeSize-1)/2
		for _, fold := range folds {
			d.Canvas.Fill(gfx.Rect{X: lineX, Y: fold.guideTop, Width: 1, Height: max(0, fold.guideBottom-fold.guideTop)}, gfx.RGB(122, 122, 122))
		}
		for _, fold := range folds {
			if fold.visible {
				drawGutterFoldButton(d.Canvas, fold.button, fold.collapsed)
			}
		}
	}

	bookmarkColor := gfx.RGB(215, 62, 62)
	lane := s.gutter.bookmark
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
func (s *EditorSurface) maskFoldLane(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot, rows []gutterRow, folds []gutterFold, pitch float32) {
	left := s.gutter.bookmark.left
	width := s.gutter.fold.right - left
	top, bottom := float32(-1), float32(-1)
	flush := func() {
		if bottom > top {
			s.coverGutterLane(d, snapshot, gfx.Rect{X: left, Y: top, Width: width, Height: bottom - top})
		}
		top, bottom = -1, -1
	}
	for _, row := range rows {
		covered := false
		for _, fold := range folds {
			if row.line >= fold.first && row.line <= fold.last {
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

// Preserve the existing guides for expanded folds. Marker.LastLine also
// includes expanded ranges that this view currently leaves without guides.
func foldLastLine(snapshot *components.CodeEditorSnapshot, header int) int {
	for _, line := range snapshot.FoldedLines {
		if line.Header == header {
			return line.LastLine
		}
	}
	if languages.IsINI(snapshot.Language) {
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

func (s *EditorSurface) gutterFolds(snapshot *components.CodeEditorSnapshot, rowY map[int]float32, rowHeight, pitch float32) []gutterFold {
	folds := make([]gutterFold, 0, len(snapshot.FoldMarkers))
	lane := s.gutter.fold
	rows := s.gutter.rows
	x := lane.left + float32(int((lane.right-lane.left-gutterBadgeSize)/2))
	for _, marker := range snapshot.FoldMarkers {
		top, visible := rowY[marker.Line]
		fold := gutterFold{
			first: marker.Line, last: foldLastLine(snapshot, marker.Line),
			visible: visible, collapsed: marker.Collapsed,
		}
		fold.guideTop = rows[0].top - 1
		if visible {
			fold.button = gfx.Rect{X: x, Y: top + float32(int((rowHeight-gutterBadgeSize)/2)), Width: gutterBadgeSize, Height: gutterBadgeSize}
			fold.guideTop = fold.button.Y + fold.button.Height
		} else if marker.Line > rows[0].line {
			// A header below the viewport has no visible guide yet.
			fold.guideBottom = fold.guideTop
			folds = append(folds, fold)
			continue
		}
		fold.guideBottom = fold.guideTop
		for _, row := range rows {
			if row.line > marker.Line && row.line <= fold.last {
				fold.guideBottom = row.top + pitch
			}
		}
		folds = append(folds, fold)
	}
	return folds
}

func drawGutterFoldButton(canvas *gfx.Canvas, button gfx.Rect, collapsed bool) {
	color := gfx.RGB(92, 92, 92)
	canvas.Fill(gfx.Rect{X: button.X, Y: button.Y, Width: button.Width, Height: 1}, color)
	canvas.Fill(gfx.Rect{X: button.X, Y: button.Y + button.Height - 1, Width: button.Width, Height: 1}, color)
	canvas.Fill(gfx.Rect{X: button.X, Y: button.Y, Width: 1, Height: button.Height}, color)
	canvas.Fill(gfx.Rect{X: button.X + button.Width - 1, Y: button.Y, Width: 1, Height: button.Height}, color)
	midX := button.X + (button.Width-1)/2
	midY := button.Y + (button.Height-1)/2
	canvas.Fill(gfx.Rect{X: button.X + 2, Y: midY, Width: button.Width - 4, Height: 1}, color)
	if collapsed {
		canvas.Fill(gfx.Rect{X: midX, Y: button.Y + 2, Width: 1, Height: button.Height - 4}, color)
	}
}
