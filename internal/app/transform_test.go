package app

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/text"

	"sumi/internal/action"
	"sumi/internal/codec"
)

func TestTransformSelectionAndHistory(t *testing.T) {
	a := testApp(t)
	const input = "首\n图10\n图2\n末\n"
	tab := a.place("note.txt", codec.Decoded{Text: input})
	defer tab.cancelCount()
	d := tab.doc
	d.SetSelection(text.Range{Start: 9, End: 3})
	a.Do("sortNatural")
	const sorted = "首\n图2\n图10\n末\n"
	if d.String() != sorted || d.Caret() != 2 || d.Selection() != (text.Range{Start: 2, End: 9}) {
		t.Fatalf("sort %q %v caret %d", d.String(), d.Selection(), d.Caret())
	}
	a.Do("undo")
	if d.String() != input || d.Caret() != 3 || d.CanUndo() {
		t.Fatal("undo should restore the original range in one step")
	}
	a.Do("redo")
	if d.String() != sorted || d.Caret() != 2 {
		t.Fatal("redo lost selection")
	}
	a.Do("sortNatural")
	a.Do("undo")
	if d.String() != input {
		t.Fatal("no-op added history")
	}
}

func TestTransformDialogHeadless(t *testing.T) {
	a := testApp(t)
	tab := a.place("note.txt", codec.Decoded{Text: "甲\n乙\n"})
	defer tab.cancelCount()
	s := openResizeSession(t, a, 1)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	a.Do("modifyLines")
	check(s.Frame())
	check(s.Type("["))
	check(s.Keys("Tab"))
	check(s.Type("]"))
	check(s.Keys("Enter"))
	check(s.Frame())
	if got := tab.doc.String(); got != "[甲]\n[乙]\n" || a.dialog.active {
		t.Fatalf("got %q, fields %+v", got, a.dialog.fields)
	}
	a.Do("undo")
	tab.doc.SetSelection(text.Range{End: 1})
	a.Do("encloseSelection")
	check(s.Frame())
	check(s.Type("!"))
	check(s.Keys("Escape"))
	check(s.Frame())
	if a.dialog.active || tab.doc.String() != "甲\n乙\n" {
		t.Fatal("cancel applied edits")
	}
	a.Do("encloseSelection")
	check(s.Frame())
	check(s.Type("【"))
	check(s.Keys("Tab"))
	check(s.Type("】"))
	check(s.Keys("Enter"))
	check(s.Frame())
	if tab.doc.String() != "【甲】\n乙\n" || selectedText(tab.doc, tab.doc.Selection()) != "甲" {
		t.Fatalf("enclosure %q %v", tab.doc.String(), tab.doc.Selection())
	}
}

func TestTransformCommands(t *testing.T) {
	a := testApp(t)
	tab := a.place("note.txt", codec.Decoded{Text: "ä中ßx"})
	defer tab.cancelCount()
	d := tab.doc
	d.SetSelection(text.Range{Start: 1, End: 3})
	a.Do("upperCase")
	if d.String() != "ä中SSx" || d.Selection().End != 4 {
		t.Fatalf("%q %v", d.String(), d.Selection())
	}
	a.Do("insertGUID")
	if !regexp.MustCompile(`^ä[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}x$`).MatchString(d.String()) {
		t.Fatal(d.String())
	}
	tab.readOnly = true
	for _, cmd := range action.In(action.GroupEdit) {
		if transformKind(cmd.ID) != 0 && a.enabled(cmd.ID) {
			t.Errorf("unhandled or enabled %s", cmd.ID)
		}
	}
}

func TestTimeInsertions(t *testing.T) {
	now := time.Unix(1, 123456789).In(time.FixedZone("test", 8*3600))
	for id, want := range map[string]string{
		"insertDate":     "1970-01-01",
		"insertDateTime": "1970-01-01 08:00:01",
		"insertUTC":      "1970-01-01T00:00:01Z",
		"insertUnix":     "1",
		"insertMillis":   "1123",
		"insertMicros":   "1123456",
		"insertNanos":    "1123456789",
	} {
		if got := insertion(id, now); got != want {
			t.Errorf("%s got %q", id, got)
		}
	}
}

func TestTransformPaletteAndCRLF(t *testing.T) {
	a := testApp(t)
	tab := a.place("note.txt", codec.Decoded{Text: "b\r\na\r\nb\r\n"})
	defer tab.cancelCount()
	a.TogglePalette()
	for i, item := range a.palette.kept {
		if item.ID == "uniqueLines" {
			a.PickPalette(i)
			break
		}
	}
	if a.palette.open || withEnding(tab.doc.String(), tab.ending) != "b\r\na\r\n" {
		t.Fatal("palette action failed to preserve CRLF")
	}
}

func TestTransformRejectsOversizedUndo(t *testing.T) {
	a := testApp(t)
	input := strings.Repeat("a\n", (2<<20)+1)
	tab := a.place("note.txt", codec.Decoded{Text: input})
	defer tab.cancelCount()
	a.Do("uniqueLines")
	if tab.doc.String() != input || tab.doc.CanUndo() || a.message == "" {
		t.Fatal("oversized edit was not rejected with a message")
	}
}
