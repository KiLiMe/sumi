package ui

import (
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"

	"sumi/internal/languages"
)

func (s *EditorSurface) setINISections(language, value string) {
	s.iniSections = nil
	snapshot := &s.view.Snapshot
	snapshot.MarkLayers = nil
	if !languages.IsINI(language) {
		return
	}
	s.iniSections = languages.INISections(value)
	if len(s.iniSections) == 0 {
		return
	}
	spans := make([]text.Span, len(s.iniSections))
	for i, section := range s.iniSections {
		spans[i] = text.Span{Start: section.Start, End: section.End}
	}
	snapshot.MarkLayers = []components.CodeEditorMarkLayer{{Spans: spans, Color: iniSectionBackground()}}
}

func iniSectionBackground() gfx.Color {
	return gfx.RGBA(255, 176, 32, 0.72)
}

func (s *EditorSurface) drawINISectionTail(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot, bounds gfx.Rect) {
	if len(s.iniSections) == 0 || !snapshot.LineNumbers || len(s.gutter.rows) == 0 {
		return
	}
	color := iniSectionBackground()
	for _, section := range s.iniSections {
		for _, row := range s.gutter.rows {
			if row.line != section.Line {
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
