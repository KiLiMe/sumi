package ui

import (
	"slices"
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
)

func foldWidth(snap *components.CodeEditorSnapshot) float32 {
	if snap.FoldGutter || len(snap.FoldMarkers) > 0 {
		return gutterFoldWidth
	}
	return 0
}

func (s *EditorSurface) FoldAt(x, y float32) (int, bool) {
	snap := &s.view.Snapshot
	right := s.bookmarkLane.left
	if x < right-foldWidth(snap) || x >= right {
		return 0, false
	}
	line, ok := s.bookmarkLane.lineAt(y)
	if !snap.LineNumbers {
		// Hit the start of the visual row even when the text is scrolled horizontally.
		offset, hit := s.view.Code.OffsetAt(gfx.Point{X: x - s.view.Code.ScrollX(), Y: y})
		value := s.view.Document.String()
		if !hit || offset > len(value) || offset > 0 && value[offset-1] != '\n' {
			return 0, false
		}
		line = strings.Count(value[:offset], "\n")
	} else if !ok {
		return 0, false
	}
	_, ok = slices.BinarySearchFunc(snap.FoldMarkers, line, func(m components.CodeEditorFoldMarker, l int) int { return m.Line - l })
	return line, ok
}
