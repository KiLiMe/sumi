package app

import (
	"strings"
	"testing"

	vapp "github.com/vivaui/viva/app"
	vgfx "github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	vui "github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
	"sumi/internal/search"
)

func roleHit(d *vapp.Driver, label string, role vgfx.Role) (vgfx.Rect, bool) {
	for _, hit := range d.Snapshot().Hits {
		if hit.Label == label && hit.Role == role {
			return hit.Bounds, true
		}
	}
	return vgfx.Rect{}, false
}

func clickRole(t *testing.T, d *vapp.Driver, label string, role vgfx.Role) {
	t.Helper()
	b, ok := roleHit(d, label, role)
	if !ok {
		t.Fatalf("no %v hit %q", role, label)
	}
	if err := d.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
		t.Fatal(err)
	}
	d.Paint()
}

func clickButton(t *testing.T, d *vapp.Driver, label string) {
	t.Helper()
	clickRole(t, d, label, vgfx.RoleButton)
}

func setFindQuery(t *testing.T, a *App, value string) {
	t.Helper()
	a.current().find.QueryField.SetText(value)
}

func setFindReplacement(t *testing.T, a *App, value string) {
	t.Helper()
	a.current().find.ReplacementField.SetText(value)
}

func TestFindDialogLayoutAndFocus(t *testing.T) {
	a, driver, _ := openText(t, "one two one\n")
	if _, err := driver.ShortcutChord(vui.Primary, 'f'); err != nil {
		t.Fatal(err)
	}
	editor := driver
	driver = toolDriver(t, a, a.findPage, 540, 360)
	f := &a.current().find
	if !f.Open || f.Replacing {
		t.Fatalf("Ctrl+F gave open %v replacing %v", f.Open, f.Replacing)
	}
	for _, key := range []string{"searchMatchCase", "searchWholeWord", "searchWordStart", "searchRegexp", "searchRegexDotAll",
		"searchTransformBackslashes", "searchWildcard", "searchNoWrap", "searchCloseAfter", "searchMonospace"} {
		if _, ok := roleHit(driver, i18n.T(key), vgfx.RoleCheckbox); !ok {
			t.Errorf("dialog lacks checkbox %q", i18n.T(key))
		}
	}
	for _, key := range []string{"findNext", "findPrevious", "searchFindAll", "searchClose"} {
		if _, ok := roleHit(driver, i18n.T(key), vgfx.RoleButton); !ok {
			t.Errorf("find dialog lacks button %q", i18n.T(key))
		}
	}
	if err := driver.Type("one"); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if got := f.Session.Query.String(); got != "one" {
		t.Fatalf("query = %q", got)
	}
	a.FindAll()
	if got := len(f.Session.Matches()); got != 2 {
		t.Fatalf("matches = %d, want 2", got)
	}
	// The dialog switches to replacing and keeps the query.
	if _, err := driver.ShortcutChord(vui.Primary, 'h'); err != nil {
		t.Fatalf("Ctrl+H in the dialog: %v", err)
	}
	driver.Paint()
	if !f.Open || !f.Replacing {
		t.Fatalf("switch to replace open=%v replace=%v", f.Open, f.Replacing)
	}
	for _, key := range []string{"searchReplace", "searchReplaceAll", "searchReplaceInSelection"} {
		if _, ok := roleHit(driver, i18n.T(key), vgfx.RoleButton); !ok {
			t.Errorf("replace dialog lacks button %q", i18n.T(key))
		}
	}
	if _, ok := roleHit(driver, i18n.T("searchText"), vgfx.RoleTextField); !ok {
		t.Error("replace dialog lacks the query field")
	}
	if _, ok := roleHit(driver, i18n.T("searchReplacementText"), vgfx.RoleTextField); !ok {
		t.Error("replace dialog lacks the replacement field")
	}
	// Escape closes and typing goes back to the editor.
	if err := driver.Key(vgfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if f.Open {
		t.Fatal("Escape did not close the dialog")
	}
	editor.Paint()
	if err := editor.Type("X"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(a.current().doc.String(), "X") {
		t.Fatalf("typing after close gave %q", a.current().doc.String())
	}
}

func TestFindDialogWrapAndNoWrap(t *testing.T) {
	a, driver, _ := openText(t, "one two one")
	if _, err := driver.ShortcutChord(vui.Primary, 'f'); err != nil {
		t.Fatal(err)
	}
	driver = toolDriver(t, a, a.findPage, 540, 360)

	if err := driver.Type("one"); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	f := &a.current().find
	a.FindNext()
	if got := selectionText(a.current()); got != "one" || a.current().doc.Selection().Start != 0 {
		t.Fatalf("initial selection %q at %d", got, a.current().doc.Selection().Start)
	}
	if err := driver.Key(vgfx.KeyF3, 0); err != nil {
		t.Fatalf("F3 in the dialog: %v", err)
	}
	driver.Paint()
	if a.current().doc.Selection().Start != 8 {
		t.Fatalf("next match at %d", a.current().doc.Selection().Start)
	}
	a.Do("findNext")
	driver.Paint()
	if a.current().doc.Selection().Start != 0 {
		t.Fatalf("wrapped match at %d", a.current().doc.Selection().Start)
	}
	if !strings.Contains(f.Notice, i18n.T("searchWrapForward")) {
		t.Fatalf("wrap notice %q", f.Notice)
	}
	if err := driver.Key(vgfx.KeyEnter, vgfx.ModifierShift); err != nil {
		t.Fatalf("Shift+Enter: %v", err)
	}
	driver.Paint()
	if a.current().doc.Selection().Start != 8 || !strings.Contains(f.Notice, i18n.T("searchWrapBackward")) {
		t.Fatalf("backward wrap: selection %d notice %q", a.current().doc.Selection().Start, f.Notice)
	}
	// With Don't wrap around on, the search stops at the ends.
	clickRole(t, driver, i18n.T("searchNoWrap"), vgfx.RoleCheckbox)
	if !f.NoWrap {
		t.Fatal("Don't wrap around did not check")
	}
	// selection is on the last match; FindNext must not move.
	a.Do("findNext")
	driver.Paint()
	if a.current().doc.Selection().Start != 8 {
		t.Fatalf("no-wrap moved to %d", a.current().doc.Selection().Start)
	}
	if f.Notice != i18n.T("searchNotFound") {
		t.Fatalf("no-wrap notice %q", f.Notice)
	}
	if !a.settings.Search.NoWrap {
		t.Fatal("the option was not remembered in settings")
	}
}

func TestFindDialogOptions(t *testing.T) {
	a, driver, _ := openText(t, "cat concat cats cat\n")
	f := &a.current().find
	if _, err := driver.ShortcutChord(vui.Primary, 'f'); err != nil {
		t.Fatal(err)
	}
	driver = toolDriver(t, a, a.findPage, 540, 360)

	if err := driver.Type("cat"); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	a.FindAll()
	if got := len(f.Session.Matches()); got != 4 {
		t.Fatalf("plain matches %d", got)
	}
	clickRole(t, driver, i18n.T("searchWordStart"), vgfx.RoleCheckbox)
	driver.Paint()
	a.FindAll()
	if got := len(f.Session.Matches()); got != 3 {
		t.Fatalf("word-start matches %d", got)
	}
	clickRole(t, driver, i18n.T("searchWholeWord"), vgfx.RoleCheckbox)
	driver.Paint()
	a.FindAll()
	if got := len(f.Session.Matches()); got != 2 {
		t.Fatalf("word-start whole-word matches %d", got)
	}
	// Turning the regular expression on clears the incompatible options.
	clickRole(t, driver, i18n.T("searchRegexp"), vgfx.RoleCheckbox)
	driver.Paint()
	if !f.Session.Options.Regexp {
		t.Fatal("regexp did not turn on")
	}
	clickRole(t, driver, i18n.T("searchWildcard"), vgfx.RoleCheckbox)
	driver.Paint()
	if !f.Session.Options.Wildcard || f.Session.Options.Regexp {
		t.Fatalf("wildcard and regexp together: %+v", f.Session.Options)
	}
	f.Session.Options.Wildcard = false
	a.Do("find")
	driver.Paint()
	// Regexp dot matches newline.
	f.Session.Options.Regexp = true
	f.Session.Options.DotAll = true
	setFindQuery(t, a, "a.b")
	a.Do("findClose")
	driver.Paint()
	// Reopen and test dotall directly on a new text.
	a.current().doc.SetSelection(text.Range{})
	text1 := "a\nb axb"
	a.current().doc.ReplaceRange(text.Range{Start: 0, End: a.current().doc.RuneCount()}, text1)
	a.Find()
	setFindQuery(t, a, "a.b")
	f.Session.Options.Regexp = true
	f.Session.Options.DotAll = true
	driver.Paint()
	a.FindAll()
	if got := len(f.Session.Matches()); got != 2 {
		t.Fatalf("dotall matches %d, want 2", got)
	}
	f.Session.Options.DotAll = false
	driver.Paint()
	a.FindAll()
	if got := len(f.Session.Matches()); got != 1 {
		t.Fatalf("dot without dotall matches %d, want 1", got)
	}
}

func TestFindTransformBackslashesAndWildcard(t *testing.T) {
	a, driver, _ := openText(t, "one\ntwo one\\ntwo\n")
	f := &a.current().find
	a.Find()
	driver = toolDriver(t, a, a.findPage, 540, 360)
	setFindQuery(t, a, `one\ntwo`)
	driver.Paint()
	a.FindAll()
	if got := len(f.Session.Matches()); got != 1 {
		t.Fatalf("literal backslash matches %d, want 1", got)
	}
	clickRole(t, driver, i18n.T("searchTransformBackslashes"), vgfx.RoleCheckbox)
	driver.Paint()
	a.FindNext()
	if got := len(f.Session.Matches()); got != 1 || selectionText(a.current()) != "one\ntwo" {
		t.Fatalf("transformed matches %d selection %q", len(f.Session.Matches()), selectionText(a.current()))
	}
	// Wildcard mode reads * and ? as wildcards.
	setFindQuery(t, a, "o?e")
	driver.Paint()
	clickRole(t, driver, i18n.T("searchWildcard"), vgfx.RoleCheckbox)
	driver.Paint()
	a.FindAll()
	if got := len(f.Session.Matches()); got != 2 {
		t.Fatalf("wildcard matches %d, want 2", got)
	}
	f.Session.Options.TransformBackslashes = false
	setFindQuery(t, a, `one\ntwo`)
	driver.Paint()
	a.FindAll()
	if got := len(f.Session.Matches()); got != 1 {
		t.Fatalf("wildcard with backslashes matches %d", got)
	}
}

func TestReplaceDialogTemplatesAndButtons(t *testing.T) {
	a, driver, _ := openText(t, "a-1 b-2 a-3\n")
	f := &a.current().find
	if _, err := driver.ShortcutChord(vui.Primary, 'h'); err != nil {
		t.Fatal(err)
	}
	driver = toolDriver(t, a, a.findPage, 540, 360)
	if !f.Open || !f.Replacing {
		t.Fatal("Ctrl+H did not open the replace dialog")
	}
	setFindQuery(t, a, `(\w)-(\d)`)
	f.Session.Options.Regexp = true
	setFindReplacement(t, a, `\2:\1`)
	driver.Paint()
	clickButton(t, driver, i18n.T("searchReplaceAll"))
	driver.Paint()
	if got := a.current().doc.String(); got != "1:a 2:b 3:a\n" {
		t.Fatalf("replace all gave %q", got)
	}
	if f.Notice != i18n.F("searchReplaced", map[string]any{"count": 3}) {
		t.Fatalf("replace notice %q", f.Notice)
	}
	if len(a.settings.SearchFindHistory) == 0 || a.settings.SearchFindHistory[0] != `(\w)-(\d)` {
		t.Fatalf("find history %v", a.settings.SearchFindHistory)
	}
	if len(a.settings.SearchReplaceHistory) == 0 || a.settings.SearchReplaceHistory[0] != `\2:\1` {
		t.Fatalf("replace history %v", a.settings.SearchReplaceHistory)
	}
	// Replace once replaces the current match and moves on.
	a.current().doc.MoveTo(0, false)
	f.Session.Options.Regexp = false
	setFindQuery(t, a, "1:a")
	setFindReplacement(t, a, "one")
	driver.Paint()
	a.FindNext()
	clickButton(t, driver, i18n.T("searchReplace"))
	driver.Paint()
	if got := a.current().doc.String(); !strings.HasPrefix(got, "one 2:b") {
		t.Fatalf("replace once gave %q", got)
	}
}

func TestReplaceInSelectionAndSelectionOnly(t *testing.T) {
	a, driver, _ := openText(t, "one two one\none\n")
	t0 := a.current()
	// Select the first line.
	lenFirst := len("one two one")
	t0.doc.SetSelection(text.Range{Start: 0, End: lenFirst})
	if _, err := driver.ShortcutChord(vui.Primary, 'h'); err != nil {
		t.Fatal(err)
	}
	driver = toolDriver(t, a, a.findPage, 540, 360)
	f := &t0.find
	if !f.HasSelection {
		t.Fatal("dialog did not capture the selection")
	}
	setFindQuery(t, a, "one")
	setFindReplacement(t, a, "1")
	driver.Paint()
	clickButton(t, driver, i18n.T("searchReplaceInSelection"))
	driver.Paint()
	if got := t0.doc.String(); got != "1 two 1\none\n" {
		t.Fatalf("In Selection gave %q", got)
	}
	a.Do("findClose")
	driver.Paint()
	// Selection only limits the search to the captured range.
	t0.doc.ReplaceRange(text.Range{Start: 0, End: t0.doc.RuneCount()}, "one two one\none\n")
	t0.doc.SetSelection(text.Range{Start: 0, End: len("one two one")})
	a.Find()
	driver.Paint()
	if !f.HasSelection {
		t.Fatal("find dialog did not capture the selection")
	}
	setFindQuery(t, a, "one")
	driver.Paint()
	clickRole(t, driver, i18n.T("searchSelectionScope"), vgfx.RoleCheckbox)
	driver.Paint()
	if !f.Session.Scoped {
		t.Fatal("Selection only did not turn on")
	}
	a.FindAll()
	if got := len(f.Session.Matches()); got != 2 {
		t.Fatalf("selection-only matches %d, want 2", got)
	}
	a.Do("findClose")
	driver.Paint()
	// The dialog forgot the scope when it closed.
	if f.Session.Scoped || f.HasSelection {
		t.Fatal("closing kept the selection scope")
	}
}

func TestFindAllAndCloseAfter(t *testing.T) {
	a, driver, _ := openText(t, "one two one one\n")
	f := &a.current().find
	a.Find()
	driver = toolDriver(t, a, a.findPage, 540, 360)
	setFindQuery(t, a, "one")
	driver.Paint()
	clickButton(t, driver, i18n.T("searchFindAll"))
	driver.Paint()
	if f.Notice != i18n.F("searchFound", map[string]any{"count": 3}) {
		t.Fatalf("find all notice %q", f.Notice)
	}
	clickRole(t, driver, i18n.T("searchCloseAfter"), vgfx.RoleCheckbox)
	driver.Paint()
	if !f.CloseAfter {
		t.Fatal("Close after action did not check")
	}
	clickButton(t, driver, i18n.T("findNext"))
	driver.Paint()
	if f.Open {
		t.Fatal("Close after action kept the dialog open")
	}
}

func TestFindHistoryAndRememberedOptions(t *testing.T) {
	a, driver, _ := openText(t, "one two one\n")
	f := &a.current().find
	a.Find()
	driver = toolDriver(t, a, a.findPage, 540, 360)
	setFindQuery(t, a, "one")
	driver.Paint()
	a.Do("findNext")
	driver.Paint()
	if len(a.settings.SearchFindHistory) == 0 || a.settings.SearchFindHistory[0] != "one" {
		t.Fatalf("find history %v", a.settings.SearchFindHistory)
	}
	// Change a query and choose the remembered one from the history action.
	setFindQuery(t, a, "two")
	driver.Paint()
	a.Do("findHistory:q:0")
	driver.Paint()
	if got := f.Session.Query.String(); got != "one" {
		t.Fatalf("history choice set query %q", got)
	}
	// Options are remembered in settings when checked.
	clickRole(t, driver, i18n.T("searchMatchCase"), vgfx.RoleCheckbox)
	driver.Paint()
	if !a.settings.Search.CaseSensitive {
		t.Fatal("Match case was not remembered")
	}
	a.Do("findClearHistory:q")
	driver.Paint()
	if len(a.settings.SearchFindHistory) != 0 {
		t.Fatalf("history after clear %v", a.settings.SearchFindHistory)
	}
	// Closing and reopening keeps the remembered option.
	a.Do("findClose")
	driver.Paint()
	f.Session.Options.CaseSensitive = false
	a.Find()
	driver.Paint()
	if !f.Session.Options.CaseSensitive {
		t.Fatal("reopening did not load the remembered option")
	}
}

func TestSaveFindTextAndFindSelection(t *testing.T) {
	a, driver, _ := openText(t, "cat concat cat cats cat\n")
	t0 := a.current()
	// Select the first word and save it as the find text.
	t0.doc.SetSelection(text.Range{Start: 0, End: 3})
	a.Do("saveFindText")
	driver.Paint()
	if got := t0.find.Session.Query.String(); got != "cat" {
		t.Fatalf("saved find text %q", got)
	}
	// F3 finds the next occurrence without opening the dialog.
	t0.doc.SetSelection(text.Range{Start: 0, End: 3})
	a.Do("findNext")
	driver.Paint()
	if t0.find.Open {
		t.Fatal("F3 opened the dialog")
	}
	if a.current().doc.Selection().Start != 7 {
		t.Fatalf("F3 selected at %d", a.current().doc.Selection().Start)
	}
	// Ctrl+F3 with a caret in a word searches for the word.
	t0.doc.MoveTo(4, false)
	a.Do("findNextSelection")
	driver.Paint()
	if got := t0.find.Session.Query.String(); got != "concat" {
		t.Fatalf("selection find text %q", got)
	}
	// Ctrl+Shift+F3 goes backwards.
	a.Do("findPreviousSelection")
	driver.Paint()
	if got := selectionText(t0); got != "concat" {
		t.Fatalf("backward selection find selected %q", got)
	}
}

func TestReplaceNextKey(t *testing.T) {
	a, driver, _ := openText(t, "one two one\n")
	t0 := a.current()
	// Before the replace dialog has run, F4 opens it.
	a.Do("replaceNext")
	driver.Paint()
	if !t0.find.Open || !t0.find.Replacing {
		t.Fatal("F4 with no replacement did not open the replace dialog")
	}
	setFindQuery(t, a, "one")
	setFindReplacement(t, a, "1")
	driver.Paint()
	// Replace the current match, then close.
	a.FindNext()
	a.Do("findReplace")
	driver.Paint()
	if got := t0.doc.String(); got != "1 two one\n" {
		t.Fatalf("Replace gave %q", got)
	}
	a.Do("findClose")
	driver.Paint()
	// The next match is selected; F4 with the dialog closed replaces it.
	t0.doc.SetSelection(text.Range{Start: 6, End: 9})
	a.Do("replaceNext")
	driver.Paint()
	if got := t0.doc.String(); got != "1 two 1\n" {
		t.Fatalf("Replace Next gave %q", got)
	}
}

func TestFindScopeEscapes(t *testing.T) {
	a, driver, _ := openText(t, "one two one\n")
	f := &a.current().find
	a.Find()
	driver.Paint()
	setFindQuery(t, a, "one")
	f.Session.Options.Regexp = true
	driver.Paint()
	a.FindAll()
	if f.Session.Err() != nil {
		t.Fatal("valid regex reported an error")
	}
	setFindQuery(t, a, "(")
	driver.Paint()
	a.FindAll()
	if f.Session.Err() == nil {
		t.Fatal("invalid regex did not report an error")
	}
	if f.Session.Options != (search.Options{Regexp: true}) {
		t.Fatalf("options changed unexpectedly: %+v", f.Session.Options)
	}
}

func TestFindHistoryMenuAndClose(t *testing.T) {
	a, driver, _ := openText(t, "one two one\n")
	f := &a.current().find
	a.Find()
	editor := driver
	driver = toolDriver(t, a, a.findPage, 540, 360)
	setFindQuery(t, a, "one")
	driver.Paint()
	a.Do("findNext")
	driver.Paint()
	setFindQuery(t, a, "two")
	driver.Paint()
	clickRole(t, driver, i18n.T("searchQueryHistory"), vgfx.RoleButton)
	if !f.FindHistoryOpen {
		t.Fatal("history button did not open the menu")
	}
	item, ok := findHit(driver, "one")
	if !ok {
		t.Fatal("history menu has no entry for one")
	}
	if err := driver.Click(item.X+item.Width/2, item.Y+item.Height/2); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if got := f.Session.Query.String(); got != "one" {
		t.Fatalf("history menu choice gave %q", got)
	}
	clickButton(t, driver, i18n.T("searchClose"))
	if f.Open {
		t.Fatal("Close left the window open")
	}
	editor.Paint()
	if err := editor.Type("X"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.current().doc.String(), "X") {
		t.Fatalf("typing after close gave %q", a.current().doc.String())
	}
}

func TestFindDialogSwitchesModeWithShortcut(t *testing.T) {
	a, driver, _ := openText(t, "one two one\n")
	f := &a.current().find
	if _, err := driver.ShortcutChord(vui.Primary, 'h'); err != nil {
		t.Fatal(err)
	}
	driver = toolDriver(t, a, a.findPage, 540, 360)
	if !f.Open || !f.Replacing {
		t.Fatal("Ctrl+H did not open replace")
	}
	if _, err := driver.ShortcutChord(vui.Primary, 'f'); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if !f.Open || f.Replacing {
		t.Fatal("Ctrl+F did not switch back to find")
	}
}

func TestReplaceClipboardTemplate(t *testing.T) {
	a, driver, _ := openText(t, "one two one\n")
	driver.SetClipboard("X")
	f := &a.current().find
	a.Replace()
	driver.Paint()
	setFindQuery(t, a, "one")
	setFindReplacement(t, a, "^c")
	driver.Paint()
	a.Do("findReplaceAll")
	driver.Paint()
	if got := a.current().doc.String(); got != "X two X\n" {
		t.Fatalf("clipboard template gave %q", got)
	}
	if got := f.Session.Replacement.String(); got != "^c" {
		t.Fatalf("replacement field changed to %q", got)
	}
}

func TestSearchHelpInBothModes(t *testing.T) {
	for _, replace := range []bool{false, true} {
		a, _, _ := openText(t, "abc-12")
		a.openFind(replace)
		f := &a.current().find
		f.QueryField.SetText(`(\w+)-(\d+)`)
		f.ReplacementField.SetText(`$2:$1`)
		d := toolDriver(t, a, a.findPage, 540, 360)
		topics := []string{"helpRegexp", "helpEscapes", "helpWildcard"}
		if replace {
			topics = append(topics, "helpReplacement")
		}
		for i, topic := range topics {
			clickButton(t, d, i18n.T(topic))
			d.Paint()
			if f.Help != topic {
				t.Fatalf("expected %s help", topic)
			}
			if i%2 == 0 {
				if err := d.Key(vgfx.KeyEscape, 0); err != nil {
					t.Fatal(err)
				}
			} else {
				clickButton(t, d, i18n.T("helpBack"))
			}
			d.Paint()
			if f.Help != "" || !f.Open || f.Replacing != replace || f.Session.Query.String() != `(\w+)-(\d+)` || f.Session.Replacement.String() != `$2:$1` {
				t.Fatalf("%s lost dialog state", topic)
			}
		}
	}
}

func TestSeparateCloseAfterReplace(t *testing.T) {
	a, _, _ := openText(t, "one one")
	a.Replace()
	d := toolDriver(t, a, a.findPage, 540, 360)
	setFindQuery(t, a, "one")
	setFindReplacement(t, a, "two")
	d.Paint()
	clickRole(t, d, i18n.T("searchCloseAfterReplace"), vgfx.RoleCheckbox)
	d.Paint()
	a.FindNext()
	if !a.current().find.Open {
		t.Fatal("navigation closed replace window")
	}
	a.FindReplaceAll()
	if a.current().find.Open || a.current().doc.String() != "two two" {
		t.Fatal("replace all did not close")
	}
	a.Find()
	if a.current().find.CloseAfter || !a.current().find.CloseAfterReplace {
		t.Fatal("mode preferences not independent")
	}
}

func TestOpeningFindKeepsViewportUntilCommand(t *testing.T) {
	a, d, _ := openText(t, strings.Repeat("hello world\n", 200))
	tb := a.current()
	setFindQuery(t, a, "hello")
	tb.view.Code.SetScrollY(330)
	d.Paint()
	scroll, sel := tb.view.Code.ScrollY(), tb.doc.Selection()
	if scroll == 0 {
		t.Fatal("expected a scrolled document")
	}
	check := func() {
		t.Helper()
		d.Paint()
		if tb.find.Session.Searched() || tb.doc.Selection() != sel || tb.view.Code.ScrollY() != scroll {
			t.Fatalf("unexpected search or movement: %v %v %v", tb.find.Session.Searched(), tb.doc.Selection(), tb.view.Code.ScrollY())
		}
	}
	a.Find()
	check()
	a.Replace()
	check()
	a.settings.SearchFindHistory = []string{"world"}
	a.useFindHistory("q", 0)
	check()
	a.FindNext()
	d.Paint()
	if selectionText(tb) != "world" || len(tb.find.Session.Matches()) != 200 {
		t.Fatal("explicit search did not find world")
	}
	setFindQuery(t, a, "hello")
	d.Paint()
	if tb.find.Session.Searched() || len(tb.find.Session.Matches()) != 0 || selectionText(tb) != "world" {
		t.Fatal("stale matches or automatic navigation")
	}
	a.FindClose()
	tb.doc.SetSelection(sel)
	d.Paint()
	tb.view.Code.SetScrollY(scroll)
	d.Paint()
	a.Replace()
	check()
}

func TestGotoOffsetUsesCachedLineStarts(t *testing.T) {
	value := "one\n中文\nthird\n"
	starts := []int{0, strings.Index(value, "中文"), strings.Index(value, "third"), len(value)}
	for _, test := range []struct {
		line, column int
		want         string
	}{
		{0, 0, "one"},
		{1, 1, "文"},
		{2, 2, "ird"},
		{3, 0, ""},
	} {
		offset := gotoOffset(value, test.line, test.column, starts)
		if got := value[offset:]; test.want != "" && !strings.HasPrefix(got, test.want) {
			t.Fatalf("line %d column %d offset %d = %q, want prefix %q", test.line, test.column, offset, got, test.want)
		}
	}
}

func TestGotoOffsetFallbackMatchesTextOffsetAt(t *testing.T) {
	value := "one\n中文\nthird"
	for _, position := range []text.Position{{Line: 0, Column: 0}, {Line: 1, Column: 2}, {Line: 2, Column: 4}} {
		got := gotoOffset(value, position.Line, position.Column, nil)
		want := text.OffsetAt(value, position)
		if got != want {
			t.Fatalf("position %+v offset %d, want %d", position, got, want)
		}
	}
}
