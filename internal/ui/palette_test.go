package ui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// paletteOf is the palette as the app builds it: a query field, the items the
// query kept, and the hint under them.
func paletteOf(query string, selected int, n int) *CommandPalette {
	items := make([]PaletteItem, n)
	for i := range items {
		items[i] = PaletteItem{ID: fmt.Sprint("item", i), Title: fmt.Sprint("Item ", i), Detail: "Ctrl+A"}
	}
	return &CommandPalette{
		Title:       "Command Palette",
		Query:       &query,
		Placeholder: "Type a command",
		Items:       items,
		Selected:    selected,
		Empty:       "Nothing matches",
		Hint:        "Enter runs",
	}
}

// TestPaletteSaysWhatItHolds: the palette names itself, says what to type,
// shows every item with what it is on the right, and says which keys work.
func TestPaletteSaysWhatItHolds(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n"), tabOf("two.md", "")}, Palette: paletteOf("", 0, 3)}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	for _, text := range []string{"Command Palette", "Item 0", "Item 2", "Ctrl+A", "Enter runs"} {
		if !tt.HasText(text) {
			t.Errorf("texts %q: the palette says %q", tt.Texts(), text)
		}
	}
	// The window under it is still drawn: the command it runs shows there.
	if !tt.HasText("one.go") {
		t.Errorf("texts %q: the tabs are still there under the palette", tt.Texts())
	}
}

// TestPaletteSaysWhenNothingMatches: a query that keeps nothing says so,
// rather than showing an empty card.
func TestPaletteSaysWhenNothingMatches(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Palette: paletteOf("zzz", 0, 0)}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	if !tt.HasText("Nothing matches") {
		t.Errorf("texts %q: the palette says nothing matches", tt.Texts())
	}
}

// TestPaletteRowsAreClicked: a row runs the item it shows, by the place it
// holds in what the query kept.
func TestPaletteRowsAreClicked(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Palette: paletteOf("", 0, 3)}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	if err := tt.Click("Item 2"); err != nil {
		t.Fatalf("clicking a row: %v (texts %q)", err, tt.Texts())
	}
	if acts.done["palettePick:2"] != 1 {
		t.Errorf("ran %v, want the third item picked", acts.done)
	}
}

// TestPaletteKeysMoveAndPick: the arrows and the page keys move the
// highlight, Enter picks, Escape closes, and the letters go to the field.
func TestPaletteKeysMoveAndPick(t *testing.T) {
	acts := &recorder{}
	query := ""
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Palette: paletteOf(query, 0, 3)}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	for _, k := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyPageDown, ui.KeyPageUp, ui.KeyEnter, ui.KeyEscape} {
		tt.Key(0, k)
	}
	want := []string{"paletteMove:1", "paletteMove:-1", "paletteMove:9", "paletteMove:-9", "palettePick:0", "paletteClose"}
	for _, id := range want {
		if acts.done[id] != 1 {
			t.Errorf("ran %v, want %q once", acts.done, id)
		}
	}

	// A letter is the field's: it is typed in, not taken as a command.
	tt.Type("save")
	if s.Palette.Query == nil || *s.Palette.Query != "save" {
		t.Errorf("query %q after typing, want save", *s.Palette.Query)
	}
	if len(acts.done) != len(want) {
		t.Errorf("ran %v: a letter ran a command", acts.done)
	}
}

// TestPaletteWindowFollowsTheSelection: a list longer than the card shows
// the items around the highlighted one, not the first of them.
func TestPaletteWindowFollowsTheSelection(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Palette: paletteOf("", 12, 14)}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	if tt.HasText("Item 0") {
		t.Errorf("texts %q: the card slid past the first items", tt.Texts())
	}
	if !tt.HasText("Item 4") || !tt.HasText("Item 12") {
		t.Errorf("texts %q: the card holds the highlighted item and the items before it", tt.Texts())
	}
}

// TestPaletteClosedDrawsNothing: a nil palette is a window like any other.
func TestPaletteClosedDrawsNothing(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	if tt.HasText("Command Palette") || tt.HasText("Enter runs") {
		t.Errorf("texts %q: no palette is open, so none is drawn", tt.Texts())
	}
}

// TestPaletteIsOverTheWindow: the palette is drawn over the window, not
// under it — its card is within the window and around its middle, and the
// keys work with it there.
func TestPaletteIsOverTheWindow(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Palette: paletteOf("", 0, 3)}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	title, ok := tt.Find("Command Palette")
	if !ok {
		t.Fatalf("texts %q: the palette has no title", tt.Texts())
	}
	last, _ := tt.Find("Enter runs")
	if title.Y < 0 || last.Y > 600 {
		t.Errorf("the palette runs from y=%v to y=%v, outside the 600 of the window", title.Y, last.Y)
	}
	if title.Y < 150 {
		t.Errorf("the palette starts at y=%v, above the middle of the window", title.Y)
	}
	if err := tt.Click("Item 1"); err != nil {
		t.Fatalf("clicking a row: %v", err)
	}
	if acts.done["palettePick:1"] != 1 {
		t.Errorf("ran %v, want the second item picked", acts.done)
	}
}
