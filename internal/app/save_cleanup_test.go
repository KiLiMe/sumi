package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/vivaui/viva/text"
)

func TestSaveCleanupHistory(t *testing.T) {
	const input = "甲 \t\n乙😀  "
	a, _, path := openText(t, strings.ReplaceAll(input, "\n", "\r\n"))
	a.settings.TrimTrailingWhitespace, a.settings.InsertFinalNewline = true, true
	tab := a.current()
	d := tab.doc
	d.SetSelection(text.Range{Start: 8, End: 2})
	a.SaveFile()
	if configBytes(t, path) != "甲\r\n乙😀\r\n" || tab.modified() {
		t.Fatal(a.message, d.String())
	}
	check := func() {
		t.Helper()
		if d.String() != "甲\n乙😀\n" || d.Selection() != (text.Range{Start: 1, End: 4}) || d.Caret() != 1 || tab.modified() {
			t.Fatal(d.String(), d.Selection(), d.Caret())
		}
	}
	check()
	if !d.Undo() || d.CanUndo() || d.String() != input || d.Selection() != (text.Range{Start: 2, End: 8}) || d.Caret() != 2 || !tab.modified() {
		t.Fatal("undo", d.String(), d.Selection(), d.Caret())
	}
	d.Redo()
	check()
}

func TestSaveCleanupFailure(t *testing.T) {
	a, _, path := openText(t, "x ")
	a.settings.TrimTrailingWhitespace, a.settings.InsertFinalNewline = true, true
	tab := a.current()
	d := tab.doc
	d.Insert("z")
	d.Undo()
	d.SetSelection(text.Range{Start: 2})
	check := func(target string) {
		t.Helper()
		if a.writeTab(tab, target) || d.String() != "x " || d.CanUndo() || !d.CanRedo() || d.Selection() != (text.Range{End: 2}) || d.Caret() != 0 || configBytes(t, path) != "x " {
			t.Fatal(a.message, d.String(), d.Selection(), d.Caret())
		}
	}
	check(filepath.Dir(path))
	a.settingsFile = path
	check(path)
	a.settingsFile = ""
	d.Restrict(nil, 100)
	check(path)
}

func TestSaveCleanupAutoSave(t *testing.T) {
	a, _, path := openText(t, "")
	a.settings.TrimTrailingWhitespace, a.settings.InsertFinalNewline = true, true
	d := a.current().doc
	d.Insert("x \t")
	a.autoSave()
	if configBytes(t, path) != "x\n" || d.String() != "x\n" || d.Caret() != 1 || !d.Undo() || d.String() != "x \t" {
		t.Fatal(a.message, d.String(), d.Caret())
	}
}

func TestSaveCleanupReadOnly(t *testing.T) {
	a, _, path := openText(t, "x ")
	a.settings.TrimTrailingWhitespace, a.settings.InsertFinalNewline = true, true
	tab := a.current()
	for _, locked := range []bool{false, true} {
		tab.readOnly, tab.locked = !locked, locked
		if !a.writeTab(tab, path) || configBytes(t, path) != "x " || tab.doc.String() != "x " || tab.doc.CanUndo() {
			t.Fatal(locked, a.message)
		}
	}
}

func TestSaveCleanupPlan(t *testing.T) {
	for _, tc := range []struct {
		src, want string
		trim, lf  bool
	}{
		{"", "", true, true}, {" \t", "", true, true}, {"x\n \t", "x\n", true, true},
		{"x \n\n", "x \n\n", false, true}, {"x ", "x \n", false, true},
		{"x \t\n\t\ny\u00a0 ", "x\n\ny\u00a0", true, false}, {"x ", "x ", false, false},
		{strings.Repeat("a \n", 100000) + "末", strings.Repeat("a\n", 100000) + "末", true, false},
	} {
		d := text.NewEditor(tc.src)
		got, edits, opts := planSaveCleanup(d, tc.trim, tc.lf)
		if got != tc.want || len(edits) > 1 || (len(edits) == 0) != (tc.src == tc.want) || len(edits) != 0 && !opts.RequireUndo {
			t.Fatalf("plan for %d bytes", len(tc.src))
		}
		if err := d.ReplaceRangesWith(edits, opts); err != nil || d.String() != got {
			t.Fatal(len(tc.src), err)
		}
	}
}
