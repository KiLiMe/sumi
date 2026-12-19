package app

import (
	"slices"
	"strings"

	"github.com/vivaui/viva/text"
)

// Bookmarks refer to logical lines so reflow and changes of font never move them.
type bookmarkSet struct {
	lines  []int
	cursor uint64
}

func (t *tab) bookmarkLines() []int {
	b := &t.bookmarks
	if len(b.lines) == 0 {
		return nil
	}
	edits, cursor, ok := t.doc.LineEditsSince(b.cursor, nil)
	b.cursor = cursor
	if !ok {
		// A missed journal window can no longer tell us which lines survived.
		b.lines = nil
		return nil
	}
	for _, e := range edits {
		b.update(e)
	}
	return b.lines
}

func (b *bookmarkSet) update(e text.LineEdit) {
	delta := e.InsertedLines - e.RemovedLines
	if delta == 0 {
		return
	}
	// A newline inserted at column zero pushes the original line down.
	// Replacements spanning several lines retain marks on corresponding rows.
	first := e.Line
	if !e.AtLineStart {
		first++
	}
	i, _ := slices.BinarySearch(b.lines, first)
	out := b.lines[:i]
	for _, line := range b.lines[i:] {
		switch {
		case line >= first+e.RemovedLines:
			line += delta
		case line >= first+e.InsertedLines:
			continue
		}
		out = append(out, line)
	}
	b.lines = out
}

func (t *tab) caretLine() int {
	return strings.Count(t.doc.String()[:t.doc.ByteOffset(t.doc.Caret())], "\n")
}

func (t *tab) toggleBookmarkAt(line int) {
	lines := t.bookmarkLines()
	if len(lines) == 0 {
		t.bookmarks.cursor = t.doc.TrackEdits()
	}
	i, found := slices.BinarySearch(lines, line)
	if found {
		t.bookmarks.lines = slices.Delete(lines, i, i+1)
	} else {
		t.bookmarks.lines = slices.Insert(lines, i, line)
	}
}

func (a *App) toggleBookmark() {
	t := a.current()
	t.toggleBookmarkAt(t.caretLine())
	a.redraw()
}

func (a *App) clearBookmarks() {
	a.current().bookmarks = bookmarkSet{}
	a.redraw()
}

func (a *App) gotoBookmark(back bool) {
	t := a.current()
	lines := t.bookmarkLines()
	if len(lines) == 0 {
		return
	}
	i, found := slices.BinarySearch(lines, t.caretLine())
	if back {
		i--
	} else if found {
		i++
	}
	line := lines[(i+len(lines))%len(lines)]
	offset := text.OffsetAt(t.doc.String(), text.Position{Line: line})
	t.doc.MoveTo(t.doc.RuneIndex(offset), false)
	t.view.Code.Reveal(offset)
	a.redraw()
}
