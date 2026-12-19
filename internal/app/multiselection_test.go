package app

import (
	"testing"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
)

func TestMultiSelectionHeadless(t *testing.T) {
	a := testApp(t)
	a.settings.TabSize = 4
	a.settings.DetectIndent = false
	const original = "abcd甲\n\t乙\n界e\u0301x丙\na\n1234丁"
	tab := a.place("multi.txt", codec.Decoded{Text: original})
	defer tab.cancelCount()
	doc := tab.doc
	s := openResizeSession(t, a, 1)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	want := func(value string, count int) {
		t.Helper()
		check(s.Frame())
		if doc.String() != value || doc.SelectionCount() != count {
			t.Fatalf("got %q %v, want %q with %d selections", doc.String(), doc.Selections(), value, count)
		}
	}
	point := func(at int) (float32, float32) {
		doc.SetSelection(text.Range{Start: at, End: at})
		check(s.Frame())
		return caretPoint(t, a, 0, 0)
	}
	x1, y1 := point(4)
	x2, y2 := point(doc.RuneCount())
	x3, y3 := point(8)
	check(s.Driver().KeyDown(gfx.KeyAltLeft, ""))
	check(s.Click(x1, y1))
	check(s.Driver().KeyUp(gfx.KeyAltLeft, ""))
	want(original, 2)
	check(s.Type("!"))
	want("abcd!甲\n\t乙!\n界e\u0301x丙\na\n1234丁", 2)
	check(s.Keys("Backspace"))
	want(original, 2)
	check(s.Keys("Escape"))
	want(original, 1)
	check(s.Click(x3, y3))
	check(s.Driver().KeyDown(gfx.KeyAltLeft, ""))
	check(s.Press(x1, y1))
	check(s.Move(x2, y2))
	check(s.Release(x2, y2))
	check(s.Driver().KeyUp(gfx.KeyAltLeft, ""))
	want(original, 5)
	oldRead, oldWrite := clipboardRead, clipboardWrite
	defer func() { clipboardRead, clipboardWrite = oldRead, oldWrite }()
	var clip string
	clipboardWrite = func(value string) error { clip = value; return nil }
	clipboardRead = func() (string, error) { return clip, nil }
	check(s.Keys("Ctrl+C"))
	if clip != "甲\n乙\n丙\n\n丁" {
		t.Fatalf("copy %q %v", clip, doc.Selections())
	}
	check(s.Keys("Ctrl+X"))
	const cut = "abcd\n\t\n界e\u0301x\na\n1234"
	want(cut, 5)
	check(s.Keys("Ctrl+V"))
	want(original, 5)
	check(s.Keys("Ctrl+Z"))
	want(cut, 1)
	a.Do("redo")
	want(original, 1)

	check(s.Driver().KeyDown(gfx.KeyAltLeft, ""))
	check(s.Press(x2, y2))
	check(s.Move(x1, y1))
	check(s.Release(x1, y1))
	check(s.Driver().KeyUp(gfx.KeyAltLeft, ""))
	want(original, 5)
	if doc.Caret() != 4 {
		t.Fatalf("reverse drag caret %d", doc.Caret())
	}
	clip = "!"
	check(s.Keys("Ctrl+V"))
	want("abcd!\n\t!\n界e\u0301x!\na!\n1234!", 5)
	check(s.Keys("Enter"))
	want("abcd!\n\n\t!\n\n界e\u0301x!\n\na!\n\n1234!\n", 5)
	check(s.Keys("Escape"))
	check(s.Type("  x"))
	check(s.Keys("Enter"))
	want("abcd!\n  x\n  \n\t!\n\n界e\u0301x!\n\na!\n\n1234!\n", 1)
}

func TestNextOccurrenceHeadless(t *testing.T) {
	a := testApp(t)
	tab := a.place("multi.txt", codec.Decoded{Text: "猫 猫 猫"})
	defer tab.cancelCount()
	s := openResizeSession(t, a, 1)
	doc := tab.doc
	doc.SetSelection(text.Range{Start: 2, End: 2})
	for i, start := range []int{2, 4, 0, 0} {
		if err := s.Keys("Ctrl+D"); err != nil {
			t.Fatal(err)
		}
		if err := s.Frame(); err != nil {
			t.Fatal(err)
		}
		if doc.SelectionCount() != min(i+1, 3) || doc.Selection().Start != start || selectionText(tab) != "猫" {
			t.Fatalf("step %d: %v primary %v", i, doc.Selections(), doc.Selection())
		}
	}
	if err := s.Keys("Delete"); err != nil {
		t.Fatal(err)
	}
	if doc.String() != "  " {
		t.Fatal(doc.String())
	}
}
