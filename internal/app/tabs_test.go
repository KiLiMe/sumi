package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"sumi/internal/codec"
	"sumi/internal/store"
)

// tabsOf makes an app of the tabs named, with the middle one in front: the
// commands on groups of tabs need a row to work on, and nothing else.
func tabsOf(names ...string) *App {
	a := &App{settings: store.Default()}
	for _, name := range names {
		a.tabs = append(a.tabs, a.newTab("", name, codec.Decoded{}))
	}
	a.active = len(names) / 2
	return a
}

// titlesOf is what the row shows, front to back.
func titlesOf(a *App) []string {
	out := make([]string, len(a.tabs))
	for i, t := range a.tabs {
		out[i] = t.title
	}
	return out
}

// TestClosingGroupsOfTabs: the four close commands around the tab in front
// keep exactly the tabs they name, and leave the front on the tab it was on,
// so the next thing typed lands where the user was.
func TestClosingGroupsOfTabs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		run   func(a *App)
		want  []string
		front string
	}{
		{"close other tabs", (*App).CloseOtherTabs, []string{"b"}, "b"},
		{"close tabs to the left", (*App).CloseTabsLeft, []string{"b", "c"}, "b"},
		{"close tabs to the right", (*App).CloseTabsRight, []string{"a", "b"}, "b"},
		{"close all tabs", (*App).CloseAllTabs, []string{}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := tabsOf("a", "b", "c")
			tc.run(a)
			if got := titlesOf(a); !slices.Equal(got, tc.want) {
				t.Fatalf("the row is %q, want %q", got, tc.want)
			}
			if front := a.current(); (front == nil) != (tc.front == "") {
				t.Fatalf("the front is %v, want %q", front, tc.front)
			} else if front != nil && front.title != tc.front {
				t.Fatalf("the front is %q, want %q", front.title, tc.front)
			}
			if len(a.tabs) > 0 && (a.active < 0 || a.active >= len(a.tabs)) {
				t.Errorf("the front is %d of %d tabs", a.active, len(a.tabs))
			}
		})
	}
}

// TestTheEndsOfTheRowComeToTheFront: First Tab and Last Tab are Alt+Down and
// Alt+Up, the keys FeatherPad puts them on.
func TestTheEndsOfTheRowComeToTheFront(t *testing.T) {
	a := tabsOf("a", "b", "c")
	a.LastTab()
	if got := a.current().title; got != "c" {
		t.Errorf("last tab brought %q to the front, want c", got)
	}
	a.FirstTab()
	if got := a.current().title; got != "a" {
		t.Errorf("first tab brought %q to the front, want a", got)
	}
}

// TestSaveAllWritesEveryTabThatChanged: one command writes the files of all
// the tabs with changes, and leaves the ones without alone.
func TestSaveAllWritesEveryTabThatChanged(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	changed := filepath.Join(dir, "changed.txt")
	quiet := filepath.Join(dir, "quiet.txt")
	for _, path := range []string{changed, quiet} {
		if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	a := &App{settings: store.Default()}
	for _, path := range []string{changed, quiet} {
		a.tabs = append(a.tabs, a.newTab(path, filepath.Base(path), codec.Decoded{Text: "one\n"}))
	}
	a.active = 0
	a.tabs[0].buf.Set("two\n")

	a.SaveAllFiles()

	data, err := os.ReadFile(changed)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "two\n" {
		t.Errorf("%s holds %q, want %q", changed, data, "two\n")
	}
	if a.tabs[0].modified() {
		t.Error("the tab still has changes after being written")
	}
	if a.tabs[1].modified() {
		t.Error("the tab without changes is not a change")
	}
}

// TestStartOpensEveryFileItWasGiven: sumi one.txt two.txt opens both, with the
// last in front, rather than only the first: a file manager handing over a
// selection of files is one launch, not a queue of them.
func TestStartOpensEveryFileItWasGiven(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "one.txt"), filepath.Join(dir, "two.txt")}
	for _, path := range paths {
		if err := os.WriteFile(path, []byte("hello\n"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	keep := os.Args
	t.Cleanup(func() { os.Args = keep })
	os.Args = append([]string{"sumi"}, paths...)

	a := newApp()
	if !a.openArgs() {
		t.Fatal("openArgs says it opened nothing, want the two files")
	}
	if len(a.tabs) != 2 {
		t.Fatalf("the window holds %d tabs, want 2", len(a.tabs))
	}
	for i, want := range paths {
		if got := a.tabs[i].path; got != want {
			t.Errorf("tab %d is %q, want %q", i, got, want)
		}
		if got := a.tabs[i].buf.String(); got != "hello\n" {
			t.Errorf("tab %d holds %q, want the text of the file", i, got)
		}
	}
	if front := a.current(); front == nil || front.path != paths[1] {
		t.Errorf("the front is %v, want the last file opened", front)
	}
}

// TestStartWithNoArgumentsLeavesTheTabsAlone: with nothing to open, the window
// starts from the last session, which openArgs stays out of the way of.
func TestStartWithNoArgumentsLeavesTheTabsAlone(t *testing.T) {
	keep := os.Args
	t.Cleanup(func() { os.Args = keep })
	os.Args = []string{"sumi"}

	a := newApp()
	if a.openArgs() {
		t.Error("openArgs says it opened something, want nothing")
	}
	if len(a.tabs) != 0 {
		t.Errorf("the window holds %d tabs, want none", len(a.tabs))
	}
}
