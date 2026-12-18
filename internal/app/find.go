package app

import (
	"strconv"
	"strings"

	"github.com/vivaui/viva/text"

	"sumi/internal/i18n"
	"sumi/internal/search"
	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

// searchOptionsFromSettings reads the remembered dialog options.
func searchOptionsFromSettings(s store.SearchSettings) search.Options {
	return search.Options{
		CaseSensitive:        s.CaseSensitive,
		WholeWord:            s.WholeWord,
		WordStart:            s.WordStart,
		Regexp:               s.Regexp,
		DotAll:               s.DotAll,
		TransformBackslashes: s.TransformBackslashes,
		Wildcard:             s.Wildcard,
	}
}

// searchSettingsOf is the dialog's options as settings.json keeps them.
func searchSettingsOf(f *uiw.FindState) store.SearchSettings {
	o := f.Session.Options
	return store.SearchSettings{
		CaseSensitive:        o.CaseSensitive,
		WholeWord:            o.WholeWord,
		WordStart:            o.WordStart,
		Regexp:               o.Regexp,
		DotAll:               o.DotAll,
		TransformBackslashes: o.TransformBackslashes,
		Wildcard:             o.Wildcard,
		NoWrap:               f.NoWrap,
		CloseAfter:           f.CloseAfter,
		Monospace:            f.Monospace,
	}
}

// storeFindOptions keeps the dialog's options between runs. The options are
// global to the window, so each frame of an open dialog writes what the check
// boxes changed, and closing writes the last state.
func (a *App) storeFindOptions(t *tab) {
	if t == nil {
		return
	}
	s := searchSettingsOf(&t.find)
	if s == a.settings.Search {
		return
	}
	a.settings.Search = s
	a.lastSettings.Search = s
	a.saveSettings()
}

// loadFindOptions puts the remembered options into the tab's dialog state.
func (a *App) loadFindOptions(t *tab) {
	s := a.settings.Search
	t.find.LoadOptions(searchOptionsFromSettings(s), s.NoWrap, s.CloseAfter, s.Monospace)
}

// Find opens the find dialog of the tab in front.
func (a *App) Find() { a.openFind(false) }

// Replace opens the find dialog with its replacement field.
func (a *App) Replace() { a.openFind(true) }

// openFind shows the dialog, seeded with the selection when it is a single
// short line, and puts the keyboard in the query field. Opening it while it is
// already open switches between finding and replacing.
func (a *App) openFind(replacing bool) {
	if a.settingsOpen || a.dialog.active || a.palette.open {
		return
	}
	t := a.current()
	if t == nil || t.loading {
		return
	}
	if t.find.Open {
		t.find.Replacing = replacing
		if replacing {
			t.find.ReplaceInitialized = true
		}
		t.find.Notice = ""
		t.find.FindHistoryOpen, t.find.ReplaceHistoryOpen = false, false
		t.find.FocusQuery = true
		t.find.QueryField.Select(0, t.find.Session.Query.RuneCount())
		a.redraw()
		return
	}
	sel := t.doc.Selection()
	start, end := t.doc.ByteOffset(sel.Start), t.doc.ByteOffset(sel.End)
	if start > end {
		start, end = end, start
	}
	t.find.HasSelection = end > start
	t.find.SelectionScope = search.Match{Start: start, End: end}
	t.find.Session.Scoped = false
	t.find.Session.Scope = search.Match{}
	a.loadFindOptions(t)
	if t.find.HasSelection && end-start <= 1<<20 {
		seed := selectedText(t.doc, sel)
		if !strings.ContainsAny(seed, "\r\n") {
			t.find.QueryField.SetText(seed)
		}
	}
	t.find.GotoOpen = false
	t.find.Open = true
	t.find.Replacing = replacing
	t.find.ReplaceInitialized = replacing || t.find.ReplaceInitialized
	t.find.Notice = ""
	t.find.FindHistoryOpen, t.find.ReplaceHistoryOpen = false, false
	t.find.FocusQuery = true
	t.find.FocusReplacement = false
	t.find.QueryField.Select(0, t.find.Session.Query.RuneCount())

	if t.find.Requery(t.doc) {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
	}
	a.redraw()
}

// closeFindDialog takes the dialog down and keeps the options it changed.
func (a *App) closeFindDialog(t *tab) {
	if t == nil {
		return
	}
	t.find.CloseDialog()
	a.storeFindOptions(t)
	a.restoreEditorFocus()
	a.redraw()
}

// FindClose is the dialog's Close button and Escape in its fields.
func (a *App) FindClose() { a.closeFindDialog(a.current()) }

// reconcileFind notices the dialog closed without an action, as Escape, the
// close button or a press on the scrim of the modal does, and gives the
// keyboard back to the editor.
func (a *App) reconcileFind() {
	if t := a.current(); t != nil && t.find.Advanced && !t.find.Open {
		a.closeFindDialog(t)
	}
}

// FindNext and FindPrevious step through the matches of the query. With the
// dialog closed they use the query and options it last had, like F3 in
// Notepad4; an empty query opens the dialog.
func (a *App) FindNext()     { a.findStep(a.current(), true) }
func (a *App) FindPrevious() { a.findStep(a.current(), false) }

func wrapNotice(forward bool) string {
	if forward {
		return i18n.T("searchWrapForward")
	}
	return i18n.T("searchWrapBackward")
}

func (a *App) findStep(t *tab, forward bool) {
	if t == nil || t.loading {
		return
	}
	if !t.find.Open {
		if t.find.Session.Empty() {
			a.openFind(false)
			return
		}
		t.find.Session.Update(t.doc.String())
		if t.find.Session.Err() != nil {
			a.say(i18n.T("searchInvalidRegex"))
			return
		}
		moved, wrapped := t.find.Session.Step(t.doc, forward, !t.find.NoWrap)
		if moved {
			t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
			if wrapped {
				a.say(wrapNotice(forward))
			}
		} else {
			a.say(i18n.T("searchNotFound"))
		}
		a.redraw()
		return
	}
	t.find.Sync(t.doc)
	t.find.Notice = ""
	t.find.FocusQuery = true
	moved, wrapped := t.find.Session.Step(t.doc, forward, !t.find.NoWrap)
	if moved {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
		a.rememberSearch(t, t.find.Replacing)
		if wrapped {
			t.find.Notice = wrapNotice(forward)
		}
	} else if !t.find.Session.Empty() && t.find.Session.Err() == nil {
		t.find.Notice = i18n.T("searchNotFound")
	}
	if t.find.CloseAfter && !t.find.Session.Empty() && t.find.Session.Err() == nil {
		a.closeFindDialog(t)
		return
	}
	a.redraw()
}

// FindAll marks the matches of the query, which the editor paints while the
// dialog is open, and says how many there are.
func (a *App) FindAll() {
	t := a.current()
	if t == nil || t.loading || !t.find.Open {
		return
	}
	t.find.Sync(t.doc)
	t.find.Notice = ""
	t.find.FocusQuery = true
	if t.find.Session.Empty() || t.find.Session.Err() != nil {
		a.redraw()
		return
	}
	a.rememberSearch(t, t.find.Replacing)
	count := len(t.find.Session.Matches())
	switch {
	case count == 0:
		t.find.Notice = i18n.T("searchNoResults")
	case t.find.Session.Truncated():
		t.find.Notice = i18n.F("searchFoundTruncated", map[string]any{"count": count})
	default:
		t.find.Notice = i18n.F("searchFound", map[string]any{"count": count})
	}
	if t.find.CloseAfter {
		a.closeFindDialog(t)
		return
	}
	a.redraw()
}

// FindReplace is the dialog's Replace button: replace the match under the
// selection, or move to the next match when the selection is not one.
func (a *App) FindReplace() {
	t := a.current()
	if t == nil || t.loading || t.readOnly || !t.find.Open {
		return
	}
	t.find.Sync(t.doc)
	t.find.Notice = ""
	if t.find.Replacing {
		t.find.FocusReplacement = true
	} else {
		t.find.FocusQuery = true
	}
	replaced, wrapped, edit := t.find.Session.ReplaceCurrent(t.doc, !t.find.NoWrap)
	if replaced {
		a.adjustSearchScope(t, edit)
		a.rememberSearch(t, true)
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
		if wrapped {
			t.find.Notice = wrapNotice(true)
		}
	} else {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Selection().Start))
		if wrapped {
			t.find.Notice = wrapNotice(true)
		}
	}
	if t.find.CloseAfter && !t.find.Session.Empty() && t.find.Session.Err() == nil {
		a.closeFindDialog(t)
		return
	}
	a.redraw()
}

// FindReplaceAll is the dialog's Replace All button.
func (a *App) FindReplaceAll() {
	t := a.current()
	if t == nil || t.loading || t.readOnly || !t.find.Open {
		return
	}
	t.find.Sync(t.doc)
	t.find.Notice = ""
	t.find.FocusQuery = true
	count, edit := t.find.Session.ReplaceAll(t.doc)
	if count > 0 {
		a.adjustSearchScope(t, edit)
		a.rememberSearch(t, true)
		line := i18n.F("searchReplaced", map[string]any{"count": count})
		t.find.Notice = line
		a.say(line)
	} else if !t.find.Session.Empty() && t.find.Session.Err() == nil {
		t.find.Notice = i18n.T("searchNotFound")
	}
	if t.find.CloseAfter && !t.find.Session.Empty() && t.find.Session.Err() == nil {
		a.closeFindDialog(t)
		return
	}
	a.redraw()
}

// FindReplaceInSelection is the dialog's In Selection button: replace every
// match inside the selection the editor held when the dialog opened.
func (a *App) FindReplaceInSelection() {
	t := a.current()
	if t == nil || t.loading || t.readOnly || !t.find.Open || !t.find.HasSelection {
		return
	}
	t.find.Sync(t.doc)
	if !t.find.HasSelection {
		return
	}
	t.find.Notice = ""
	t.find.FocusQuery = true
	count, edit := t.find.Session.ReplaceAllInRange(t.doc, t.find.SelectionScope)
	if count > 0 {
		a.adjustSearchScope(t, edit)
		a.rememberSearch(t, true)
		line := i18n.F("searchReplaced", map[string]any{"count": count})
		t.find.Notice = line
		a.say(line)
	} else if !t.find.Session.Empty() && t.find.Session.Err() == nil {
		t.find.Notice = i18n.T("searchNotFound")
	}
	if t.find.CloseAfter && !t.find.Session.Empty() && t.find.Session.Err() == nil {
		a.closeFindDialog(t)
		return
	}
	a.redraw()
}

// ReplaceNext is F4: replace the current match with the replacement the
// replace dialog last used. Before that dialog has run it opens it.
func (a *App) ReplaceNext() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	if t.readOnly && !t.find.Open {
		return
	}
	if !t.find.ReplaceInitialized || t.find.Session.Empty() {
		a.openFind(true)
		return
	}
	if t.find.Open {
		a.FindReplace()
		return
	}
	if t.readOnly {
		return
	}
	t.find.Session.Update(t.doc.String())
	if t.find.Session.Err() != nil {
		a.openFind(true)
		return
	}
	replaced, wrapped, edit := t.find.Session.ReplaceCurrent(t.doc, !t.find.NoWrap)
	if replaced {
		a.adjustSearchScope(t, edit)
		a.rememberSearch(t, true)
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
		if wrapped {
			a.say(wrapNotice(true))
		}
	} else {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Selection().Start))
	}
	a.redraw()
}

// SaveFindText is Alt+F3: use the selected text as the find text without
// opening the dialog.
func (a *App) SaveFindText() {
	if !a.saveSelectionAsFind(a.current(), false) {
		return
	}
}

// FindNextSelection and FindPreviousSelection are Ctrl+F3 and Ctrl+Shift+F3:
// search for the selection, or the word at the caret when there is none.
func (a *App) FindNextSelection() {
	t := a.current()
	if !a.saveSelectionAsFind(t, true) {
		return
	}
	a.findStep(t, true)
}

func (a *App) FindPreviousSelection() {
	t := a.current()
	if !a.saveSelectionAsFind(t, true) {
		return
	}
	a.findStep(t, false)
}

// saveSelectionAsFind copies the selection, or the word at the caret, into
// the query field as plain text and remembers the options.
func (a *App) saveSelectionAsFind(t *tab, selectWord bool) bool {
	if t == nil || t.loading {
		return false
	}
	value := t.doc.String()
	sel := t.doc.Selection()
	start, end := t.doc.ByteOffset(sel.Start), t.doc.ByteOffset(sel.End)
	if start > end {
		start, end = end, start
	}
	if start == end {
		if !selectWord {
			return false
		}
		wordStart, wordEnd := text.WordSpan(value, t.doc.ByteOffset(t.doc.Caret()))
		if wordStart == wordEnd {
			return false
		}
		t.doc.SetSelection(text.Range{Start: t.doc.RuneIndex(wordStart), End: t.doc.RuneIndex(wordEnd)})
		start, end = wordStart, wordEnd
	}
	if end-start <= 0 || end-start >= 1<<20 {
		return false
	}
	a.loadFindOptions(t)
	t.find.SetQuery(value[start:end])
	a.storeFindOptions(t)
	a.redraw()
	return true
}

// rememberSearch puts the dialog's query and replacement at the front of the
// recent history, as Notepad4 does when a dialog button runs.
func (a *App) rememberSearch(t *tab, withReplacement bool) {
	if t == nil {
		return
	}
	query := t.find.Session.Query.String()
	if query == "" {
		return
	}
	before := a.settings
	a.settings.SearchFindHistory = store.RememberSearch(a.settings.SearchFindHistory, query)
	if withReplacement {
		a.settings.SearchReplaceHistory = store.RememberSearch(a.settings.SearchReplaceHistory, t.find.Session.Replacement.String())
	}
	if !store.Equal(a.settings, before) {
		a.settingsChanged(before)
	}
}

// useFindHistory puts one remembered query or replacement into the dialog's
// field.
func (a *App) useFindHistory(which string, index int) {
	t := a.current()
	if t == nil || t.loading || !t.find.Open {
		return
	}
	if which == "q" {
		if index < 0 || index >= len(a.settings.SearchFindHistory) {
			return
		}
		t.find.QueryField.SetText(a.settings.SearchFindHistory[index])
		t.find.FocusQuery = true
	} else {
		if index < 0 || index >= len(a.settings.SearchReplaceHistory) {
			return
		}
		t.find.ReplacementField.SetText(a.settings.SearchReplaceHistory[index])
		t.find.FocusReplacement = true
	}
	t.find.Notice = ""
	if t.find.Requery(t.doc) {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
	}
	a.redraw()
}

// clearFindHistory empties one of the two histories.
func (a *App) clearFindHistory(which string) {
	before := a.settings
	if which == "q" {
		a.settings.SearchFindHistory = nil
	} else {
		a.settings.SearchReplaceHistory = nil
	}
	if !store.Equal(a.settings, before) {
		a.settingsChanged(before)
	}
}

// adjustSearchScope moves the captured selection across an edit the dialog
// made, so Selection only and In Selection keep covering the same text.
func (a *App) adjustSearchScope(t *tab, edit search.Edit) {
	f := &t.find
	if !f.HasSelection {
		return
	}
	f.SelectionScope = search.ShiftSpan(f.SelectionScope, edit)
	if f.SelectionScope.End <= f.SelectionScope.Start {
		f.HasSelection = false
		f.Session.Scoped = false
	}
}

// GoToLine opens the go-to-line field over the editor.
func (a *App) GoToLine() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	t.find.CloseDialog()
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
