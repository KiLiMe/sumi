package app

import (
	"testing"

	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
)

func TestBracketNavigation(t *testing.T) {
	a := testApp(t)
	tab := a.place("sample.go", codec.Decoded{Text: "甲(🙂(乙))[]末{"})
	defer tab.cancelCount()
	tab.readOnly = true
	d := tab.doc
	for _, tc := range []struct {
		at, to int
		inside string
	}{
		{1, 7, "🙂(乙)"}, {2, 7, "🙂(乙)"}, {3, 6, "乙"}, {6, 3, "乙"}, {7, 1, "🙂(乙)"}, {8, 9, ""}, {9, 7, ""}, {11, 11, ""},
	} {
		d.MoveTo(tc.at, false)
		a.jumpBracket()
		if d.Caret() != tc.to || d.Selection().Start != d.Selection().End {
			t.Errorf("jump from %d got %v, want %d", tc.at, d.Selection(), tc.to)
		}
		d.MoveTo(tc.at, false)
		a.selectBracket()
		if got := selectedText(d, d.Selection()); got != tc.inside {
			t.Errorf("select from %d got %q caret %d", tc.at, got, d.Caret())
		}
	}
	if d.CanUndo() {
		t.Fatal("navigation added history")
	}
}

func TestBlockCommentToggle(t *testing.T) {
	for _, tc := range []struct {
		name, lang, input string
		sel               text.Range
		want, inner       string
	}{
		{"reverse", "Go", "甲乙\n🙂末", text.Range{Start: 4, End: 1}, "甲/*乙\n🙂*/末", "乙\n🙂"},
		{"line", "HTML", "首\n  中\n末", text.Range{Start: 4, End: 4}, "首\n<!--  中-->\n末", "  中"},
		{"outer", "Lua", "甲--[[乙]]末", text.Range{Start: 1, End: 8}, "甲乙末", "乙"},
		{"inner", "CSS", "甲/*乙*/末", text.Range{Start: 3, End: 4}, "甲乙末", "乙"},
		{"blank", "Go", "首\n\n末", text.Range{Start: 2, End: 2}, "首\n/**/\n末", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			tab := a.place("sample.txt", codec.Decoded{Text: tc.input})
			defer tab.cancelCount()
			tab.lang = tc.lang
			d := tab.doc
			d.SetSelection(tc.sel)
			original := d.Selection()
			check := func(want string) {
				t.Helper()
				if d.String() != want || selectedText(d, d.Selection()) != tc.inner {
					t.Fatalf("got %q selection %v, want %q inner %q", d.String(), d.Selection(), want, tc.inner)
				}
			}
			a.toggleBlockComment()
			check(tc.want)
			if tc.sel.Start > tc.sel.End && d.Caret() != d.Selection().Start {
				t.Fatal("lost selection direction")
			}
			a.toggleBlockComment()
			check(tc.input)
			d.Undo()
			check(tc.want)
			d.Undo()
			if d.String() != tc.input || d.Selection() != original || d.Caret() != tc.sel.End || d.CanUndo() {
				t.Fatalf("undo got %q %v caret %d", d.String(), d.Selection(), d.Caret())
			}
		})
	}
}

func TestBlockCommentProtection(t *testing.T) {
	a := testApp(t)
	tab := a.place("sample.txt", codec.Decoded{Text: "内容"})
	defer tab.cancelCount()
	for _, tc := range []struct {
		lang              string
		loading, readOnly bool
	}{{"Python", false, false}, {"unknown", false, false}, {"Go", true, false}, {"Go", false, true}} {
		tab.lang, tab.loading, tab.readOnly = tc.lang, tc.loading, tc.readOnly
		a.toggleBlockComment()
		if canBlockComment(tab) || tab.doc.CanUndo() || tab.doc.String() != "内容" {
			t.Errorf("unexpected edit permission or change for %+v", tc)
		}
	}
}
