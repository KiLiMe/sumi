package app

import (
	"strconv"
	"strings"
	"testing"

	"sumi/internal/action"
	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/palette"
	uiw "sumi/internal/ui"
)

// goFile is a tab of a Go file: two functions and a type, at known lines.
func goFile(t *testing.T) *App {
	t.Helper()
	a := newApp()
	a.tabs = []*tab{a.newTab("/notes/list.go", "list.go", codec.Decoded{Text: "package notes\n\ntype Item struct{}\n\nfunc Open() {}\n\nfunc Close() {}\n"})}
	a.active = 0
	return a
}

// TestPaletteListsTheCommands: opened on a window of no tab, the palette
// holds the whole catalog, named as the menus name it.
func TestPaletteListsTheCommands(t *testing.T) {
	a := newApp()
	a.TogglePalette()
	page := a.palettePage()
	if page == nil {
		t.Fatal("the palette is open, and the view is given none")
	}
	if len(page.Items.Peek()) != len(action.All) {
		t.Errorf("the palette holds %d items, want the %d actions of the catalog", len(page.Items.Peek()), len(action.All))
	}
	for _, item := range page.Items.Peek() {
		if item.Title == "" {
			t.Errorf("an item of the palette has no title: %+v", item)
		}
	}
	if !strings.Contains(strings.Join(titles(page.Items.Peek()), " "), i18n.T("newFile")) {
		t.Errorf("the palette holds %v, want the command that opens a file", titles(page.Items.Peek()))
	}
}

// TestPaletteOffersTheSymbolsOfTheTabInFront: a Go file offers its functions
// and types after the commands, on the lines they start on.
func TestPaletteOffersTheSymbolsOfTheTabInFront(t *testing.T) {
	a := goFile(t)
	a.TogglePalette()
	page := a.palettePage()

	got := map[string]string{}
	for _, it := range page.Items.Peek() {
		got[it.ID] = it.Title + " " + it.Detail
	}
	for _, want := range []string{"symbol:2", "symbol:4", "symbol:6"} {
		if _, ok := got[want]; !ok {
			t.Errorf("the palette holds %v, want %q", got, want)
		}
	}
	if got["symbol:4"] != "Open function" {
		t.Errorf("the item of the first function is %q, want %q", got["symbol:4"], "Open function")
	}
	if got["symbol:2"] != "Item type" {
		t.Errorf("the item of the type is %q, want %q", got["symbol:2"], "Item type")
	}
}

// TestPaletteKeepsWhatTheQueryNames: the query cuts the list down to the
// commands it names, and picking one runs it.
func TestPaletteKeepsWhatTheQueryNames(t *testing.T) {
	a := newApp()
	a.TogglePalette()
	a.palette.page.Query.Set("newfile")
	a.PaletteQuery()

	page := a.palettePage()
	if len(page.Items.Peek()) != 1 || page.Items.Peek()[0].ID != "newFile" {
		t.Fatalf("the query kept %v, want the command it names", titles(page.Items.Peek()))
	}
	before := len(a.tabs)
	a.PickPalette(a.palette.page.Selected.Peek())
	if len(a.tabs) != before+1 {
		t.Errorf("%d tabs after picking New File, want %d", len(a.tabs), before+1)
	}
	if a.palette.open {
		t.Error("the palette is still open after running an item")
	}
}

// TestPickingASymbolGoesToItsLine: a symbol's item moves the cursor to the
// line the text declares it on.
func TestPickingASymbolGoesToItsLine(t *testing.T) {
	a := goFile(t)
	a.TogglePalette()
	// The item of the second function, found by what it runs rather than by
	// a query that the commands answer too.
	at := -1
	for i, it := range a.kept() {
		if it.ID == "symbol:6" {
			at = i
		}
	}
	if at < 0 {
		t.Fatalf("the palette holds %v, want the item of the second function", titles(a.palettePage().Items.Peek()))
	}
	a.PickPalette(at)
	if got := a.current().st.CursorPos().Line; got != 6 {
		t.Errorf("the cursor is on line %d, want 6", got)
	}
}

// TestPaletteMovesThroughTheWholeList: a step past an end comes back on the
// other, and the highlight stays on an item of what the query keeps.
func TestPaletteMovesThroughTheWholeList(t *testing.T) {
	a := newApp()
	a.TogglePalette()
	n := len(a.kept())

	a.MovePalette(-1)
	if a.palette.page.Selected.Peek() != n-1 {
		t.Errorf("selected %d after stepping back from the first item, want %d", a.palette.page.Selected.Peek(), n-1)
	}
	a.MovePalette(1)
	if a.palette.page.Selected.Peek() != 0 {
		t.Errorf("selected %d after stepping on from the last, want 0", a.palette.page.Selected.Peek())
	}

	// A query that keeps less than what was highlighted leaves the highlight
	// in the list, as the view draws it.
	a.MovePalette(5)
	a.palette.page.Query.Set("newfile")
	a.PaletteQuery()
	if got := a.palette.page.Selected.Peek(); got != 0 {
		t.Errorf("the view highlights item %d of a list of one, want 0", got)
	}
}

// TestPalettePickingNothingRunsNothing: an index past what the query keeps
// is a click that missed, and runs no command.
func TestPalettePickingNothingRunsNothing(t *testing.T) {
	a := goFile(t)
	a.TogglePalette()
	before := len(a.tabs)
	a.PickPalette(9999)
	a.PickPalette(-1)
	if len(a.tabs) != before {
		t.Errorf("%d tabs after picking past the list, want %d", len(a.tabs), before)
	}
}

// TestPaletteKeysReachTheApp: the keys of the panel are ids of the catalog
// of the bar, so pressing Enter runs what Enter means there.
func TestPaletteKeysReachTheApp(t *testing.T) {
	a := newApp()
	a.TogglePalette()
	a.palette.page.Query.Set("newfile")
	a.PaletteQuery()

	before := len(a.tabs)
	a.Do("paletteMove:1")
	a.Do("paletteMove:-1")
	a.Do("palettePick:" + strconv.Itoa(a.palette.page.Selected.Peek()))
	if len(a.tabs) != before+1 {
		t.Errorf("%d tabs after Enter on New File, want %d", len(a.tabs), before+1)
	}
	if a.palette.open {
		t.Error("the palette is still open after Enter")
	}

	a.TogglePalette()
	a.Do("paletteClose")
	if a.palette.open {
		t.Error("the palette is still open after Escape")
	}
}

// TestPaletteTogglesAndCloses: the action that opens the palette closes it
// too, and the view is given none once it is closed.
func TestPaletteTogglesAndCloses(t *testing.T) {
	a := goFile(t)
	a.TogglePalette()
	if !a.palette.open {
		t.Fatal("the palette is not open after the action that opens it")
	}
	a.TogglePalette()
	if a.palette.open || a.palettePage() != nil {
		t.Error("the palette is still open after the action that closes it")
	}
	a.ClosePalette() // closing a closed palette changes nothing
}

// titles is the titles of the items of a palette, for a message.
func titles(items []uiw.PaletteItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Title
	}
	return out
}

// TestALongTextKeepsTheCommands: a file with more symbols than the palette
// holds still lists every command, and the list stays within the limit.
func TestALongTextKeepsTheCommands(t *testing.T) {
	var b strings.Builder
	b.WriteString("package p\n")
	for i := 0; i < palette.Limit+50; i++ {
		b.WriteString("func F")
		b.WriteString(strconv.Itoa(i))
		b.WriteString("() {}\n")
	}
	a := newApp()
	a.tabs = []*tab{a.newTab("/notes/many.go", "many.go", codec.Decoded{Text: b.String()})}
	a.active = 0
	a.TogglePalette()

	items := a.palettePage().Items.Peek()
	if len(items) > palette.Limit {
		t.Errorf("the palette holds %d items, want at most %d", len(items), palette.Limit)
	}
	held := map[string]bool{}
	for _, it := range items {
		held[it.ID] = true
	}
	for _, act := range action.All {
		if !held[act.ID] {
			t.Errorf("a long text pushed the command %q out of the palette", act.ID)
		}
	}
	if !held["symbol:1"] || !held["symbol:2"] {
		t.Error("the first symbols of the text are not in the palette")
	}
}
