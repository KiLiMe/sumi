package app

import (
	"slices"
	"testing"

	"sumi/internal/codec"
	"sumi/internal/store"
)

// TestOneFileIsReadAtATime: the queue hands out a file only when the one before
// it has landed, so a batch of large files is one text in memory rather than
// all of them at once.
func TestOneFileIsReadAtATime(t *testing.T) {
	a := &App{settings: store.Default()}
	first := a.place("one.log", codec.Decoded{})
	second := a.place("two.log", codec.Decoded{})
	third := a.place("three.log", codec.Decoded{})
	a.pending = []pendingRead{{tab: first}, {tab: second}, {tab: third}}

	head, ok := a.nextRead()
	if !ok || head.tab != first {
		t.Fatalf("the queue handed out %v, want the first file", head.tab)
	}
	if !a.reading {
		t.Error("a file was handed out but nothing says it is being read")
	}
	if _, ok := a.nextRead(); ok {
		t.Error("a second file was handed out while the first was being read")
	}

	// One file lands, and the next in line goes — not every one of them.
	a.reading = false
	if head, ok = a.nextRead(); !ok || head.tab != second {
		t.Fatalf("the queue handed out %v, want the second file", head.tab)
	}

	// A tab closed while it waited is skipped rather than read for nobody.
	a.reading = false
	a.CloseTab(slices.Index(a.tabs, third))
	if head, ok = a.nextRead(); ok {
		t.Errorf("the queue handed out %v, a tab the user closed", head.tab)
	}
	if len(a.pending) != 0 {
		t.Errorf("%d files still wait, want the queue empty", len(a.pending))
	}
}

// TestAReadThatLandsLetsTheNextFileStart: the mark that says a read is on its
// way is cleared when its text arrives, or the files behind it would wait for
// ever.
func TestAReadThatLandsLetsTheNextFileStart(t *testing.T) {
	a := &App{settings: store.Default()}
	tab := a.place("one.log", codec.Decoded{})
	a.pending = []pendingRead{{tab: tab}}
	head, ok := a.nextRead()
	if !ok {
		t.Fatal("the queue handed out nothing, want the file it holds")
	}

	a.fill(tab, head.version, codec.Decoded{Text: "x", Encoding: codec.UTF8}, nil)

	if a.reading {
		t.Error("the read that landed still counts as one on its way")
	}
	if tab.loading {
		t.Error("the tab still says it is loading, want the text in it")
	}
}
