package search

import "github.com/vivaui/viva/text"

// Session is the state behind the find and replace dialog: the two text fields
// as editors, the options, the optional selection scope, and the matches of the
// query in the text being searched. The application hands the fields to the
// dialog, calls Update when the text may have changed, and acts on the dialog's
// buttons with Step, Seek, ReplaceCurrent and ReplaceAll.
//
// The zero value is ready. It is not safe for concurrent use.
type Session struct {
	// Query and Replacement are the editors of the dialog's two fields.
	Query, Replacement text.Editor
	// Options say how the query is read. Change them freely; the next Update
	// searches again.
	Options Options
	// Scoped limits matches and replacements to Scope, a byte span of the
	// text, while Selection only is on.
	Scoped bool
	Scope  Match
	// Clipboard supplies the replacement when the field holds Notepad4's ^c
	// template: the field keeps ^c and each action reads the clipboard.
	Clipboard func() (string, error)

	compiled  *Query
	err       error
	matches   []Match
	truncated bool

	seen struct {
		valid   bool
		pattern string
		options Options
		scoped  bool
		scope   Match
		value   string
	}
}

// Reset keeps the document baseline for selection scope without running a search.
func (session *Session) Reset(value string) {
	session.seen.valid = false
	session.seen.value = value
	session.compiled, session.err = nil, nil
	session.matches, session.truncated = session.matches[:0], false
}

// Searched distinguishes a pending query from a completed search with no matches.
func (session *Session) Searched() bool { return session.seen.valid }

func (session *Session) TextChanged(value string) bool { return session.seen.value != value }

func (session *Session) Current(value string) bool {
	return session.seen.valid && session.seen.pattern == session.Query.String() && session.seen.options == session.Options &&
		session.seen.scoped == session.Scoped && session.seen.scope == session.Scope && session.seen.value == value
}

// Update evaluates an explicit search command, reusing current results.
func (session *Session) Update(value string) bool {
	if session.Current(value) {
		return false
	}
	pattern := session.Query.String()
	session.seen.valid, session.seen.pattern, session.seen.options = true, pattern, session.Options
	session.seen.scoped, session.seen.scope, session.seen.value = session.Scoped, session.Scope, value
	session.compiled, session.err = Compile(pattern, session.Options)
	session.matches, session.truncated = session.matches[:0], false
	if session.err != nil {
		session.compiled = nil
		return true
	}
	scope := Match{Start: 0, End: len(value)}
	if session.Scoped {
		scope = session.Scope
	}
	session.matches, session.truncated = session.compiled.MatchesInRange(session.matches, value, scope, 0)
	return true
}

// Matches are the matches of the query in the text last given to Update, in
// order, valid until the next Update.
func (session *Session) Matches() []Match { return session.matches }

// Truncated reports that there were more matches than Matches holds.
func (session *Session) Truncated() bool { return session.truncated }

// Err is why the query is not a valid regular expression, or nil.
func (session *Session) Err() error { return session.err }

// Empty reports whether the query field is empty.
func (session *Session) Empty() bool { return session.Query.RuneCount() == 0 }

// Position is the number of the match the editor's selection is, counted from
// one, and zero when the selection is not on a match, and how many matches
// there are: the "3 of 12" of the dialog.
func (session *Session) Position(editor *text.Editor) (current, total int) {
	selection := editor.Selection()
	return Index(session.matches, editor.ByteOffset(selection.Start), editor.ByteOffset(selection.End)) + 1, len(session.matches)
}

func (session *Session) selectMatch(editor *text.Editor, match Match) {
	editor.SetSelection(text.Range{Start: editor.RuneIndex(match.Start), End: editor.RuneIndex(match.End)})
}

// replacementTemplate is the replacement field's text, with Notepad4's ^c
// standing for the clipboard.
func (session *Session) replacementTemplate() string {
	template := session.Replacement.String()
	if template == "^c" && session.Clipboard != nil {
		if value, err := session.Clipboard(); err == nil {
			return value
		}
		return ""
	}
	return template
}

// Seek selects the first match at or after the start of the editor's selection,
// wrapping to the first when wrap is on: what typing in the query field does,
// so the editor follows the search from where it was. It reports whether there
// was a match and it moved the selection.
func (session *Session) Seek(editor *text.Editor, wrap bool) bool {
	if len(session.matches) == 0 {
		return false
	}
	offset := editor.ByteOffset(editor.Selection().Start)
	low, high := 0, len(session.matches)
	for low < high {
		middle := (low + high) / 2
		if session.matches[middle].Start < offset {
			low = middle + 1
		} else {
			high = middle
		}
	}
	wrapped := low == len(session.matches)
	if wrapped {
		if !wrap {
			return false
		}
		low = 0
	}
	session.selectMatch(editor, session.matches[low])
	return true
}

// Step selects the match after the editor's selection, or before it when
// forward is false, wrapping around the ends when wrap is on. It reports
// whether it moved and whether it had to wrap.
func (session *Session) Step(editor *text.Editor, forward, wrap bool) (moved, wrapped bool) {
	if len(session.matches) == 0 {
		return false, false
	}
	selection := editor.Selection()
	start, end := editor.ByteOffset(selection.Start), editor.ByteOffset(selection.End)
	index := Index(session.matches, start, end)
	var target int
	if forward {
		if index >= 0 {
			target = index + 1
		} else {
			low, high := 0, len(session.matches)
			for low < high {
				middle := (low + high) / 2
				if session.matches[middle].Start < end {
					low = middle + 1
				} else {
					high = middle
				}
			}
			target = low
		}
		if target >= len(session.matches) {
			if !wrap {
				return false, false
			}
			target, wrapped = 0, true
		}
	} else {
		if index >= 0 {
			target = index - 1
		} else {
			low, high := 0, len(session.matches)
			for low < high {
				middle := (low + high) / 2
				if session.matches[middle].Start < start {
					low = middle + 1
				} else {
					high = middle
				}
			}
			target = low - 1
		}
		if target < 0 {
			if !wrap {
				return false, false
			}
			target, wrapped = len(session.matches)-1, true
		}
	}
	session.selectMatch(editor, session.matches[target])
	return true, wrapped
}

// ReplaceCurrent replaces the match the editor's selection is on with the
// replacement field's text as one undo unit and selects the next match. When
// the selection is not on a match it only goes to the next one, as the dialog's
// Replace button does. It reports whether it replaced, whether selecting the
// following match wrapped, and the edit it applied.
func (session *Session) ReplaceCurrent(editor *text.Editor, wrap bool) (replaced, wrapped bool, edit Edit) {
	selection := editor.Selection()
	start, end := editor.ByteOffset(selection.Start), editor.ByteOffset(selection.End)
	index := Index(session.matches, start, end)
	if index < 0 || session.compiled == nil {
		_, wrapped = session.Step(editor, true, wrap)
		return false, wrapped, Edit{}
	}
	value := editor.String()
	match := session.matches[index]
	replacement := session.compiled.Replacement(value, match, session.replacementTemplate())
	editor.ReplaceRange(selection, replacement)
	edit = Edit{Start: match.Start, End: match.End, Text: replacement}
	if session.Scoped {
		session.Scope = ShiftSpan(session.Scope, edit)
	}
	session.Update(editor.String())
	if len(session.matches) == 0 {
		return true, false, edit
	}
	offset := editor.ByteOffset(editor.Caret())
	low, high := 0, len(session.matches)
	for low < high {
		middle := (low + high) / 2
		if session.matches[middle].Start < offset {
			low = middle + 1
		} else {
			high = middle
		}
	}
	if low == len(session.matches) {
		if !wrap {
			return true, false, edit
		}
		low, wrapped = 0, true
	}
	session.selectMatch(editor, session.matches[low])
	return true, wrapped, edit
}

// ReplaceAll replaces every match with the replacement field's text as one
// undo unit, respecting Selection only, and returns how many it replaced and
// the edit it applied.
func (session *Session) ReplaceAll(editor *text.Editor) (count int, edit Edit) {
	if session.compiled == nil || session.compiled.Empty() {
		return 0, Edit{}
	}
	value := editor.String()
	scope := Match{Start: 0, End: len(value)}
	if session.Scoped {
		scope = session.Scope
	}
	edit, count = session.compiled.ReplaceAllInRangeEdit(value, session.replacementTemplate(), scope)
	if count == 0 {
		return 0, Edit{}
	}
	editor.ReplaceRange(text.Range{Start: editor.RuneIndex(edit.Start), End: editor.RuneIndex(edit.End)}, edit.Text)
	if session.Scoped {
		session.Scope = ShiftSpan(session.Scope, edit)
	}
	session.Update(editor.String())
	return count, edit
}

// ReplaceAllInRange replaces every match wholly inside scope with the
// replacement field's text as one undo unit, as the dialog's In Selection
// button does, and returns how many it replaced and the edit it applied.
func (session *Session) ReplaceAllInRange(editor *text.Editor, scope Match) (count int, edit Edit) {
	if session.compiled == nil || session.compiled.Empty() {
		return 0, Edit{}
	}
	edit, count = session.compiled.ReplaceAllInRangeEdit(editor.String(), session.replacementTemplate(), scope)
	if count == 0 {
		return 0, Edit{}
	}
	editor.ReplaceRange(text.Range{Start: editor.RuneIndex(edit.Start), End: editor.RuneIndex(edit.End)}, edit.Text)
	if session.Scoped {
		session.Scope = ShiftSpan(session.Scope, edit)
	}
	session.Update(editor.String())
	return count, edit
}
