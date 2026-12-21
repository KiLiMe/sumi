package app

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
)

func TestBookmarkEditsAndTabs(t *testing.T) {
	a := testApp(t)
	tab := a.place("one.txt", codec.Decoded{Text: "甲\n乙\n丙\n丁"})
	defer tab.cancelCount()
	d := tab.doc
	check := func(want ...int) {
		t.Helper()
		if got := tab.bookmarkLines(); !slices.Equal(got, want) {
			t.Fatalf("marks %v want %v on %q", got, want, d.String())
		}
	}
	for _, i := range []int{3, 1, 0} {
		tab.toggleBookmarkAt(i)
	}
	check(0, 1, 3)
	d.ReplaceRange(text.Range{Start: 2, End: 2}, "a\nb\n")
	check(0, 3, 5)
	d.Undo()
	check(0, 1, 3)
	d.Redo()
	check(0, 3, 5)
	d.ReplaceRange(text.Range{Start: 6, End: 8}, "")
	check(0, 4)
	d.ReplaceRange(text.Range{Start: 1, End: 1}, "\n")
	check(0, 5)
	a.NewFile()
	defer a.current().cancelCount()
	if a.enabled("nextBookmark") {
		t.Fatal("new tab inherited marks")
	}
	a.Do("toggleBookmark")
	a.Do("clearBookmarks")
	check(0, 5)
	a.SelectTab(0)
	a.Do("clearBookmarks")
	check()
}

func TestBookmarksHeadless(t *testing.T) {
	a := testApp(t)
	a.settings.LineNumbers = true
	tab := a.place("one.go", codec.Decoded{Text: "abc\n甲\nthird\n"})
	defer tab.cancelCount()
	s := openResizeSession(t, a, 1)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(s.Frame())
	x, y := bookmarkPoint(t, s, tab, 2)
	check(s.Click(x, y))
	check(s.Frame())
	check(s.Move(x, y))
	check(s.Frame())
	if got := s.Snapshot().Cursor; got != vapp.CursorHand {
		t.Fatalf("bookmark cursor = %v, want hand", got)
	}
	x1, y1 := bookmarkPoint(t, s, tab, 1)
	check(s.Move(x1, y1))
	check(s.Frame())
	if got := s.Snapshot().Cursor; got != vapp.CursorHand {
		t.Fatalf("empty bookmark row cursor = %v, want hand", got)
	}
	if !slices.Equal(tab.bookmarkLines(), []int{2}) || tab.doc.Caret() != 0 {
		t.Fatalf("click got %v caret %d", tab.bookmarkLines(), tab.doc.Caret())
	}
	if img, err := s.Image(); err == nil {
		marked := false
		for dy := int(y) - 8; dy <= int(y)+8 && !marked; dy++ {
			for dx := int(x) - 8; dx <= int(x)+8; dx++ {
				r, g, b, _ := img.At(dx, dy).RGBA()
				if r>>8 == 215 && g>>8 == 62 && b>>8 == 62 {
					marked = true
					break
				}
			}
		}
		if !marked {
			t.Fatal("bookmark square not painted")
		}
	}
	key := func(k string) { t.Helper(); check(s.Keys(k)); check(s.Frame()) }
	key("Ctrl+F2")
	if !slices.Equal(tab.bookmarkLines(), []int{0, 2}) {
		t.Fatalf("keyboard toggle got %v", tab.bookmarkLines())
	}
	for _, cmd := range []struct {
		key  string
		want int
	}{{"F2", 2}, {"F2", 0}, {"Shift+F2", 2}} {
		key(cmd.key)
		if got := tab.caretLine(); got != cmd.want {
			t.Fatalf("%s landed on %d", cmd.key, got)
		}
	}
	check(s.Click(x, y))
	check(s.Frame())
	if !slices.Equal(tab.bookmarkLines(), []int{0}) || tab.modified() {
		t.Fatal("bookmark removal changed text or failed")
	}
}

func TestEditingChordsHeadless(t *testing.T) {
	a := testApp(t)
	tab := a.place("note.go", codec.Decoded{Text: "(abc)"})
	defer tab.cancelCount()
	s := openResizeSession(t, a, 1)
	key := func(k string) {
		t.Helper()
		if err := s.Keys(k); err != nil {
			t.Fatal(err)
		}
		if err := s.Frame(); err != nil {
			t.Fatal(err)
		}
	}
	key("Ctrl+]")
	if tab.doc.Caret() != 5 {
		t.Fatalf("jump caret %d", tab.doc.Caret())
	}
	key("Ctrl+Shift+]")
	if got := selectedText(tab.doc, tab.doc.Selection()); got != "abc" {
		t.Fatalf("selection %q", got)
	}
	key("Shift+Alt+A")
	if got := tab.doc.String(); got != "(/*abc*/)" {
		t.Fatalf("comment %q language %q", got, tab.lang)
	}
}

func TestSelectionHighlightFindPriority(t *testing.T) {
	a := testApp(t)
	tab := a.place("note.txt", codec.Decoded{Text: "foo bar foo"})
	defer tab.cancelCount()
	tab.doc.SetSelection(text.Range{End: 3})
	s := openResizeSession(t, a, 1)
	check := func(count, start int) {
		t.Helper()
		if err := s.Frame(); err != nil {
			t.Fatal(err)
		}
		marks := tab.view.Snapshot.Marks
		if len(marks) != count || marks[0].Start != start {
			t.Fatalf("highlights %v", marks)
		}
	}
	check(2, 0)
	a.Find()
	setFindQuery(t, a, "bar")
	a.FindAll()
	check(1, 4)
	a.FindClose()
	check(2, 0)
}

func TestWrappedBookmarkRows(t *testing.T) {
	a := testApp(t)
	a.settings.Wrap = true
	tab := a.place("note.txt", codec.Decoded{Text: strings.Repeat("中", 160) + "\nend"})
	defer tab.cancelCount()
	s := openResizeSession(t, a, 1.5)
	a.SetZoom(125)
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	x, y := bookmarkPoint(t, s, tab, 1)
	_, first := bookmarkPoint(t, s, tab, 0)
	if _, ok := tab.surface.BookmarkAt(x, (first+y)/2); ok {
		t.Fatal("soft wrap has a bookmark target")
	}
	if err := s.Click(x, y); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tab.bookmarkLines(), []int{1}) {
		t.Fatal(tab.bookmarkLines())
	}
	a.settings.LineNumbers = false
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	if _, ok := tab.surface.BookmarkAt(x, y); ok {
		t.Fatal("hidden gutter captured click")
	}
}

func bookmarkPoint(t *testing.T, s *headless.Session, tab *tab, want int) (float32, float32) {
	t.Helper()
	for _, label := range s.Snapshot().Labels {
		if label.Value != strconv.Itoa(want+1) {
			continue
		}
		y := label.Bounds.Y + label.Bounds.Height/2
		for x := float32(0); x < label.Bounds.X+64; x++ {
			if line, ok := tab.surface.BookmarkAt(x, y); ok && line == want {
				return x + 4, y
			}
		}
	}
	t.Fatalf("missing bookmark target on line %d", want+1)
	return 0, 0
}

func TestBookmarkAfterBatchUndo(t *testing.T) {
	a := testApp(t)
	tab := a.place("note.txt", codec.Decoded{Text: "a\n\nb"})
	defer tab.cancelCount()
	a.Do("removeBlank")
	tab.toggleBookmarkAt(1)
	a.Do("undo")
	if !slices.Equal(tab.bookmarkLines(), []int{2}) {
		t.Fatalf("undo lost mark: %v", tab.bookmarkLines())
	}
}
