package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// recorder is the app as the view sees it: it remembers which tab a click
// asked for, and which action it ran.
type recorder struct {
	done     map[string]int
	selected int
	closed   int
	moved    [2]int
}

func (r *recorder) Do(id string) {
	if r.done == nil {
		r.done = map[string]int{}
	}
	r.done[id]++
}
func (r *recorder) CloseTab(i int)       { r.closed = i }
func (r *recorder) SelectTab(i int)      { r.selected = i }
func (r *recorder) MoveTab(from, to int) { r.moved = [2]int{from, to} }

func tabOf(title, text string) Tab {
	buf := editor.NewBuffer(text)
	return Tab{Title: title, Editor: &editor.State{Buffer: buf}, Modified: buf.Modified()}
}

// TestTabsAreClickedAndClosed drives the tab strip: the second tab comes
// to the front when its name is clicked, and the cross that appears under
// the pointer closes the tab it is on.
func TestTabsAreClickedAndClosed(t *testing.T) {
	acts := &recorder{selected: -1, closed: -1}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n"), tabOf("two.md", "# two\n")}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	if !tt.HasText("one.go") || !tt.HasText("two.md") {
		t.Fatalf("texts %q: the tab strip names the tabs", tt.Texts())
	}
	if !tt.HasText("×") {
		t.Fatal("close targets must be visible before hovering")
	}
	if err := tt.Click("two.md"); err != nil {
		t.Fatal(err)
	}
	if acts.selected != 1 {
		t.Errorf("selected %d after clicking the second tab, want 1", acts.selected)
	}
	r, _ := tt.Find("one.go")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	x, ok := tt.Find("×")
	if !ok {
		t.Fatalf("texts %q: the tab under the pointer shows a cross", tt.Texts())
	}
	tt.ClickAt(x.X+x.W/2, x.Y+x.H/2)
	if acts.closed != 0 {
		t.Errorf("closed %d after clicking the first cross, want 0", acts.closed)
	}
}

func TestModifiedTabShowsADot(t *testing.T) {
	acts := &recorder{}
	tab := tabOf("notes.txt", "alpha")
	tab.Modified = true
	s := State{Tabs: []Tab{tab, tabOf("two.md", "")}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)
	r, _ := tt.Find("notes.txt")
	tt.Move(r.X+1, r.Y+1)
	if !tt.HasText("•") || !tt.HasText("×") {
		t.Errorf("texts %q: a changed file shows a dot", tt.Texts())
	}
}

// TestStatusBarSaysWhereTheCaretIs checks the line under the editor.
func TestStatusBarSaysWhereTheCaretIs(t *testing.T) {
	acts := &recorder{}
	tab := tabOf("notes.txt", "alpha\nbeta")
	tab.Zoom = 100
	s := State{Tabs: []Tab{tab}, Message: "hello"}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)
	for _, want := range []string{"Line 1/2", "Col 1", "Chars 1/0", "Sel lines 0", "100%", "10 bytes", "hello"} {
		if !tt.HasText(want) {
			t.Errorf("texts %q: the status bar should say %q", tt.Texts(), want)
		}
	}
}

// TestStatusBarCountsCharactersNotBytes puts the caret after two Chinese
// characters, three bytes: the bar must call that column 3, not 4.
func TestStatusBarCountsCharactersNotBytes(t *testing.T) {
	acts := &recorder{}
	tab := tabOf("cn.txt", "中文\nab")
	tab.Editor.Select(7, 9)
	s := State{Tabs: []Tab{tab}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)
	for _, want := range []string{"Line 2/2", "Col 3", "Chars 6/2", "Sel lines 1"} {
		if !tt.HasText(want) {
			t.Errorf("texts %q: the status bar should say %q", tt.Texts(), want)
		}
	}
}

// TestStatusBarCountsWords: the bar counts words in the file and in the
// selection, as FeatherPad's does, so "how long is this" needs no export.
func TestStatusBarCountsWords(t *testing.T) {
	acts := &recorder{}
	text := "alpha beta gamma"
	tab := tabOf("notes.txt", text)
	// "beta" runs from 6 to 10 of the text.
	tab.Editor.Select(6, 10)
	s := State{Tabs: []Tab{tab}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)
	for _, want := range []string{"Words 3/1"} {
		if !tt.HasText(want) {
			t.Errorf("texts %q: the status bar should say %q", tt.Texts(), want)
		}
	}
}

// TestCountWords: a word is a run of letters, digits or underscores, so a
// Chinese sentence without spaces counts each run once, and punctuation
// separates words of its own.
func TestCountWords(t *testing.T) {
	for _, tc := range []struct {
		text string
		want int
	}{
		{"", 0},
		{"alpha beta", 2},
		{"a-b_c", 2},
		{"中文 两个", 2},
		{"  ...  ", 0},
		{"f(x) = 2x", 3},
	} {
		if got := countWords(tc.text); got != tc.want {
			t.Errorf("countWords(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
}

// TestStatusBarOpensTheEncodings: the cell that names the encoding is the
// place the file's encoding changes, without a walk through the menus.
func TestStatusBarOpensTheEncodings(t *testing.T) {
	acts := &recorder{}
	tab := tabOf("notes.txt", "alpha")
	tab.Encoding = "UTF-8"
	tab.Zoom = 100
	s := State{Tabs: []Tab{tab}, Encodings: []string{"UTF-8", "GB18030"}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	if _, ok := tt.Find("GB18030"); ok {
		t.Fatalf("texts %q: the list waits for the cell to be pressed", tt.Texts())
	}
	if err := tt.Click("UTF-8"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("GB18030"); err != nil {
		t.Fatalf("%v: texts %q", err, tt.Texts())
	}
	if acts.done["encoding:GB18030"] != 1 {
		t.Errorf("done %v, want encoding:GB18030 once", acts.done)
	}
}

// TestStatusBarOpensTheLineEndings runs the actions the menu already has for
// the endings, so the two places cannot drift apart.
func TestStatusBarOpensTheLineEndings(t *testing.T) {
	acts := &recorder{}
	tab := tabOf("notes.txt", "alpha")
	tab.Zoom = 100
	s := State{Tabs: []Tab{tab}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	if err := tt.Click("LF"); err != nil {
		t.Fatalf("%v: texts %q", err, tt.Texts())
	}
	if err := tt.Click("CR+LF"); err != nil {
		t.Fatalf("%v: texts %q", err, tt.Texts())
	}
	if acts.done["lineEndingCrLf"] != 1 {
		t.Errorf("done %v, want lineEndingCrLf once", acts.done)
	}
}

// TestEmptyWindowOffersOpen shows the one way forward when no file is open.
func TestEmptyWindowOffersOpen(t *testing.T) {
	acts := &recorder{}
	tt := ui.NewTester(View(func() State { return State{} }, acts), 900, 600)
	if err := tt.Click("Open File…"); err != nil {
		t.Fatalf("%v: texts %q", err, tt.Texts())
	}
	if acts.done["openFile"] != 1 {
		t.Errorf("done %v, want openFile once", acts.done)
	}
}

// TestStatusBarSaysASchemeIsUnlitAndTheTextReadOnly: a text too long a line to
// color keeps its scheme's name with the word that it is not lit, and one too
// long to edit says so beside it — a window that stopped coloring a file in
// silence would read as a highlighter that broke.
func TestStatusBarSaysASchemeIsUnlitAndTheTextReadOnly(t *testing.T) {
	acts := &recorder{}
	tab := tabOf("big.js", "alpha")
	tab.Language = "JavaScript"
	tab.Unlit = true
	tab.Editor.ReadOnly = true
	s := State{Tabs: []Tab{tab}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)
	for _, want := range []string{"JavaScript (not highlighted)", "Read-only"} {
		if !tt.HasText(want) {
			t.Errorf("texts %q: the status bar should say %q", tt.Texts(), want)
		}
	}
	if tt.HasText("Plain Text") {
		t.Errorf("texts %q: an unlit scheme is still the scheme, not plain text", tt.Texts())
	}
}

// TestTabsAreReorderedByDragging: a tab pressed and dragged onto another asks
// the app to take the other's place, and a drag is not a click on the tab it
// started from.
func TestTabsAreReorderedByDragging(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n"), tabOf("two.md", "# two\n")}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	one, ok := tt.Find("one.go")
	if !ok {
		t.Fatalf("texts %q: the first tab is not there", tt.Texts())
	}
	two, ok := tt.Find("two.md")
	if !ok {
		t.Fatalf("texts %q: the second tab is not there", tt.Texts())
	}
	tt.Press(one.X+one.W/2, one.Y+one.H/2)
	tt.Move(one.X+one.W/2+10, one.Y+one.H/2)
	tt.Move(two.X+two.W/2, two.Y+two.H/2)
	tt.Release(two.X+two.W/2, two.Y+two.H/2)

	if acts.moved != [2]int{0, 1} {
		t.Errorf("the drag asked to move %v, want the first tab onto the second", acts.moved)
	}
	if acts.selected != 0 {
		t.Error("the drag counted as a click on the tab it started from")
	}
}

func TestMiddleButtonClosesBackgroundTab(t *testing.T) {
	acts := &recorder{closed: -1, selected: -1}
	s := State{Tabs: []Tab{tabOf("first", ""), tabOf("second", "")}}
	tt := ui.NewTester(View(func() State { return s }, acts), 520, 320)
	r, _ := tt.Find("second")
	tt.PressButton(2, r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.ReleaseButton(2, r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if acts.closed != 1 || acts.selected != -1 {
		t.Fatalf("closed %d, selected %d", acts.closed, acts.selected)
	}
}

func TestTabStripOnlyForMultipleDocuments(t *testing.T) {
	s := State{Active: -1}
	tt := ui.NewTester(View(func() State { return s }, &recorder{}), 900, 600)
	tabs := []Tab{tabOf("one.go", "one"), tabOf("two.md", "two")}
	for _, n := range []int{0, 1, 2, 1, 2, 0} {
		s.Tabs = tabs[:n]
		s.Active = n - 1
		tt.Frame()
		if tt.HasText("one.go") != (n > 1) || tt.HasText("×") != (n > 1) {
			t.Fatalf("%d tabs: %q", n, tt.Texts())
		}
	}
}

func TestTabStripGestures(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("a", ""), tabOf("b", "")}}
	tt := ui.NewTester(View(func() State { return s }, acts), 520, 320)
	tt.Wheel(35, 60, 0, 40)
	tt.Wheel(130, 60, 0, -40)
	if acts.done["nextTab"] != 1 || acts.done["previousTab"] != 1 {
		t.Errorf("wheel: %v", acts.done)
	}
	tt.ClickAt(35, 60)
	tt.ClickAt(35, 60)
	if acts.done["newFile"] != 0 {
		t.Error("double clicking a tab created a document")
	}
	tt.ClickAt(350, 60)
	tt.ClickAt(350, 60)
	if acts.done["newFile"] != 1 {
		t.Errorf("blank strip: %v", acts.done)
	}
	if tt.HasText("⌄") {
		t.Error("unexpected overflow")
	}
	for _, name := range []string{"c", "d", "e", "f", "g", "h", "i"} {
		s.Tabs = append(s.Tabs, tabOf(name, ""))
	}
	tt.Frame()
	if !tt.HasText("⌄") {
		t.Errorf("no overflow: %v", tt.Texts())
	}
	if err := tt.Click("⌄"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("i"); err != nil {
		t.Fatalf("%v: %v", err, tt.Menu())
	}
	if acts.selected != 8 {
		t.Fatalf("selected %d", acts.selected)
	}
}
