package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// recorder is the app as the view sees it: it remembers which tab a click
// asked for, and what it asked to be done.
type recorder struct {
	selected int
	closed   int
	newFiles int
	opens    int
	saves    int
	savesAs  int
	wraps    int
}

func (r *recorder) NewFile()        { r.newFiles++ }
func (r *recorder) OpenFile()       { r.opens++ }
func (r *recorder) SaveFile()       { r.saves++ }
func (r *recorder) SaveFileAs()     { r.savesAs++ }
func (r *recorder) CloseTab(i int)  { r.closed = i }
func (r *recorder) SelectTab(i int) { r.selected = i }
func (r *recorder) ToggleWrap()     { r.wraps++ }

func tabOf(title, text string) Tab {
	buf := editor.NewBuffer(text)
	return Tab{Title: title, Editor: &editor.State{Buffer: buf}, Modified: buf.Modified()}
}

// TestTabsAreClickedAndClosed drives the tab strip: the second tab comes
// to the front when its name is clicked, and the × of the first closes the
// first.
func TestTabsAreClickedAndClosed(t *testing.T) {
	acts := &recorder{selected: -1, closed: -1}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n"), tabOf("two.md", "# two\n")}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	if !tt.HasText("one.go") || !tt.HasText("two.md") {
		t.Fatalf("texts %q: the tab strip names the tabs", tt.Texts())
	}
	if err := tt.Click("two.md"); err != nil {
		t.Fatal(err)
	}
	if acts.selected != 1 {
		t.Errorf("selected %d after clicking the second tab, want 1", acts.selected)
	}
	if _, ok := tt.Find("×"); !ok {
		t.Fatalf("texts %q: every tab has a close button", tt.Texts())
	}
	// The close button of the first tab sits left of the second tab's name,
	// in the strip's first row.
	r, _ := tt.Find("×")
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if acts.closed != 0 {
		t.Errorf("closed %d after clicking the first ×, want 0", acts.closed)
	}
}

// TestStatusBarSaysWhereTheCaretIs checks the line under the editor.
func TestStatusBarSaysWhereTheCaretIs(t *testing.T) {
	acts := &recorder{}
	tab := tabOf("notes.txt", "alpha\nbeta")
	s := State{Tabs: []Tab{tab}, Message: "hello"}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)
	if !tt.HasText("Ln 1, Col 1") {
		t.Errorf("texts %q: the status bar shows the caret", tt.Texts())
	}
	if !tt.HasText("2 lines") {
		t.Errorf("texts %q: the status bar counts the lines", tt.Texts())
	}
	if !tt.HasText("hello") {
		t.Errorf("texts %q: the status bar shows the message", tt.Texts())
	}
}

// TestEmptyWindowOffersOpen shows the one way forward when no file is open.
func TestEmptyWindowOffersOpen(t *testing.T) {
	acts := &recorder{}
	tt := ui.NewTester(View(func() State { return State{} }, acts), 900, 600)
	if err := tt.Click("Open File…"); err != nil {
		t.Fatalf("%v: texts %q", err, tt.Texts())
	}
	if acts.opens != 1 {
		t.Errorf("opens %d, want 1", acts.opens)
	}
}
