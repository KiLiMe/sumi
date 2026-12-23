package ui

import (
	"slices"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/folding"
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

var (
	gutterGuideColor  = gfx.RGB(122, 122, 122)
	gutterButtonColor = gfx.RGB(92, 92, 92)
)

type foldMark uint8

const (
	foldMarkNone foldMark = iota
	foldMarkVLine
	foldMarkLCorner
	foldMarkTCorner
	foldMarkBoxMinus
	foldMarkBoxPlus
	foldMarkBoxMinusConnected
	foldMarkBoxPlusConnected
)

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
	if foldLaneWidth > 0 {
		// The component still paints this lane, so clear the whole reserved
		// strip before drawing the application's fold style. Covering every
		// row also removes a component guide that outlives its header.
		s.coverGutterLane(d, snapshot, gfx.Rect{
			X:      s.gutter.bookmark.left,
			Y:      d.Rect.Y + 2,
			Width:  foldRight - s.gutter.bookmark.left,
			Height: max(0, d.Rect.Height-4),
		})
		s.drawFoldGutter(d, snapshot, rows, rowHeight, pitch)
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

func (s *EditorSurface) drawFoldGutter(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot, rows []gutterRow, rowHeight, pitch float32) {
	lines := s.foldLines
	if len(lines) == 0 {
		return
	}
	lane := s.gutter.fold
	width := lane.right - lane.left
	buttonX := lane.left + float32(int((width-gutterBadgeSize)/2))
	lineX := buttonX + float32(int((gutterBadgeSize-1)/2))
	for i, row := range rows {
		line := row.line
		if line < 0 || line >= len(lines) {
			continue
		}
		collapsed := foldCollapsed(snapshot, line)
		mark := foldMarkAt(lines, line, collapsed)
		if mark == foldMarkNone {
			continue
		}
		top := row.top
		bottom := row.top + pitch
		if i+1 < len(rows) {
			bottom = rows[i+1].top
		}
		button := gfx.Rect{
			X:      buttonX,
			Y:      row.top + float32(int((rowHeight-gutterBadgeSize)/2)),
			Width:  gutterBadgeSize,
			Height: gutterBadgeSize,
		}
		centerY := button.Y + float32(int((gutterBadgeSize-1)/2))
		vertical := func(y, height float32) {
			if height > 0 {
				d.Canvas.Fill(gfx.Rect{X: lineX, Y: y, Width: 1, Height: height}, gutterGuideColor)
			}
		}
		stick := func() {
			start := lineX + 1
			end := lane.right - 1
			if end > start {
				d.Canvas.Fill(gfx.Rect{X: start, Y: centerY, Width: end - start, Height: 1}, gutterGuideColor)
			}
		}
		switch mark {
		case foldMarkVLine:
			vertical(top, bottom-top)
		case foldMarkLCorner:
			vertical(top, centerY-top+1)
			stick()
		case foldMarkTCorner:
			vertical(top, bottom-top)
			stick()
		case foldMarkBoxMinus:
			drawGutterFoldButton(d.Canvas, button, false)
			vertical(button.Y+button.Height, bottom-(button.Y+button.Height))
		case foldMarkBoxMinusConnected:
			vertical(top, button.Y-top)
			drawGutterFoldButton(d.Canvas, button, false)
			vertical(button.Y+button.Height, bottom-(button.Y+button.Height))
		case foldMarkBoxPlus:
			drawGutterFoldButton(d.Canvas, button, true)
		case foldMarkBoxPlusConnected:
			vertical(top, button.Y-top)
			drawGutterFoldButton(d.Canvas, button, true)
			vertical(button.Y+button.Height, bottom-(button.Y+button.Height))
		}
	}
}

// foldMarkAt follows Scintilla's MarginView::FoldingMark for the two flags
// Notepad4's JSON and INI lexers emit: a header line raises the level and a
// body line lowers the level on the next line. A sentinel of -1 stands for
// the level of a line past the document, which Scintilla reads as 0.
func foldMarkAt(lines []folding.Line, line int, collapsed bool) foldMark {
	if line < 0 || line >= len(lines) {
		return foldMarkNone
	}
	current := lines[line]
	next := -1
	if line+1 < len(lines) {
		next = lines[line+1].Level
	}
	if current.Header {
		if current.Level < next {
			expanded := !collapsed
			switch {
			case current.Level > 0 && expanded:
				return foldMarkBoxMinusConnected
			case current.Level > 0:
				return foldMarkBoxPlusConnected
			case expanded:
				return foldMarkBoxMinus
			default:
				return foldMarkBoxPlus
			}
		}
		if current.Level > 0 {
			return foldMarkVLine
		}
		return foldMarkNone
	}
	if current.Level > 0 {
		if next < current.Level {
			if next > 0 {
				return foldMarkTCorner
			}
			return foldMarkLCorner
		}
		return foldMarkVLine
	}
	return foldMarkNone
}

func foldCollapsed(snapshot *components.CodeEditorSnapshot, line int) bool {
	index, ok := slices.BinarySearchFunc(snapshot.FoldMarkers, line, func(m components.CodeEditorFoldMarker, l int) int {
		return m.Line - l
	})
	return ok && snapshot.FoldMarkers[index].Collapsed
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

func drawGutterFoldButton(canvas *gfx.Canvas, button gfx.Rect, collapsed bool) {
	color := gutterButtonColor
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
