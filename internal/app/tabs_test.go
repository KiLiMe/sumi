package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo"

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

// binaryFile writes a file shaped like a binary format: a header with a zero
// byte in it, which is all the window looks at before it asks.
func binaryFile(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "archive.7z")
	if err := os.WriteFile(path, []byte("7z\xbc\xaf\x27\x1c\x00\x04hello"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

// TestOpeningABinaryFileAsksFirst: a file whose first bytes are not text is
// not opened until the user says so, and saying no leaves the tabs as they
// were — the file manager's menu is offered on every file, so this path is
// taken by files nobody meant to read.
func TestOpeningABinaryFileAsksFirst(t *testing.T) {
	noRealSettings(t)
	path := binaryFile(t, t.TempDir())
	a := newApp()
	var asks int
	a.dialog = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		asks++
		if o.Buttons[0] == o.Buttons[1] {
			t.Errorf("the two buttons say %q, want an answer and a cancel", o.Buttons[0])
		}
		return mygo.MessageResult{Button: 1}, nil // Cancel
	}
	a.open(path)
	if asks != 1 {
		t.Errorf("asked %d times, want once", asks)
	}
	if len(a.tabs) != 0 {
		t.Errorf("the window holds %v, want no tab", titlesOf(a))
	}

	// Opened on a yes: the bytes are not text, so they come in as text with
	// the bad ones marked, as any undecodable file does.
	a.dialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 0}, nil // Open
	}
	a.open(path)
	if len(a.tabs) != 1 {
		t.Fatalf("the window holds %v, want one tab", titlesOf(a))
	}
	if a.tabs[0].buf.Len() == 0 {
		t.Error("the tab holds nothing, want the bytes of the file")
	}
}

// TestOpeningAFilePastTheLimitIsRefused: a file too big to open is turned
// away by its size, without reading it and without asking anything.
func TestOpeningAFilePastTheLimitIsRefused(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "huge.log")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := f.Truncate(maxOpenBytes + 1); err != nil {
		t.Fatalf("Truncate: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	a := newApp()
	asked := false
	a.dialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		asked = true
		return mygo.MessageResult{Button: 1}, nil
	}
	a.open(path)
	if len(a.tabs) != 0 {
		t.Errorf("the window holds %v, want no tab", titlesOf(a))
	}
	if a.message == "" {
		t.Error("the bar says nothing, want the size it could not open")
	}
	if asked {
		t.Error("the window asked a question about a file it did not open")
	}
}

// TestMoveTabReordersTheRowAndKeepsTheFront: a tab dragged onto another takes
// its place, and the tab in front stays the one it was, wherever it went.
func TestMoveTabReordersTheRowAndKeepsTheFront(t *testing.T) {
	a := tabsOf("one", "two", "three") // "two" is in front
	a.MoveTab(2, 0)

	if got, want := titlesOf(a), []string{"three", "one", "two"}; !slices.Equal(got, want) {
		t.Errorf("the row reads %v, want %v", got, want)
	}
	if a.active != 2 {
		t.Errorf("the front is %d, want the 2 the tab in front moved to", a.active)
	}

	// A tab let go on itself, or past the row, leaves the row as it was.
	a.MoveTab(1, 1)
	a.MoveTab(0, 9)
	a.MoveTab(-1, 0)
	if got, want := titlesOf(a), []string{"three", "one", "two"}; !slices.Equal(got, want) {
		t.Errorf("the row reads %v after moves that go nowhere, want %v", got, want)
	}
}

func TestOpenSniffsOnlyTheHeader(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	a.dialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		t.Fatal("unexpected binary prompt for a NUL beyond the header")
		return mygo.MessageResult{}, nil
	}
	path := filepath.Join(t.TempDir(), "sample.txt")
	data := make([]byte, codec.SniffBytes+1)
	for i := range codec.SniffBytes {
		data[i] = 'x'
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	a.open(path)
	if len(a.tabs) != 1 || a.current().buf.String() != string(data) {
		t.Fatal("file contents changed")
	}
}

func TestCancelLargeBinaryBeforeQueueing(t *testing.T) {
	noRealSettings(t)
	path := binaryFile(t, t.TempDir())
	if err := os.Truncate(path, loadLimit+1); err != nil {
		t.Fatal(err)
	}
	a := newApp()
	a.reading = true
	asked := false
	a.dialog = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		asked = true
		return mygo.MessageResult{Button: o.CancelButton}, nil
	}
	a.open(path)
	if !asked || len(a.tabs) != 0 || len(a.pending) != 0 {
		t.Fatal("large binary should prompt before creating a tab or queueing a read")
	}
}
