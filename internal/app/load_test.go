package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/store"
)

// TestFillPutsTheFileInItsTab: a file read in the background lands in the
// tab that waited for it, with its encoding and its scheme.
func TestFillPutsTheFileInItsTab(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	tab := a.place("main.go", codec.Decoded{})
	tab.loading = true
	version := tab.buf.Version()

	a.fill(tab, version, codec.Decoded{Text: "package main\n", Encoding: codec.GB18030}, nil)

	if tab.loading {
		t.Error("the tab still says it is loading")
	}
	if tab.buf.String() != "package main\n" {
		t.Errorf("the tab holds %q, want the file's text", tab.buf.String())
	}
	if tab.enc != codec.GB18030 {
		t.Errorf("the tab reads %s, want GB18030", tab.enc)
	}
	if l := tab.buf.Language(); l == nil || l.Name != "Go" {
		t.Errorf("the tab reads %v, want the Go scheme", l)
	}
	if tab.modified() {
		t.Error("a file just read counts as changed")
	}
}

// TestFillLeavesTheTextOfAUserWhoTypedFirst: the file arrives after the
// user typed into the waiting tab; the text on screen is the user's, and
// the file is not pasted over it.
func TestFillLeavesTheTextOfAUserWhoTypedFirst(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	tab := a.place("notes.txt", codec.Decoded{})
	tab.loading = true
	version := tab.buf.Version()
	tab.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "mine"})

	a.fill(tab, version, codec.Decoded{Text: "theirs", Encoding: codec.UTF8}, nil)

	if got := tab.buf.String(); got != "mine" {
		t.Errorf("the tab holds %q, want the text the user typed", got)
	}
	if tab.loading {
		t.Error("the tab still says it is loading")
	}
}

// TestFillDropsAFileWhoseTabWasClosed: a tab closed while its file is read
// is gone, and the file must not bring it back.
func TestFillDropsAFileWhoseTabWasClosed(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	tab := a.place("notes.txt", codec.Decoded{})
	version := tab.buf.Version()
	a.CloseTab(slices.Index(a.tabs, tab))

	a.fill(tab, version, codec.Decoded{Text: "text", Encoding: codec.UTF8}, nil)

	if len(a.tabs) != 0 {
		t.Errorf("the window holds %d tabs, want none", len(a.tabs))
	}
	if got := tab.buf.String(); got != "" {
		t.Errorf("the closed tab holds %q, want it untouched", got)
	}
}

func (a *App) fill(t *tab, version uint64, doc codec.Decoded, err error) {
	a.finishRead(pendingRead{tab: t, version: version}, doc, err)
}
