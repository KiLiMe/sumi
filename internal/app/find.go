package app

import (
	"strconv"
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui/codeeditor"
	"github.com/vivaui/viva/window"

	"sumi/internal/i18n"
)

// Find opens the find bar of the tab in front.
func (a *App) Find() { a.openFind(false) }

// Replace opens the find bar with its replacement row.
func (a *App) Replace() { a.openFind(true) }

// openFind shows the bar, seeded with the selection when it is a word or a
// short line, and puts the keyboard in the query field.
func (a *App) openFind(replacing bool) {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	t.find.GotoOpen = false
	t.find.Open = true
	t.find.Replacing = t.find.Replacing && replacing || replacing
	if sel := t.doc.Selection(); sel.Start != sel.End && sel.End-sel.Start <= 256 {
		seed := selectedText(t.doc, sel)
		if !strings.ContainsAny(seed, "\r\n") {
			query := text.NewEditor(seed)
			query.SetSelection(text.Range{End: query.RuneCount()})
			t.find.Session.Query = *query
		}
	}
	end := t.find.Session.Query.RuneCount()
	t.find.Session.Query.SetSelection(text.Range{Start: end, End: end})
	t.find.Notice = ""
	t.find.FocusQuery = true
	if t.find.Requery(t.doc) {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
	}
	a.redraw()
}

// closeFind takes the bar down and gives the keyboard back to the editor.
func (a *App) closeFind(t *tab) {
	t.find.Open = false
	t.find.Replacing = false
	t.find.FocusQuery = false
	t.find.Notice = ""
	if t == a.current() {
		a.takeFocus()
	}
	a.redraw()
}

// FindNext and FindPrevious step through the matches of the open query.
func (a *App) FindNext()     { a.findStep(a.current(), true) }
func (a *App) FindPrevious() { a.findStep(a.current(), false) }

func (a *App) findStep(t *tab, forward bool) {
	if t == nil || t.loading {
		return
	}
	if !t.find.Open {
		a.openFind(false)
		return
	}
	if t.find.Sync(t.doc) && forward {
		// Sync moved to the first match; Enter then goes to the next one.
	}
	if t.find.Session.Step(t.doc, forward) {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
	}
	a.redraw()
}

// queryChanged searches again after a query or an option changed.
func (a *App) queryChanged(t *tab) {
	t.find.Notice = ""
	if t.find.Requery(t.doc) {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
	}
	a.redraw()
}

func (a *App) replaceCurrent(t *tab) {
	if t == nil || t.loading || t.readOnly {
		return
	}
	t.find.Sync(t.doc)
	if t.find.Session.ReplaceCurrent(t.doc) {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
	}
	t.find.Notice = ""
	a.redraw()
}

func (a *App) replaceAll(t *tab) {
	if t == nil || t.loading || t.readOnly {
		return
	}
	t.find.Sync(t.doc)
	count := t.find.Session.ReplaceAll(t.doc)
	if count > 0 {
		line := i18n.F("searchReplaced", map[string]any{"count": count})
		t.find.Notice = line
		a.say(line)
	} else {
		t.find.Notice = ""
	}
	a.redraw()
}

// findBarText connects the query and replacement fields to the platform text
// service. The component paints their text; the platform only supplies typing
// and the input method.
func (a *App) findBarText(t *tab) func(window.TextInputContext) *window.TextInput {
	return func(ctx window.TextInputContext) *window.TextInput {
		if t.find.Bar == nil {
			return nil
		}
		parts := t.find.Bar.Parts()
		var editor *text.Editor
		switch ctx.ID {
		case parts.At(codeeditor.PartFind):
			editor = &t.find.Session.Query
		case parts.At(codeeditor.PartReplacement):
			if !t.find.Replacing || t.readOnly {
				return nil
			}
			editor = &t.find.Session.Replacement
		default:
			return nil
		}
		return &window.TextInput{Editor: editor}
	}
}

// findBarKey handles the bar's own keys: Enter and Shift+Enter step, Escape
// closes, and the open chords bring the bar back.
func (a *App) findBarKey(t *tab) func(gfx.KeyEvent) gfx.EventResult {
	return func(ev gfx.KeyEvent) gfx.EventResult {
		handled := gfx.EventResult{Handled: true, Repaint: true}
		if command, ok := components.FindBarCommandForKey(ev, true); ok {
			switch command {
			case components.FindBarOpen:
				a.openFind(false)
			case components.FindBarOpenReplace:
				a.openFind(true)
			case components.FindBarNext:
				a.findStep(t, true)
			case components.FindBarPrevious:
				a.findStep(t, false)
			case components.FindBarCloseCommand:
				a.closeFind(t)
			}
			return handled
		}
		return gfx.EventResult{}
	}
}

// findBarPointer handles the bar's buttons.
func (a *App) findBarPointer(t *tab) func(gfx.PointerEvent) gfx.EventResult {
	return func(ev gfx.PointerEvent) gfx.EventResult {
		if ev.Kind != gfx.PointerDown || ev.Button != gfx.PointerButtonPrimary || t.find.Bar == nil {
			return gfx.EventResult{}
		}
		handled := gfx.EventResult{Handled: true, Repaint: true}
		parts := t.find.Bar.Parts()
		switch ev.Target {
		case parts.At(codeeditor.PartPrevious):
			a.findStep(t, false)
		case parts.At(codeeditor.PartNext):
			a.findStep(t, true)
		case parts.At(codeeditor.PartClose):
			a.closeFind(t)
		case parts.At(codeeditor.PartMatchCase):
			t.find.Session.Options.CaseSensitive = !t.find.Session.Options.CaseSensitive
			a.queryChanged(t)
		case parts.At(codeeditor.PartWholeWord):
			t.find.Session.Options.WholeWord = !t.find.Session.Options.WholeWord
			a.queryChanged(t)
		case parts.At(codeeditor.PartRegexp):
			t.find.Session.Options.Regexp = !t.find.Session.Options.Regexp
			a.queryChanged(t)
		case parts.At(codeeditor.PartToggleReplace):
			t.find.Replacing = !t.find.Replacing
			a.redraw()
		case parts.At(codeeditor.PartReplaceOne):
			a.replaceCurrent(t)
		case parts.At(codeeditor.PartReplaceAll):
			a.replaceAll(t)
		default:
			return gfx.EventResult{}
		}
		return handled
	}
}

// GoToLine opens the go-to-line field over the editor.
func (a *App) GoToLine() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	t.find.Open = false
	t.find.GotoOpen = true
	t.find.Goto = ""
	t.find.GotoInvalid = false
	t.find.FocusGoto = true
	a.redraw()
}

// GoToLineApply jumps to the line, or line and column, the field holds.
func (a *App) GoToLineApply() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	line, column, ok := parseLineColumn(t.find.Goto)
	value := t.doc.String()
	lines := strings.Count(value, "\n") + 1
	if !ok || line < 1 || line > lines {
		t.find.GotoInvalid = true
		t.find.FocusGoto = true
		a.redraw()
		return
	}
	offset := text.OffsetAt(value, text.Position{Line: line - 1, Column: max(column-1, 0)})
	t.doc.MoveTo(t.doc.RuneIndex(offset), false)
	t.view.Code.Reveal(offset)
	t.find.GotoOpen = false
	t.find.GotoInvalid = false
	a.takeFocus()
	a.redraw()
}

// GoToLineClose takes the go-to-line field down.
func (a *App) GoToLineClose() {
	if t := a.current(); t != nil {
		t.find.GotoOpen = false
		t.find.GotoInvalid = false
	}
	a.takeFocus()
	a.redraw()
}

// parseLineColumn reads "12" or "12:5" (or "12,5"); a line without a column
// is column 1.
func parseLineColumn(value string) (line, column int, ok bool) {
	linePart, columnPart, found := strings.Cut(value, ":")
	if !found {
		linePart, columnPart, _ = strings.Cut(value, ",")
	}
	line, err := strconv.Atoi(strings.TrimSpace(linePart))
	if err != nil {
		return 0, 0, false
	}
	if strings.TrimSpace(columnPart) == "" {
		return line, 1, true
	}
	column, err = strconv.Atoi(strings.TrimSpace(columnPart))
	if err != nil || column < 1 {
		return 0, 0, false
	}
	return line, column, true
}
