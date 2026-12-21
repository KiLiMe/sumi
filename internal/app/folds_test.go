package app

import (
	"slices"
	"testing"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	vgfx "github.com/vivaui/viva/gfx"

	"sumi/internal/codec"
)

func TestFoldRanges(t *testing.T) {
	value := "outer {\n  inner:\n    print(\"}\") // }\n\n  next\n}\nroot:\n\tchild\n\n"
	want := []components.CodeEditorFoldRange{{Header: 0, LastLine: 5}, {Header: 1, LastLine: 2}, {Header: 6, LastLine: 7}}
	if got := foldRanges(value); !slices.Equal(got, want) {
		t.Fatalf("ranges %v", got)
	}
}

func TestINIFoldRanges(t *testing.T) {
	value := "[Custom Colors]\n01=#A349A4\n07=#00B050\n\n[Global Styles]\nDefault=font:$(Code)\n"
	want := []components.CodeEditorFoldRange{{Header: 0, LastLine: 3}, {Header: 4, LastLine: 5}}
	if got := foldRangesForLanguage(value, "INI"); !slices.Equal(got, want) {
		t.Fatalf("ranges %v", got)
	}
}

func TestFoldHeadless(t *testing.T) {
	a := testApp(t)
	a.settings.LineNumbers = true
	tab := a.place("test.go", codec.Decoded{Text: "outer {\n  inner {\n    needle\n  }\n}\nafter\n"})
	s := openResizeSession(t, a, 1)
	check := func(want ...int) {
		t.Helper()
		if err := s.Frame(); err != nil {
			t.Fatal(err)
		}
		var got []int
		for _, r := range tab.view.Snapshot.FoldedLines {
			got = append(got, r.Header)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("folded %v want %v", got, want)
		}
	}
	check()
	_, y := bookmarkPoint(t, s, tab, 0)
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	var lane vgfx.Rect
	for _, hit := range s.Snapshot().Hits {
		if hit.Label == "Fold gutter" {
			lane = hit.Bounds
			break
		}
	}
	if lane.Width == 0 || lane.Height == 0 {
		t.Fatal("fold gutter hit missing")
	}
	foldX := lane.X + lane.Width/2
	if err := s.Move(foldX, y); err != nil {
		t.Fatal(err)
	}
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	if got := s.Snapshot().Cursor; got != vapp.CursorHand {
		t.Fatalf("fold lane cursor = %v, want hand", got)
	}
	if err := s.Move(foldX, y); err != nil {
		t.Fatal(err)
	}
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	if got := s.Snapshot().Cursor; got != vapp.CursorHand {
		t.Fatalf("fold cursor = %v, want hand", got)
	}
	if err := s.Click(foldX, y); err != nil {
		t.Fatal(err)
	}
	check(0)
	if len(tab.bookmarkLines()) != 0 {
		t.Fatal("fold click toggled bookmark")
	}
	for _, l := range s.Snapshot().Labels {
		if l.Value == "3" {
			t.Fatal("hidden line number painted")
		}
	}
	a.settings.LineNumbers = false
	check(0)
	for _, hit := range s.Snapshot().Hits {
		if hit.Label == "Fold gutter" {
			foldX = hit.Bounds.X + hit.Bounds.Width/2
			break
		}
	}
	if err := s.Click(foldX, y); err != nil {
		t.Fatal(err)
	}
	check()
	a.Do("foldAll")
	check(0)
	tab.find.Goto = "3"
	a.GoToLineApply()
	check()
	if err := s.Keys("Ctrl+Shift+["); err != nil {
		t.Fatal(err)
	}
	check(1)
	a.Do("foldAll")
	check(0)
	if err := s.Keys("Ctrl+Shift+["); err != nil {
		t.Fatal(err)
	}
	check(1)
	a.Do("foldAll")
	tab.find.Session.Query.Insert("needle")
	a.FindNext()
	check()
	if selectionText(tab) != "needle" {
		t.Fatal("search missed hidden text")
	}
	a.Do("foldAll")
	tab.doc.MoveTo(0, false)
	tab.doc.Insert("prefix\n")
	check(1)
	a.Do("unfoldAll")
	check()
}
