package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// PagedLine is one visible row of a large file read through the paged viewer.
type PagedLine struct {
	Number    int // 0-based
	Text      string
	Clipped   bool
	Match     bool
	MatchFrom int // byte offsets within Text
	MatchTo   int
}

// PagedView is what the window draws for a large file: one window of lines,
// the caret, and the file's indexing progress.
type PagedView struct {
	Lines        []PagedLine
	TopLine      int
	TotalLines   int
	Indexed      bool
	IndexedBytes int64
	TotalBytes   int64
	CaretLine    int
	CaretColumn  int
	LineNumbers  bool
	FontFamily   string
	FontSize     float32
	TabSize      int
	Language     string
	Encoding     string
	Ending       string
	Zoom         int
	ReadOnly     bool
}

// PagedSurface declares the paged viewer control and routes its keys, wheel
// and pointer gestures back to the app as actions.
type PagedSurface struct {
	view     *PagedView
	Act      func(string)
	handlers ui.Handlers
	drawFn   func(*ui.DrawContext)
	wired    bool

	content   gfx.Rect
	cellWidth float32
	lineH     float32
	track     gfx.Rect
	thumb     gfx.Rect
	dragging  bool
	dragOff   float32
}

func NewPagedSurface() *PagedSurface { return &PagedSurface{} }

func (s *PagedSurface) act(id string) {
	if s.Act != nil {
		s.Act(id)
	}
}

func (s *PagedSurface) prepare() {
	if s.wired {
		return
	}
	s.wired = true
	s.handlers.Cursor = gfx.PointerCursorText
	s.handlers.Key = func(ev gfx.KeyEvent) gfx.EventResult {
		if ev.Release || ev.Modifiers&(gfx.ModifierControl|gfx.ModifierMeta|gfx.ModifierAlt) != 0 {
			return gfx.EventResult{}
		}
		var key string
		switch ev.Key {
		case gfx.KeyUp:
			key = "up"
		case gfx.KeyDown:
			key = "down"
		case gfx.KeyPageUp:
			key = "pageup"
		case gfx.KeyPageDown:
			key = "pagedown"
		case gfx.KeyHome:
			key = "home"
		case gfx.KeyEnd:
			key = "end"
		default:
			return gfx.EventResult{}
		}
		s.act("pagedKey:" + key)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	s.handlers.Scroll = func(ev gfx.ScrollEvent) gfx.EventResult {
		if s.view == nil || s.lineH <= 0 || ev.DeltaY == 0 {
			return gfx.EventResult{}
		}
		steps := ev.DeltaY / s.lineH
		lines := int(math.Round(float64(steps)))
		if lines == 0 {
			if ev.DeltaY > 0 {
				lines = 1
			} else {
				lines = -1
			}
		}
		s.act("pagedScroll:" + strconv.Itoa(lines))
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	s.handlers.Pointer = func(ev gfx.PointerEvent) gfx.EventResult {
		view := s.view
		if view == nil || s.lineH <= 0 {
			return gfx.EventResult{}
		}
		switch ev.Kind {
		case gfx.PointerDown:
			if ev.Button != gfx.PointerButtonPrimary {
				return gfx.EventResult{}
			}
			if s.track.Width > 0 && ev.X >= s.track.X && ev.X < s.track.X+s.track.Width && ev.Y >= s.track.Y && ev.Y <= s.track.Y+s.track.Height {
				if ev.Y >= s.thumb.Y && ev.Y <= s.thumb.Y+s.thumb.Height {
					s.dragging = true
					s.dragOff = ev.Y - s.thumb.Y
				} else {
					s.dragging = true
					s.dragOff = s.thumb.Height / 2
					s.dragScrollbar(ev.Y)
				}
				return gfx.EventResult{Handled: true, Repaint: true}
			}
			if ev.Y >= s.content.Y && ev.Y < s.content.Y+s.content.Height {
				line := view.TopLine + int((ev.Y-s.content.Y)/s.lineH)
				s.act("pagedClick:" + strconv.Itoa(line))
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		case gfx.PointerMove:
			if s.dragging {
				s.dragScrollbar(ev.Y)
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		case gfx.PointerUp:
			if s.dragging {
				s.dragging = false
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		}
		return gfx.EventResult{}
	}
	s.drawFn = s.draw
}

func (s *PagedSurface) dragScrollbar(y float32) {
	view := s.view
	if view == nil || s.track.Height <= 0 {
		return
	}
	travel := s.track.Height - s.thumb.Height
	if travel <= 0 {
		return
	}
	thumbY := max(s.track.Y, min(y-s.dragOff, s.track.Y+travel))
	ratio := (thumbY - s.track.Y) / travel
	total := max(view.TotalLines, 1)
	rows := s.visibleRows()
	line := int(math.Round(float64(ratio) * float64(max(total-rows, 0))))
	s.act("pagedTop:" + strconv.Itoa(line))
}

func (s *PagedSurface) visibleRows() int {
	if s.lineH <= 0 {
		return 1
	}
	return max(1, int(s.content.Height/s.lineH))
}

func (s *PagedSurface) Box() ui.Box {
	s.prepare()
	return ui.Control("Editor", &s.handlers).Draw(s.drawFn)
}

func (s *PagedSurface) draw(d *ui.DrawContext) {
	view := s.view
	if view == nil {
		return
	}
	theme := d.Theme
	d.Canvas.Fill(d.Rect, theme.Background)
	fontSize := view.FontSize
	if fontSize <= 0 {
		fontSize = theme.Metrics.FontSizeM
	}
	face := gfx.MonoSystem
	if view.FontFamily != "" {
		face = gfx.MonoFamily(view.FontFamily)
	}
	cellW, lineH := d.Canvas.MonoCellSize(fontSize, face)
	if cellW <= 0 {
		cellW = fontSize * 0.6
	}
	if lineH <= 0 {
		lineH = fontSize * 1.4
	}
	s.cellWidth, s.lineH = cellW, lineH
	padX, padY := float32(6), float32(8)
	scrollW := float32(10)
	numbersWidth := float32(0)
	totalDigits := len(strconv.Itoa(max(view.TotalLines, 1)))
	if view.LineNumbers {
		numbersWidth = cellW*float32(totalDigits) + 14
	}
	content := gfx.Rect{
		X:      d.Rect.X + numbersWidth + padX,
		Y:      d.Rect.Y + padY,
		Width:  max(0, d.Rect.Width-numbersWidth-padX-scrollW-padX),
		Height: max(0, d.Rect.Height-2*padY),
	}
	s.content = content
	textStyle := gfx.TextStyle{Mono: true, MonoFace: face, Size: fontSize, Color: theme.Foreground}
	numberStyle := gfx.TextStyle{Mono: true, MonoFace: face, Size: fontSize * 0.86, Color: theme.MutedForeground}
	rows := max(1, int(content.Height/lineH))
	visible := min(len(view.Lines), rows)

	d.Canvas.Clip(content)
	for i := 0; i < visible; i++ {
		line := view.Lines[i]
		y := content.Y + float32(i)*lineH
		row := gfx.Rect{X: content.X, Y: y, Width: content.Width, Height: lineH}
		if line.Number == view.CaretLine {
			d.Canvas.Fill(row, theme.Hover)
		}
		value := line.Text
		if line.Clipped {
			if !strings.HasSuffix(value, "…") {
				value += "…"
			}
		}
		if line.Match {
			from, to := min(line.MatchFrom, len(line.Text)), min(line.MatchTo, len(line.Text))
			if from < to {
				x0 := content.X + d.Canvas.TextWidthStyle(line.Text[:from], textStyle)
				w := d.Canvas.TextWidthStyle(line.Text[from:to], textStyle)
				d.Canvas.Fill(gfx.Rect{X: x0, Y: y, Width: w, Height: lineH}, theme.Selection)
			}
		}
		d.Canvas.Label(value, gfx.Rect{X: content.X, Y: y, Width: content.Width, Height: lineH}, textStyle)
		if line.Number == view.CaretLine {
			col := max(1, view.CaretColumn)
			pos, runeCol := 0, 1
			for pos < len(line.Text) && runeCol < col {
				_, size := utf8.DecodeRuneInString(line.Text[pos:])
				if size <= 0 {
					break
				}
				pos += size
				runeCol++
			}
			x := content.X + d.Canvas.TextWidthStyle(line.Text[:pos], textStyle)
			if x < content.X+content.Width {
				d.Canvas.Fill(gfx.Rect{X: x, Y: y, Width: 1, Height: lineH}, theme.Primary)
			}
		}
	}
	d.Canvas.Unclip()

	if view.LineNumbers {
		for i := 0; i < visible; i++ {
			line := view.Lines[i]
			y := content.Y + float32(i)*lineH
			d.Canvas.LabelAligned(strconv.Itoa(line.Number+1),
				gfx.Rect{X: d.Rect.X + 4, Y: y, Width: numbersWidth - 8, Height: lineH},
				numberStyle, gfx.AlignRight)
		}
	}

	track := gfx.Rect{X: d.Rect.X + d.Rect.Width - scrollW - 2, Y: content.Y, Width: scrollW - 2, Height: content.Height}
	s.track = track
	total := max(view.TotalLines, rows)
	thumbH := min(track.Height, max(float32(24), track.Height*float32(rows)/float32(total)))
	if total <= rows {
		thumbH = track.Height
	}
	travel := max(0, track.Height-thumbH)
	ratio := float32(0)
	if maxTop := max(total-rows, 0); maxTop > 0 {
		ratio = float32(min(view.TopLine, maxTop)) / float32(maxTop)
	}
	thumb := gfx.Rect{X: track.X, Y: track.Y + travel*ratio, Width: track.Width, Height: thumbH}
	s.thumb = thumb
	if total > rows || !view.Indexed {
		d.Canvas.Fill(track, theme.Card)
		d.Canvas.Fill(thumb, theme.MutedForeground)
	}
}

// pagedStatus is the short index note shown in the status bar while a paged
// file is still being scanned.
func pagedStatus(view *PagedView) string {
	if view == nil || view.Indexed {
		return ""
	}
	return fmt.Sprintf("%d%%", min(100, max(0, int(100*view.IndexedBytes/max(view.TotalBytes, 1)))))
}
