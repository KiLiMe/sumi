package app

import (
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/text"

	"sumi/internal/folding"
)

type foldSnapshot struct {
	lines   []components.CodeEditorFoldRange
	markers []components.CodeEditorFoldMarker
	levels  []folding.Line
}

type tabFolds struct {
	doc       *text.Editor
	lang      string
	state     components.CodeEditorFoldState
	snapshot  foldSnapshot
	selection text.Range
}

func (f *tabFolds) refresh() {
	f.snapshot.lines, f.snapshot.markers = f.state.Snapshot("", "", nil, nil)
}

func (t *tab) syncFolds() foldSnapshot {
	f := &t.folds
	// Native Sync reparses the whole document on edits. Bound work for large files.
	if t.doc == nil || t.loading || t.preview || len(t.doc.String()) > 2<<20 {
		*f = tabFolds{}
		return foldSnapshot{}
	}
	if f.doc != t.doc {
		*f = tabFolds{doc: t.doc, lang: t.lang}
	} else if f.lang != t.lang {
		// Changing the scheme changes the fold rules without changing the text.
		f.lang = t.lang
		f.state.Reset()
		f.snapshot = foldSnapshot{}
		f.selection = text.Range{}
	}
	value := t.doc.String()
	changed := f.state.Sync(value, func(source string) []components.CodeEditorFoldRange {
		result := folding.Compute(source, t.lang)
		if len(result.Ranges) > 0 {
			f.snapshot.levels = result.Lines
		} else {
			f.snapshot.levels = nil
		}
		ranges := make([]components.CodeEditorFoldRange, len(result.Ranges))
		for i, r := range result.Ranges {
			ranges[i] = components.CodeEditorFoldRange{Header: r.Header, LastLine: r.LastLine}
		}
		return ranges
	})
	sel := t.doc.Selection()
	if (changed || sel != f.selection) && len(f.snapshot.lines) > 0 {
		for _, p := range []int{sel.Start, sel.End} {
			line := strings.Count(value[:t.doc.ByteOffset(p)], "\n")
			if f.state.UnfoldContaining(line) {
				changed = true
			}
			if sel.Start == sel.End {
				break
			}
		}
	}
	f.selection = sel
	if changed {
		f.refresh()
	}
	return f.snapshot
}

func (t *tab) finishCollapse() {
	f := &t.folds
	f.refresh()
	if len(f.snapshot.lines) == 0 {
		return
	}
	line := t.caretLine()
	for _, r := range f.snapshot.lines {
		if line > r.Header && line <= r.LastLine {
			offset := text.OffsetAt(t.doc.String(), text.Position{Line: r.Header})
			t.doc.MoveTo(t.doc.RuneIndex(offset), false)
			f.selection = t.doc.Selection()
			break
		}
	}
}

func (t *tab) toggleFoldAt(line int) {
	t.syncFolds()
	if t.folds.state.Toggle(line) {
		t.finishCollapse()
	}
}

func (a *App) toggleFold() {
	t := a.current()
	if t == nil || len(t.syncFolds().markers) == 0 {
		return
	}
	if h, ok := t.folds.state.FoldContainingAt(t.caretLine()); ok {
		t.toggleFoldAt(h)
		a.redraw()
	}
}

func (a *App) foldAll() {
	t := a.current()
	if t == nil {
		return
	}
	for _, m := range t.syncFolds().markers {
		if !m.Collapsed {
			t.folds.state.SetCollapsed(m.Line, true)
		}
	}
	t.finishCollapse()
	a.redraw()
}

func (a *App) unfoldAll() {
	t := a.current()
	if t == nil {
		return
	}
	t.syncFolds()
	if t.folds.state.UnfoldAll() {
		t.folds.refresh()
		a.redraw()
	}
}
