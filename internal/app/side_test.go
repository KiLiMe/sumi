package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo"

	"sumi/internal/codec"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// TestRowsNestOpenedFolders: the pane shows the folders that are open and
// what they hold, parents before children, and marks the file in front.
func TestRowsNestOpenedFolders(t *testing.T) {
	s := &sidePane{
		root: "/notes",
		dirs: map[string][]sys.DirEntry{
			"/notes": {
				{Name: "drafts", IsDir: true},
				{Name: "todo.txt"},
			},
			"/notes/drafts": {
				{Name: "one.txt"},
			},
		},
		open: map[string]bool{"/notes": true},
	}

	rows := s.rows("")
	if len(rows) != 2 {
		t.Fatalf("a closed folder shows %d rows, want 2", len(rows))
	}
	if rows[0].Name != "drafts" || !rows[0].Dir || rows[0].Open || rows[0].Depth != 0 {
		t.Errorf("the first row is %+v, want the closed folder at depth 0", rows[0])
	}

	s.open["/notes/drafts"] = true
	rows = s.rows("/notes/drafts/one.txt")
	if len(rows) != 3 {
		t.Fatalf("an open folder shows %d rows, want 3", len(rows))
	}
	if rows[0].Name != "drafts" || !rows[0].Open {
		t.Errorf("the opened folder reads %+v", rows[0])
	}
	if rows[1].Name != "one.txt" || rows[1].Depth != 1 {
		t.Errorf("what an open folder holds is depth 1, read %+v", rows[1])
	}
	if !rows[1].Active {
		t.Error("the file in front is marked active")
	}
	if rows[2].Name != "todo.txt" || rows[2].Active {
		t.Errorf("the second file reads %+v, want it after the folder's contents", rows[2])
	}
}

// TestRowsWithoutAFolder: a pane with no folder shows nothing, so a window
// that has not been pointed at one draws an empty column, not a stray line.
func TestRowsWithoutAFolder(t *testing.T) {
	s := &sidePane{dirs: map[string][]sys.DirEntry{"/": {{Name: "x"}}}}
	if rows := s.rows(""); len(rows) != 0 {
		t.Errorf("a pane with no folder shows %d rows, want 0", len(rows))
	}
	if s.title() != "" {
		t.Errorf("a pane with no folder is titled %q", s.title())
	}
}

// TestToggleSideShowsFolderOfTheFileInFront: the pane opens on the folder of
// the file being edited, so the window says where that file is without a
// second command.
func TestToggleSideShowsFolderOfTheFileInFront(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &App{settings: store.Default()}
	a.tabs = []*tab{a.newTab(path, filepath.Base(path), codec.Decoded{Text: "hi"})}
	a.active = 0

	a.ToggleSide()
	if !a.side.shown {
		t.Fatal("the tree stays hidden after being toggled on")
	}
	if a.side.root != dir {
		t.Errorf("the tree shows %q, want %q", a.side.root, dir)
	}
	if rows := a.side.rows(path); len(rows) != 1 || !rows[0].Active {
		t.Errorf("the open folder shows %+v, want the file it holds", rows)
	}

	a.ToggleSide()
	if a.sideState() != nil {
		t.Error("a hidden tree is still handed to the view")
	}
}

// TestSideRowTogglesAFolder: a press on a folder opens it, reading it once,
// and a second press closes it.
func TestSideRowTogglesAFolder(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "drafts"), 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "drafts", "one.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &App{settings: store.Default()}
	a.show(dir)
	if rows := a.side.rows(""); len(rows) != 1 || rows[0].Open {
		t.Fatalf("a folder starts closed, read %+v", rows)
	}

	drafts := filepath.Join(dir, "drafts")
	a.SideRow(drafts)
	if !a.side.open[drafts] {
		t.Fatal("a press on a folder leaves it closed")
	}
	if rows := a.side.rows(""); len(rows) != 2 || rows[1].Name != "one.txt" {
		t.Errorf("an opened folder shows %+v, want what it holds", rows)
	}

	a.SideRow(drafts)
	if a.side.open[drafts] {
		t.Error("a second press leaves the folder open")
	}
	if rows := a.side.rows(""); len(rows) != 1 {
		t.Errorf("a closed folder shows %+v, want only itself", rows)
	}
}

// TestSideRowOpensAFile: a press on a file brings it to the front as a tab.
func TestSideRowOpensAFile(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("alpha\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &App{settings: store.Default()}
	a.show(dir)
	a.SideRow(path)

	if len(a.tabs) != 1 {
		t.Fatalf("a press on a file opened %d tabs, want 1", len(a.tabs))
	}
	if a.tabs[0].path != path {
		t.Errorf("the tab edits %q, want %q", a.tabs[0].path, path)
	}
	if got := a.tabs[0].buf.String(); got != "alpha\n" {
		t.Errorf("the tab holds %q, want the file's text", got)
	}
}

// rowNames is what the pane shows, top to bottom.
func rowNames(rows []uiw.TreeRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Name
	}
	return out
}

// TestRefreshingTheTreeReadsTheFoldersAgain: a file another program adds shows
// up on a refresh, in the folder itself and in one that is opened, without the
// folder being folded and opened again.
func TestRefreshingTheTreeReadsTheFoldersAgain(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	drafts := filepath.Join(dir, "drafts")
	if err := os.Mkdir(drafts, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	for _, path := range []string{filepath.Join(dir, "one.txt"), filepath.Join(drafts, "a.txt")} {
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	a := &App{settings: store.Default()}
	a.show(dir)
	a.SideRow(drafts) // the folder is open, and its listing is kept

	for _, path := range []string{filepath.Join(dir, "two.txt"), filepath.Join(drafts, "b.txt")} {
		if err := os.WriteFile(path, []byte("y"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	a.RefreshSide()

	want := []string{"drafts", "a.txt", "b.txt", "one.txt", "two.txt"}
	if got := rowNames(a.side.rows("")); !slices.Equal(got, want) {
		t.Errorf("the tree shows %v, want %v", got, want)
	}

	// A folder that is gone closes rather than staying open over nothing, as
	// it does when it cannot be read on being opened.
	if err := os.RemoveAll(drafts); err != nil {
		t.Fatalf("RemoveAll: %v", err)
	}
	a.RefreshSide()
	if a.side.open[drafts] {
		t.Error("a folder that is gone is still open")
	}
	if got := rowNames(a.side.rows("")); slices.Contains(got, "drafts") {
		t.Errorf("the tree shows %v, want the folder that is gone dropped", got)
	}
}

// TestTheWidthOfThePaneIsKept: the divider writes the width frame by frame, the
// settings hold it while the window is open, and the file is written once, on
// the way out: a drag is not a write of settings.json per pixel.
func TestTheWidthOfThePaneIsKept(t *testing.T) {
	noRealSettings(t)
	keep := writeSettings
	defer func() { writeSettings = keep }()
	var written []byte
	writes := 0
	writeSettings = func(data []byte) error {
		written, writes = data, writes+1
		return nil
	}

	a := newApp()
	a.side.width = 300.4 // a drag lands on a fraction of a DIP
	a.state()
	if got := a.settings.SideWidth; got != 300 {
		t.Errorf("the settings keep %v, want the 300 the divider was left at", got)
	}
	if writes != 0 {
		t.Errorf("settings.json was written %d times while the window was open, want none", writes)
	}

	a.onClose(&mygo.CloseEvent{})
	if writes != 1 {
		t.Fatalf("settings.json was written %d times on the way out, want once", writes)
	}
	s, err := store.Parse(written)
	if err != nil {
		t.Fatalf("the file written is not settings: %v", err)
	}
	if s.SideWidth != 300 {
		t.Errorf("the file keeps sideWidth %v, want 300", s.SideWidth)
	}
}

// TestThePaneOpensAtTheSavedWidth: the width of the settings is where the pane
// starts, and a width the user left it at comes back when it is hidden and
// shown again.
func TestThePaneOpensAtTheSavedWidth(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	a.settings.SideWidth = 260

	a.ToggleSide()
	if !a.side.shown || a.side.width != 260 {
		t.Errorf("the pane opens %v wide (shown %v), want 260", a.side.width, a.side.shown)
	}

	a.ToggleSide()
	a.side.width = 320
	a.ToggleSide()
	if a.side.width != 320 {
		t.Errorf("the pane comes back %v wide, want the 320 it was left at", a.side.width)
	}
}
