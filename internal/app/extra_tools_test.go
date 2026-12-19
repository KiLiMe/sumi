package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
)

func TestExtraToolEditing(t *testing.T) {
	a := testApp(t)
	tab := a.place("a.txt", codec.Decoded{Text: "a中b"})
	defer tab.cancelCount()
	d := tab.doc
	if a.extraEnabled("searchBrowser") || a.extraEnabled("unknown") {
		t.Fatal("unexpected action")
	}
	d.SetSelection(text.Range{Start: 2, End: 1})
	a.Do("base64Encode")
	if d.String() != "a5Litb" || d.Caret() != 1 {
		t.Fatal(d.String(), d.Selection())
	}
	a.Do("undo")
	if d.String() != "a中b" {
		t.Fatal(d.String())
	}
	d.SetSelection(text.Range{})
	a.Do("toFullWidth")
	if d.String() != "ａ中ｂ" {
		t.Fatal(d.String())
	}
	tab.readOnly = true
	if a.extraEnabled("toBinary") {
		t.Fatal("read-only conversion")
	}
}

func TestExtraToolExternal(t *testing.T) {
	dir := t.TempDir()
	const name = "a &b.txt"
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	tab := a.place(filepath.Join(dir, "note.txt"), codec.Decoded{Text: name})
	defer tab.cancelCount()
	tab.doc.SetSelection(text.Range{End: len(name)})
	old := openExternalURL
	defer func() { openExternalURL = old }()
	var got string
	openExternalURL = func(s string) error { got = s; return nil }
	a.Do("searchBrowser")
	if got != "https://www.google.com/search?q=a+%26b.txt" {
		t.Fatal(got)
	}
	a.Do("openSelectionFolder")
	if a.side.root != dir {
		t.Fatal(a.side.root)
	}
}

func TestExtraToolCommand(t *testing.T) {
	a := testApp(t)
	old := startToolProgram
	defer func() { startToolProgram = old }()
	calls := 0
	startToolProgram = func(name string, args []string) error {
		calls++
		if name != "example" || !slices.Equal(args, []string{"a b", "; $(test) &"}) {
			t.Fatal(name, args)
		}
		return nil
	}
	for _, tc := range []struct {
		raw               string
		button, wantCalls int
	}{
		{`[]`, 0, 0},
		{`[null]`, 1, 0},
		{`["a b","; $(test) &"]`, 1, 1},
	} {
		a.Do("runCommand")
		if !a.dialog.active || a.extraEnabled("runCommand") || !a.dialog.buttons[1].danger {
			t.Fatal("missing confirmation")
		}
		a.dialog.fields[0].Value = "example"
		a.dialog.fields[1].Value = tc.raw
		a.answerDialog(tc.button)
		if calls != tc.wantCalls {
			t.Fatal(tc, calls)
		}
	}
}
