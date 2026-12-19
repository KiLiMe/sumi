package ui

import (
	"strconv"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

type LineChange uint8

const (
	LineModified LineChange = iota + 1
	LineSaved
)

type Guides struct {
	Indent, EOL, WrapSymbols, History bool
	Column                            int
	Changes                           []LineChange
}

func decorationWidth(snap *components.CodeEditorSnapshot) float32 {
	if d, ok := snap.Decorations.(*components.CodeEditorDecorations); ok && d != nil {
		return d.GutterWidth
	}
	return 0
}

func (s *EditorSurface) setGuides(g Guides, ending string) {
	snap := &s.view.Snapshot
	snap.ShowIndentGuides = g.Indent
	snap.ShowEOL = g.EOL
	snap.EOLLabel = lineEndingName(ending)
	snap.ShowWrapSymbol = g.WrapSymbols && snap.Wrap
	s.guideColumn = g.Column
	snap.Decorations = nil
	if !g.History {
		return
	}
	d := &s.decorations
	d.GutterWidth = 6
	d.GutterBars = d.GutterBars[:0]
	first, last := s.view.Code.VisibleLines()
	s.guideFirst, s.guideLast = first, last
	for i := first; i <= last && i < len(g.Changes); i++ {
		change := g.Changes[i]
		if change == 0 {
			continue
		}
		color := gfx.RGB(220, 139, 28)
		if change == LineSaved {
			color = gfx.RGB(38, 157, 92)
		}
		d.GutterBars = append(d.GutterBars, components.CodeEditorGutterBar{Line: i, Fill: color, JoinBefore: i > 0 && g.Changes[i-1] == change, JoinAfter: i+1 < len(g.Changes) && g.Changes[i+1] == change})
	}
	snap.Decorations = d
}

func (s *EditorSurface) drawGuide(d *ui.DrawContext) {
	snap := &s.view.Snapshot
	if snap.Decorations != nil {
		// The visible range is known only after Paint follows the caret.
		if first, last := s.view.Code.VisibleLines(); first != s.guideFirst || last != s.guideLast {
			d.Canvas.RequestFrame()
		}
	}
	if s.guideColumn == 0 {
		return
	}
	cell, _ := d.Canvas.MonoCellSize(snap.FontSize, snap.MonoFace)
	left := s.bookmarkLane.left
	if snap.LineNumbers {
		digits := max(2, len(strconv.Itoa(s.view.Code.LineCount())))
		left = s.bookmarkLane.right + float32(digits+2)*cell
	}
	x := left + cell*float32(s.guideColumn) - s.view.Code.ScrollX()
	if x < left || x >= d.Rect.X+d.Rect.Width-14 {
		return
	}
	c := d.Theme.MutedForeground
	c.Alpha *= 0.32
	d.Canvas.Fill(gfx.Rect{X: x, Y: d.Rect.Y + 2, Width: 1, Height: max(0, d.Rect.Height-16)}, c)
}
