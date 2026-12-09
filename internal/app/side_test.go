package app

import (
	"os"
	"path/filepath"
	"testing"

	"sumi/internal/codec"
	"sumi/internal/store"
	"sumi/internal/sys"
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
