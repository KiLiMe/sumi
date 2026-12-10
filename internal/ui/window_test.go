package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestWindowDrawsWhatItHolds: the window draws the tabs, the tree beside the
// text and the bar under them, reading the model's signals where it shows
// them and nowhere else.
func TestWindowDrawsWhatItHolds(t *testing.T) {
	tab := tabOf("one.go", "package one\n")
	tab.Encoding = "UTF-8"
	tab.Ending = "\n"
	m := modelOf(tab)
	m.Message.Set("hello")
	m.Zoom.Set(100)
	m.Encodings.Set([]string{"UTF-8", "GB18030"})
	sideOf := NewSide(200)
	sideOf.Title.Set("notes")
	sideOf.Read = func(string) {}
	sideOf.Roots.Set([]TreeRow{{Path: "/notes/one.go", Name: "one.go", Active: true}})
	if sideOf.Expanded == nil {
		t.Fatal("no expanded set")
	}
	m.Side.Set(sideOf)

	tt := ui.NewTester(View(m, &recorder{}), 900, 600)
	for _, text := range []string{"one.go", "notes", "Line 1/2", "Col 1", "hello", "100%", "UTF-8"} {
		if !tt.HasText(text) {
			t.Errorf("texts %q: the window says %q", tt.Texts(), text)
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("reads outside bindings: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("writes in a view's body: %v", w)
	}
}

// TestWindowFollowsTheSignals: the parts of the window change with the
// model, without the view being made again.
func TestWindowFollowsTheSignals(t *testing.T) {
	m := modelOf(tabOf("one.go", "package one\n"), tabOf("two.md", "# two\n"))
	acts := &recorder{}
	tt := ui.NewTester(View(m, acts), 900, 600)

	if !tt.HasText("one.go") || !tt.HasText("Line 1/2") {
		t.Fatalf("texts %q: the first tab is in front", tt.Texts())
	}
	m.Active.Set(1)
	tt.Frame()
	if !tt.HasText("Line 1/2") || !tt.HasText("two.md") {
		t.Errorf("texts %q: the second tab took the bar", tt.Texts())
	}
	if err := tt.Click("two.md"); err != nil {
		t.Fatal(err)
	}
	if acts.selected != 1 {
		t.Errorf("selected %d by clicking the second tab, want 1", acts.selected)
	}
	m.Message.Set("saved")
	tt.Frame()
	if !tt.HasText("saved") {
		t.Errorf("texts %q: the bar says what the app said", tt.Texts())
	}
	m.Settings.Set(settingsOf())
	tt.Frame()
	if !tt.HasText("Wrap long lines") {
		t.Errorf("texts %q: the settings page shows as it opens", tt.Texts())
	}
	m.Settings.Set(nil)
	tt.Frame()
	if tt.HasText("Wrap long lines") {
		t.Errorf("texts %q: the page goes as it closes", tt.Texts())
	}
}
