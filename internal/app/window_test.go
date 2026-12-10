package app

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"sumi/internal/codec"
	uiw "sumi/internal/ui"
)

// TestTheWindowDrawsTheApp: what the app publishes is what the window shows,
// read in the bindings that show it and nowhere else.
func TestTheWindowDrawsTheApp(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	a.tabs = []*tab{a.newTab("/notes/one.go", "one.go", codec.Decoded{Text: "package one\n"})}
	a.active = 0
	a.message = "hello"
	a.publish()

	tt := ui.NewTester(uiw.View(a.view, a), 900, 600)
	for _, text := range []string{"one.go", "hello", "Line 1/2", "Col 1"} {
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

	// A second tab takes the front, and the bar follows it.
	a.NewFile()
	if got := len(a.view.Tabs.Peek()); got != 2 {
		t.Fatalf("the window holds %d tabs, want 2", got)
	}
	if got := a.view.Active.Peek(); got != 1 {
		t.Errorf("the tab in front is %d, want 1", got)
	}
}

// TestTheSidePublishesItsRows: opening a folder gives the tree its rows.
func TestTheSidePublishesItsRows(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := dir + "/notes.txt"
	if err := os.WriteFile(path, []byte("hi"), 0o644); err != nil {
		t.Fatalf("%v", err)
	}
	a := newApp()
	a.tabs = []*tab{a.newTab(path, "notes.txt", codec.Decoded{Text: "hi"})}
	a.active = 0

	a.ToggleSide()
	if a.view.Side.Peek() == nil {
		t.Fatal("the window has no tree after the one that shows it")
	}
	rows := a.view.Side.Peek().Roots.Peek()
	if len(rows) != 1 || rows[0].Name != "notes.txt" || !rows[0].Active {
		t.Errorf("the tree shows %+v, want the file in front", rows)
	}
}

// TestTheSettingsPageReachesTheWindow: the page over the window is the
// settings as they are set.
func TestTheSettingsPageReachesTheWindow(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	a.ToggleSettings()
	page := a.view.Settings.Peek()
	if page == nil {
		t.Fatal("the settings page is open, and the window is given none")
	}
	if len(page.Rows) != len(prefs) {
		t.Errorf("the page holds %d rows, want the %d settings", len(page.Rows), len(prefs))
	}
	a.ToggleSettings()
	if a.view.Settings.Peek() != nil {
		t.Error("the page is closed, and the window still shows it")
	}
}

// TestThePaletteRunsWhatIsPicked: the typed query cuts the list down, and a
// press on an item runs it under the palette.
func TestThePaletteRunsWhatIsPicked(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	a.TogglePalette()
	tt := ui.NewTester(uiw.View(a.view, a), 900, 600)
	tt.Type("newfile")
	tt.Frame()
	if !tt.HasText("New File") {
		t.Fatalf("texts %q: the query keeps the command it names", tt.Texts())
	}
	if err := tt.Click("New File"); err != nil {
		t.Fatalf("%v: texts %q", err, tt.Texts())
	}
	if len(a.tabs) != 1 {
		t.Errorf("%d tabs after picking New File, want 1", len(a.tabs))
	}
	if a.view.Palette.Peek() != nil {
		t.Error("the palette stays over the window after running an item")
	}
}

// TestTheTreeOpensAFolderPressed: a press on a folder opens it, reads it, and
// the rows under it show.
func TestTheTreeOpensAFolderPressed(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	if err := os.MkdirAll(dir+"/drafts", 0o755); err != nil {
		t.Fatalf("%v", err)
	}
	if err := os.WriteFile(dir+"/drafts/one.txt", []byte("x"), 0o644); err != nil {
		t.Fatalf("%v", err)
	}
	a := newApp()
	a.ToggleSide()
	a.show(dir)
	tt := ui.NewTester(uiw.View(a.view, a), 900, 600)
	if !tt.HasText("drafts") {
		t.Fatalf("texts %q: the tree shows the folder", tt.Texts())
	}
	if err := tt.Click("drafts"); err != nil {
		t.Fatalf("%v: texts %q", err, tt.Texts())
	}
	tt.Frame()
	if !a.side.opened(dir + "/drafts") {
		t.Fatal("a press on a folder leaves it closed")
	}
	if !tt.HasText("one.txt") {
		t.Errorf("texts %q: the rows of the open folder show", tt.Texts())
	}
}
