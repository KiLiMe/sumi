package app

import (
	"testing"

	"github.com/vivaui/viva/components"

	"sumi/internal/action"
	"sumi/internal/codec"
	"sumi/internal/i18n"
	uiw "sumi/internal/ui"
)

func TestWordSuggestions(t *testing.T) {
	for _, tc := range []struct{ src, want string }{{"alphaBeta\nalp", "haBeta"}, {"世界地圖 世界", "地圖"}, {"oneFar oneNear on", "eNear"}, {"abc a", ""}, {"foo_bar foo_", "bar"}, {"fun", "c"}} {
		if got := wordSuffix(tc.src, len(tc.src), "Go", true); got != tc.want {
			t.Errorf("%q got %q", tc.src, got)
		}
	}
}

func TestCompletionHeadless(t *testing.T) {
	a := testApp(t)
	tab := a.place("note.go", codec.Decoded{Text: "wording\n"})
	defer tab.cancelCount()
	tab.doc.MoveTo(tab.doc.RuneCount(), false)
	s := openResizeSession(t, a, 1)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	a.Do("autoComplete")
	check(s.Frame())
	check(s.Type("wor"))
	check(s.Frame())
	visible := false
	for _, l := range s.Snapshot().Labels {
		if l.Value == "ding" {
			visible = true
		}
	}
	if !visible {
		t.Fatalf("no suggestion: %+v", tab.completion)
	}
	check(s.Keys("Tab"))
	check(s.Frame())
	if tab.doc.String() != "wording\nwording" {
		t.Fatal(tab.doc.String())
	}
	a.Do("undo")
	check(s.Frame())
	check(s.Keys("Escape"))
	check(s.Frame())
	if tab.completion.suffix != "" {
		t.Fatal("escape did not dismiss suggestion")
	}
	a.Do("autoComplete")
	check(s.Frame())
	check(s.Keys("Ctrl+J"))
	check(s.Frame())
	if tab.doc.String() != "wording\nwording" {
		t.Fatal(tab.doc.String())
	}
}

func TestEditorGuides(t *testing.T) {
	a, _, path := openText(t, "outer {\r\n  hi\r\n}")
	tab := a.current()
	s := openResizeSession(t, a, 1)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"toggleWrap", "toggleIndentGuides", "toggleEOL", "toggleWrapSymbols", "toggleColumnGuide", "toggleChangeHistory"} {
		a.Do(id)
		if !a.checked(id) {
			t.Fatal(id, a.message)
		}
	}
	tab.doc.MoveTo(10, false)
	tab.doc.Insert("X")
	check(s.Frame())
	check(s.Frame())
	snap := &tab.view.Snapshot
	if !snap.ShowIndentGuides || !snap.ShowEOL || snap.EOLLabel != "CR+LF" || !snap.ShowWrapSymbol || tab.changes.lines[1] != uiw.LineModified {
		t.Fatal("missing guides")
	}
	dec := snap.Decorations.(*components.CodeEditorDecorations)
	if len(dec.GutterBars) != 1 || dec.GutterBars[0].Line != 1 {
		t.Fatal(dec.GutterBars)
	}
	x, y := bookmarkPoint(t, s, tab, 0)
	check(s.Click(x, y))
	if len(tab.bookmarkLines()) != 1 {
		t.Fatal("guide displaced bookmark hit")
	}
	a.SaveFile()
	check(s.Frame())
	if tab.changes.lines[1] != uiw.LineSaved || configBytes(t, path) != "outer {\r\n  Xhi\r\n}" {
		t.Fatal("saved markers", tab.changes.lines, configBytes(t, path))
	}
	a.Do("toggleChangeHistory")
	check(s.Frame())
	if snap.Decorations != nil {
		t.Fatal("history still visible")
	}
}

func TestCatalogWiring(t *testing.T) {
	for _, entry := range action.All {
		if _, ok := actions[entry.ID]; !ok && transformKind(entry.ID) == 0 {
			t.Errorf("missing action %s", entry.ID)
		}
		for _, key := range []string{entry.ID, entry.Submenu} {
			if key != "" && i18n.T(key) == key {
				t.Errorf("missing label %s", key)
			}
		}
	}
}
