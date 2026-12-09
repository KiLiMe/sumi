package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// manySettings is a page with more lines than a short window holds, as the
// app's own has nine of them.
func manySettings(n int) *SettingsPage {
	rows := make([]Setting, n)
	for i := range rows {
		rows[i] = Setting{Name: "row", Label: "Row " + string(rune('A'+i)), Value: "on", Kind: SettingSwitch}
	}
	return &SettingsPage{
		Title: "Settings", Rows: rows, Done: "Done",
		FileLabel: "Settings file:", File: "/home/me/.config/sumi/settings.json",
	}
}

// TestSettingsPageFitsAShortWindow: the page is a card over the window, and
// the window may be shorter than the card wants to be — the button that
// closes it stays on the screen, and the rows scroll.
func TestSettingsPageFitsAShortWindow(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Settings: manySettings(20)}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 400)

	r, ok := tt.Find("Done")
	if !ok {
		t.Fatalf("texts %q: the page has no button to close it", tt.Texts())
	}
	if r.Y+r.H > 400 {
		t.Errorf("the button ends at y=%v, past the window's 400", r.Y+r.H)
	}
	if !tt.HasText("Row A") {
		t.Errorf("texts %q: the page shows the first of the settings", tt.Texts())
	}
}

// TestSettingsRowsScrollInAShortWindow: the rows that do not fit are below
// the card, and the wheel brings them up; the button stays where it is.
func TestSettingsRowsScrollInAShortWindow(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Settings: manySettings(20)}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 400)

	first, ok := tt.Find("Row A")
	if !ok {
		t.Fatalf("texts %q: the page shows the first setting", tt.Texts())
	}
	done, _ := tt.Find("Done")
	tt.Scroll(450, 200, 0, 200)
	tt.Frame()
	moved, _ := tt.Find("Row A")
	if moved.Y >= first.Y {
		t.Errorf("the first row stayed at y=%v after a scroll: the rows do not scroll", moved.Y)
	}
	if after, _ := tt.Find("Done"); after.Y != done.Y {
		t.Errorf("the button moved from y=%v to y=%v: it should stay on the card", done.Y, after.Y)
	}
}
