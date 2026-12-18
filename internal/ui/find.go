package ui

import (
	"fmt"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/text/find"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/codeeditor"

	"sumi/internal/i18n"
)

// FindState is the find, replace and go-to-line bars of one tab, kept across
// frames: the session that searches the tab's text, the fields' editors and
// the wrapper control that draws the bar.
type FindState struct {
	Open      bool
	Replacing bool
	GotoOpen  bool
	// Goto is the text of the go-to-line field.
	Goto        string
	GotoInvalid bool
	// Notice is the line the bar says after a replacement, "" for none.
	Notice string
	// Session holds the query, replacement, options and matches.
	Session find.Session
	// Bar draws the find and replace bar; the app wires its callbacks.
	Bar *codeeditor.FindBar
	// FocusQuery and FocusGoto ask the drawing side to put the keyboard in
	// that field once it exists.
	FocusQuery bool
	FocusGoto  bool

	lastQuery   string
	lastOptions find.Options
}

// Sync searches again when the text changed, and moves to the first match when
// the query or its options changed. It reports whether it moved the editor's
// selection.
func (f *FindState) Sync(ed *text.Editor) bool {
	if ed == nil || !f.Open {
		return false
	}
	query, options := f.Session.Query.String(), f.Session.Options
	changed := query != f.lastQuery || options != f.lastOptions
	f.Session.Update(ed.String())
	if !changed {
		return false
	}
	f.lastQuery, f.lastOptions = query, options
	return f.Session.Seek(ed)
}

// Requery searches the editor's text for the current query at once and moves
// to the first match at or after the selection.
func (f *FindState) Requery(ed *text.Editor) bool {
	if ed == nil {
		return false
	}
	f.Session.Update(ed.String())
	f.lastQuery, f.lastOptions = f.Session.Query.String(), f.Session.Options
	return f.Session.Seek(ed)
}

// findBar declares the find and replace bar at the top right of the editor
// when it is open.
func findBar(f *FindState, tab Tab, acts Actions) {
	if f == nil || f.Bar == nil || !f.Open {
		return
	}
	snap := &f.Bar.Snapshot
	parts := f.Bar.Parts()
	focused := ui.Canvas().Focused()
	snap.Replacing = f.Replacing
	snap.Find = barInput(&f.Session.Query, i18n.T("searchText"), focused == parts.At(codeeditor.PartFind), false, true)
	snap.Replacement = barInput(&f.Session.Replacement, i18n.T("searchReplacementText"), focused == parts.At(codeeditor.PartReplacement), !f.Replacing || tab.ReadOnly, true)
	snap.MatchCase = f.Session.Options.CaseSensitive
	snap.WholeWord = f.Session.Options.WholeWord
	snap.Regexp = f.Session.Options.Regexp
	snap.Labels = components.FindBarLabels{
		Previous:      i18n.T("findPrevious"),
		Next:          i18n.T("findNext"),
		Close:         i18n.T("searchClose"),
		MatchCase:     i18n.T("searchMatchCase"),
		WholeWord:     i18n.T("searchWholeWord"),
		Regexp:        i18n.T("searchRegexp"),
		ToggleReplace: i18n.T("searchSwitchToFind"),
		ReplaceOne:    i18n.T("searchReplaceOnce"),
		ReplaceAll:    i18n.T("searchReplaceAll"),
	}
	snap.ReplaceOneText = i18n.T("searchReplaceOnce")
	snap.ReplaceAllText = i18n.T("searchReplaceAll")
	shown := codeeditor.Shown
	snap.Find.ID = shown
	snap.PreviousID = shown
	snap.NextID = shown
	snap.CloseID = shown
	snap.MatchCaseID = shown
	snap.WholeWordID = shown
	snap.RegexpID = shown
	snap.ToggleReplaceID = shown
	snap.Replacement.ID = gfx.ID{}
	snap.ReplaceOneID = gfx.ID{}
	snap.ReplaceAllID = gfx.ID{}
	if f.Replacing {
		snap.Replacement.ID = shown
		if !tab.ReadOnly {
			snap.ReplaceOneID = shown
			snap.ReplaceAllID = shown
		}
	} else {
		snap.Replacing = false
	}
	current, total := 0, 0
	if tab.Doc != nil {
		current, total = f.Session.Position(tab.Doc)
	}
	switch {
	case f.Session.Empty():
		snap.Status = ""
		snap.NoResults = false
	case f.Session.Err() != nil || total == 0:
		snap.Status = i18n.T("searchNoResults")
		snap.NoResults = true
	default:
		snap.Status = fmt.Sprintf("%d / %d", current, total)
	}
	snap.Disabled = total == 0
	if f.Notice != "" {
		snap.Status = f.Notice
	}

	barView := codeeditor.FindBarView("Find", f.Bar).Width(520)
	_ = barView
	if f.FocusQuery {
		if id := parts.At(codeeditor.PartFind); !id.IsZero() {
			ui.Canvas().RequestFocus(id)
			f.FocusQuery = false
		}
	}
	_ = acts
}

// barInput is the InputSnapshot of one field of the bar: the component paints
// its text, caret and selection, and the platform supplies only typing and
// the input method.
func barInput(ed *text.Editor, label string, focused, readOnly, shown bool) components.InputSnapshot {
	id := gfx.ID{}
	if shown {
		id = codeeditor.Shown
	}
	if ed == nil {
		return components.InputSnapshot{ID: id, Label: label, ReadOnly: readOnly}
	}
	value := ed.String()
	sel := ed.Selection()
	return components.InputSnapshot{
		ID: id, Label: label, Placeholder: label, Value: value,
		ReadOnly: readOnly, Focused: focused, HideEditorText: true,
		ShowCaret:      focused && !readOnly && sel.Start == sel.End,
		Caret:          ed.ByteOffset(ed.Caret()),
		SelectionStart: ed.ByteOffset(sel.Start),
		SelectionEnd:   ed.ByteOffset(sel.End),
	}
}

// gotoBar declares the go-to-line field at the top right of the editor.
func gotoBar(f *FindState, acts Actions) {
	if f == nil || !f.GotoOpen {
		return
	}
	t := *ui.PageTheme()
	ui.Row().FillWidth().PadX(8).PadTop(6).Items(ui.Center).Gap(8).Children(func() {
		ui.Row().Grow(1)
		field := ui.TextField(&f.Goto, i18n.T("goToLineLabel"), i18n.T("goToLinePlaceholder")).Width(250)
		field = field.OnKey(func(ev gfx.KeyEvent) gfx.EventResult {
			switch ev.Key {
			case gfx.KeyEnter:
				acts.Do("goToLineApply")
				return gfx.EventResult{Handled: true, Repaint: true}
			case gfx.KeyEscape:
				acts.Do("goToLineClose")
				return gfx.EventResult{Handled: true, Repaint: true}
			}
			return gfx.EventResult{}
		})
		if f.FocusGoto {
			field = field.RequestFocus()
			f.FocusGoto = false
		}
		_ = field
		if f.GotoInvalid {
			ui.Text(i18n.T("goToLineInvalid")).FontSize(11).Color(t.Danger)
		}
	})
}
