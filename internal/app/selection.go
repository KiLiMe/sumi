package app

import (
	"unicode"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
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
		if t.readOnly || t.loading || t.doc == nil || t.view == nil {
			return gfx.EventResult{}
		}
		switch ev.Kind {
		case gfx.PointerDown:
			if ev.Button != gfx.PointerButtonPrimary {
				return gfx.EventResult{}
			}
			offset, ok := t.view.Code.OffsetAt(gfx.Point{X: ev.X, Y: ev.Y})
			if !ok {
				return gfx.EventResult{}
			}
			t.beginDrag(t.doc.RuneIndex(offset), ev.ClickCount, ev.Modifiers)
			return gfx.EventResult{Handled: true, Repaint: true}
		case gfx.PointerMove:
			if !t.drag.active {
				return gfx.EventResult{}
			}
			offset, ok := t.view.Code.OffsetAt(gfx.Point{X: ev.X, Y: ev.Y})
			if !ok {
				return gfx.EventResult{Handled: true}
			}
			t.extendDrag(t.doc.RuneIndex(offset))
			return gfx.EventResult{Handled: true, Repaint: true}
		case gfx.PointerUp:
			if !t.drag.active {
				return gfx.EventResult{}
			}
			if offset, ok := t.view.Code.OffsetAt(gfx.Point{X: ev.X, Y: ev.Y}); ok {
				t.extendDrag(t.doc.RuneIndex(offset))
			}
			t.drag = editorDrag{}
			return gfx.EventResult{Handled: true, Repaint: true}
		case gfx.PointerExit:
			if !t.drag.active {
				return gfx.EventResult{}
			}
			t.drag = editorDrag{}
			return gfx.EventResult{Handled: true, Repaint: true}
		default:
			return gfx.EventResult{}
		}
	}
}

// beginDrag starts a selection gesture at rune index. A double click takes the
// word under the index and a triple click its line, as the platform text
// service does; Shift extends from the fixed end of the current selection.
func (t *tab) beginDrag(index, clicks int, modifiers gfx.Modifiers) {
	value := t.doc.String()
	t.drag = editorDrag{active: true, anchor: index}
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
		t.drag.unit, t.drag.unitRange, t.drag.anchor = 3, line, line.Start
		t.doc.SetSelection(line)
	case clicks == 2:
		word := text.WordRange(value, index)
		if rangeIsSpace(value, word) {
			t.doc.SetSelection(text.Range{Start: index, End: index})
			return
		}
		t.drag.unit, t.drag.unitRange, t.drag.anchor = 2, word, word.Start
		t.doc.SetSelection(word)
	default:
		t.doc.SetSelection(text.Range{Start: index, End: index})
	}
}

// extendDrag moves the live end of the gesture to index.
func (t *tab) extendDrag(index int) {
	if t.drag.unit == 0 {
		t.doc.SetSelection(text.Range{Start: t.drag.anchor, End: index})
		return
	}
	t.doc.SetSelection(dragUnitSelection(t.doc.String(), index, t.drag.unit, t.drag.unitRange))
}

// dragUnitSelection keeps a double-clicked word or triple-clicked line whole
// as the pointer drags past it.
func dragUnitSelection(value string, index, unit int, anchor text.Range) text.Range {
	target := text.WordRange(value, index)
	if unit == 3 {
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

// rangeIsSpace reports whether a rune range of value holds only whitespace.
func rangeIsSpace(value string, r text.Range) bool {
	index := 0
	for _, c := range value {
		if index >= r.End {
			break
		}
		if index >= r.Start && !unicode.IsSpace(c) {
			return false
		}
		index++
	}
	return true
}
