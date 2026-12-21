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

func TestFoldGutterLanes(t *testing.T) {
	a := testApp(t)
	a.settings.LineNumbers = true
	tab := a.place("colors.ini", codec.Decoded{Text: "[Custom Colors]\n01=#A349A4\n07=#00B050\n\n[Global Styles]\nDefault=font:$(Code)\n"})
	tab.toggleBookmarkAt(2)
	s := openResizeSession(t, a, 1)
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	var editor, fold, bookmark vgfx.Rect
	var buttons []vgfx.Rect
	for _, hit := range s.Snapshot().Hits {
		switch hit.Label {
		case "Editor":
			editor = hit.Bounds
		case "Fold gutter":
			fold = hit.Bounds
		case "Bookmark lane":
			bookmark = hit.Bounds
		case "Collapse fold":
			buttons = append(buttons, hit.Bounds)
		}
	}
	if editor.Width == 0 || fold.Width == 0 || bookmark.Width == 0 || len(buttons) == 0 {
		t.Fatalf("gutter hits missing: editor %+v fold %+v bookmark %+v buttons %v", editor, fold, bookmark, buttons)
	}
	// Notepad4 orders the margins line numbers, bookmarks, folds, so the
	// bookmark strip sits immediately before the fold lane.
	if absFloat(bookmark.X+bookmark.Width-fold.X) > 0.5 {
		t.Fatalf("bookmark lane %+v is not adjacent to fold lane %+v", bookmark, fold)
	}
	for _, button := range buttons {
		if button.X < bookmark.X || button.X+button.Width > fold.X+fold.Width {
			t.Fatalf("component fold button %+v outside the gutter lane %+v..%+v", button, bookmark, fold)
		}
	}
	img, err := s.Image()
	if err != nil {
		t.Skipf("no offscreen renderer: %v", err)
	}
	// The component's blue fold controls must be fully masked across the lane,
	// and the editor's focus border must stay intact above the gutter.
	for y := int(editor.Y) + 2; y < int(editor.Y+editor.Height)-2; y++ {
		for x := int(bookmark.X); x < int(fold.X+fold.Width); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if b>>8 > 180 && r>>8 < 90 && g>>8 < 140 {
				t.Fatalf("component fold paint leaks at %d,%d", x, y)
			}
		}
	}
	for x := int(bookmark.X); x < int(fold.X+fold.Width); x++ {
		r, g, b, _ := img.At(x, int(editor.Y)).RGBA()
		if r>>8 != 15 || g>>8 != 108 || b>>8 != 189 {
			t.Fatalf("editor border broken at %d,%d: %d,%d,%d", x, int(editor.Y), r>>8, g>>8, b>>8)
		}
	}
}

func absFloat(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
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

func TestINISectionFoldBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		want        []components.CodeEditorFoldRange
	}{
		{"empty", "", nil},
		{"empty-sections", "[one]\n[two]\n", nil},
		{"trailing-space", "[one]\nx=y\n\n \t\r\n", []components.CodeEditorFoldRange{{Header: 0, LastLine: 1}}},
		{"between-sections", "[one]\nx=y\n\n[two]\nz=w\n", []components.CodeEditorFoldRange{{Header: 0, LastLine: 2}, {Header: 3, LastLine: 4}}},
		{"crlf-unicode", " \t[中文]\r\nx=y\r\n[末]\r\nz=w\r\n", []components.CodeEditorFoldRange{{Header: 0, LastLine: 1}, {Header: 2, LastLine: 3}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, language := range []string{"INI", "properties", "iNi"} {
				if got := foldRangesForLanguage(tc.value, language); !slices.Equal(got, tc.want) {
					t.Fatalf("language %q ranges %+v, want %+v", language, got, tc.want)
				}
			}
		})
	}
}

func TestINISectionsHeadless(t *testing.T) {
	a := testApp(t)
	a.settings.LineNumbers = true
	value := " \t[中文]\nx=y\n\n[next]\nz=w\n"
	tab := a.place("sections.ini", codec.Decoded{Text: value})
	defer tab.cancelCount()
	tab.toggleBookmarkAt(1)
	s := openResizeSession(t, a, 1)
	frame := func() {
		t.Helper()
		if err := s.Frame(); err != nil {
			t.Fatal(err)
		}
		if tab.doc.String() != value || !slices.Equal(tab.bookmarkLines(), []int{1}) {
			t.Fatal("folding changed the document or bookmarks")
		}
	}
	frame()
	_, y := bookmarkPoint(t, s, tab, 0)
	clickFold := func() {
		t.Helper()
		for _, hit := range s.Snapshot().Hits {
			if hit.Label == "Fold gutter" {
				if err := s.Click(hit.Bounds.X+hit.Bounds.Width/2, y); err != nil {
					t.Fatal(err)
				}
				frame()
				return
			}
		}
		t.Fatal("fold lane missing")
	}
	clickFold()
	if folded := tab.view.Snapshot.FoldedLines; len(folded) != 1 || folded[0].Header != 0 || folded[0].LastLine != 2 {
		t.Fatalf("first section folded as %+v", folded)
	}
	clickFold()
	if len(tab.view.Snapshot.FoldedLines) != 0 {
		t.Fatal("section did not expand")
	}
	a.settings.LineNumbers = false
	frame()
	clickFold()
	if len(tab.view.Snapshot.FoldedLines) != 1 {
		t.Fatal("section did not collapse with hidden line numbers")
	}
}
