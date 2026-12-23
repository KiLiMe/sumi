package app

import (
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
)

// The unit a drag gesture selects by, matching the click that started it.
const (
	dragUnitRune = iota
	dragUnitWord
	dragUnitLine
	dragUnitAltClick
	dragUnitRectangle
)

// editorDrag is the state of a primary-button selection gesture in the
// editor. The platform's native text service stays off while it runs: the
// editor lays out its own caret and selection, and the native service would
// otherwise rasterize the entire caret line through Pango on every move of a
// long line.
type editorDrag struct {
	active    bool
	anchor    int
	unit      int
	unitRange text.Range
}

// editorPointer handles pointer selection over the editor's text. Scrollbar
// drags are taken by the code editor before this handler sees them.
func (a *App) editorPointer(t *tab) func(gfx.PointerEvent) gfx.EventResult {
	return func(ev gfx.PointerEvent) gfx.EventResult {
		if !t.loading && ev.Kind == gfx.PointerDown && ev.Button == gfx.PointerButtonPrimary && t.surface != nil {
			if line, ok := t.surface.FoldAt(ev.X, ev.Y); ok {
				t.toggleFoldAt(line, a.invalid)
				a.takeFocus()
				return gfx.EventResult{Handled: true, Repaint: true}
			}
			if line, ok := t.surface.BookmarkAt(ev.X, ev.Y); ok {
				t.toggleBookmarkAt(line)
				a.takeFocus()
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		}
		if t.readOnly || t.loading || t.doc == nil || t.view == nil {
			return gfx.EventResult{}
		}
		switch ev.Kind {
		case gfx.PointerDown:
			if ev.Button != gfx.PointerButtonPrimary {
				return gfx.EventResult{}
			}
			index, ok := t.indexAt(ev.X, ev.Y)
			if !ok {
				return gfx.EventResult{}
			}
			t.beginDrag(index, ev.ClickCount, ev.Modifiers)
		case gfx.PointerMove:
			if !t.drag.active {
				return gfx.EventResult{}
			}
			if index, ok := t.indexAt(ev.X, ev.Y); ok {
				t.extendDrag(index)
			}
		case gfx.PointerUp:
			if !t.drag.active {
				return gfx.EventResult{}
			}
			if index, ok := t.indexAt(ev.X, ev.Y); ok {
				t.extendDrag(index)
			}
			t.drag = editorDrag{}
		case gfx.PointerExit:
			if !t.drag.active {
				return gfx.EventResult{}
			}
			t.drag = editorDrag{}
		default:
			return gfx.EventResult{}
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}
}

// indexAt is the rune index of the text under a window point.
func (t *tab) indexAt(x, y float32) (int, bool) {
	offset, ok := t.view.Code.OffsetAt(gfx.Point{X: x, Y: y})
	if !ok {
		return 0, false
	}
	return t.doc.RuneIndex(offset), true
}

// beginDrag starts a selection gesture at rune index. A double click takes the
// word under the index and a triple click its line, as the platform text
// service does; Shift extends from the fixed end of the current selection.
func (t *tab) beginDrag(index, clicks int, modifiers gfx.Modifiers) {
	t.drag = editorDrag{active: true, anchor: index}
	if modifiers&gfx.ModifierAlt != 0 {
		t.drag.unit = dragUnitAltClick
		t.doc.AddSelection(text.Range{Start: index, End: index})
		return
	}
	value := t.doc.String()
	if clicks <= 1 && modifiers&gfx.ModifierShift != 0 {
		selection := t.doc.Selection()
		anchor := selection.Start
		if selection.Start != selection.End && t.doc.Caret() == selection.Start {
			anchor = selection.End
		}
		t.drag.anchor = anchor
		t.doc.SetSelection(text.Range{Start: anchor, End: index})
		return
	}
	switch {
	case clicks >= 3:
		line := text.LineRange(value, index)
		t.drag.unit, t.drag.unitRange, t.drag.anchor = dragUnitLine, line, line.Start
		t.doc.SetSelection(line)
	case clicks == 2:
		word := text.WordRange(value, index)
		if t.blankRange(value, word) {
			t.doc.SetSelection(text.Range{Start: index, End: index})
			return
		}
		t.drag.unit, t.drag.unitRange, t.drag.anchor = dragUnitWord, word, word.Start
		t.doc.SetSelection(word)
	default:
		t.doc.SetSelection(text.Range{Start: index, End: index})
	}
}

// blankRange reports whether a rune range of value holds only whitespace.
func (t *tab) blankRange(value string, r text.Range) bool {
	start, end := t.doc.ByteOffset(r.Start), t.doc.ByteOffset(r.End)
	return strings.TrimSpace(value[start:end]) == ""
}

// extendDrag moves the live end of the gesture to index.
func (t *tab) extendDrag(index int) {
	if t.drag.unit == dragUnitAltClick && index == t.drag.anchor {
		return
	}
	if t.drag.unit == dragUnitAltClick || t.drag.unit == dragUnitRectangle {
		t.drag.unit = dragUnitRectangle
		selectRectangle(t.doc, t.drag.anchor, index, t.view.Snapshot.TabWidth)
		return
	}
	if t.drag.unit == dragUnitRune {
		t.doc.SetSelection(text.Range{Start: t.drag.anchor, End: index})
		return
	}
	t.doc.SetSelection(dragUnitSelection(t.doc.String(), index, t.drag.unit, t.drag.unitRange))
}

// dragUnitSelection keeps a double-clicked word or triple-clicked line whole
// as the pointer drags past it.
func dragUnitSelection(value string, index, unit int, anchor text.Range) text.Range {
	target := text.WordRange(value, index)
	if unit == dragUnitLine {
		target = text.LineRange(value, index)
	}
	switch {
	case index >= anchor.Start && index <= anchor.End:
		return anchor
	case index > anchor.End:
		return text.Range{Start: anchor.Start, End: target.End}
	default:
		return text.Range{Start: target.Start, End: anchor.End}
	}
}

// A wheel event moves the text under a stationary pointer without a PointerMove.
func (t *tab) dragScrolled(ev gfx.ScrollEvent) {
	if !t.drag.active {
		return
	}
	if index, ok := t.indexAt(ev.X, ev.Y); ok {
		t.extendDrag(index)
	}
}
