package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sumi/internal/codec"
	"sumi/internal/session"
	"sumi/internal/store"
)

// TestSessionFilesListTabsInOrder: a session names the files of the window
// in the order of its tabs, says which tab was in front, and leaves out a
// tab that was never written.
func TestSessionFilesListTabsInOrder(t *testing.T) {
	a := &App{settings: store.Default()}
	a.tabs = []*tab{
		a.newTab("/notes/a.txt", "a.txt", codec.Decoded{Text: "a"}),
		a.newTab("", "untitled", codec.Decoded{}),
		a.newTab("/notes/b.txt", "b.txt", codec.Decoded{Text: "b"}),
	}
	a.active = 2

	files, active := a.sessionFiles()
	if len(files) != 2 || files[0].Path != "/notes/a.txt" || files[1].Path != "/notes/b.txt" {
		t.Fatalf("the session names %v, want the two files with names", files)
	}
	if active != 1 {
		t.Errorf("the tab in front is %d of the session, want 1", active)
	}
}

// TestWriteSessionFileIsReadBack: saving writes a session file the package
// reads back with the same files.
func TestWriteSessionFileIsReadBack(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "session.sumisession")
	a := &App{settings: store.Default()}

	if err := a.writeSession(path, []session.File{{Path: "/notes/a.txt", Caret: 2}, {Path: "/notes/b.txt"}}, 1); err != nil {
		t.Fatal("writing the session failed")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	s, err := session.Parse(data)
	if err != nil {
		t.Fatalf("the written session does not read back: %v", err)
	}
	if len(s.Files) != 2 || s.Files[0].Path != "/notes/a.txt" || s.Files[0].Caret != 2 || s.Active != 1 {
		t.Errorf("the session reads as %+v", s)
	}
}

// TestOpenSessionOpensTabsAndCountsGone: opening a session opens the files
// it names, leaves the tab in front where the session had it, and says how
// many files are gone rather than passing over them in silence.
func TestOpenSessionOpensTabsAndCountsGone(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "one.txt")
	second := filepath.Join(dir, "two.txt")
	for _, p := range []string{first, second} {
		if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	gone := filepath.Join(dir, "gone.txt")

	// The session names a file that is no longer there between the two that
	// are, so the tabs and the file in front both have to be found again.
	a := &App{settings: store.Default()}
	spath := filepath.Join(dir, "mixed."+sessionExt)
	if err := a.writeSession(spath, []session.File{{Path: first}, {Path: gone}, {Path: second}}, 2); err != nil {
		t.Fatal("writing the session failed")
	}

	a = &App{settings: store.Default()}
	a.openSession(spath)
	if len(a.tabs) != 2 {
		t.Fatalf("the session opened %d tabs, want 2", len(a.tabs))
	}
	if a.tabs[0].path != first || a.tabs[1].path != second {
		t.Errorf("the tabs edit %q and %q, want %q and %q", a.tabs[0].path, a.tabs[1].path, first, second)
	}
	if a.active != 1 {
		t.Errorf("the tab in front is %d, want 1 (the second file)", a.active)
	}
	if a.message == "" {
		t.Error("the window said nothing about the file that is gone")
	}
}

// TestOpenSessionOfRelativePaths: a session saved beside the files it names
// opens them after the folder moves, since relative paths resolve from the
// session file's folder.
func TestOpenSessionOfRelativePaths(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	spath := filepath.Join(dir, "session."+sessionExt)
	a := &App{settings: store.Default()}
	if err := a.writeSession(spath, []session.File{{Path: "notes.txt"}}, 0); err != nil {
		t.Fatal("writing the session failed")
	}

	a = &App{settings: store.Default()}
	a.openSession(spath)
	if len(a.tabs) != 1 {
		t.Fatalf("the session opened %d tabs, want 1", len(a.tabs))
	}
	if want := filepath.Join(dir, "notes.txt"); a.tabs[0].path != want {
		t.Errorf("the tab edits %q, want %q", a.tabs[0].path, want)
	}
}

// TestOpenSessionOfABrokenFileSaysSo: a file that is not a session is
// reported with its code, and opens nothing.
func TestOpenSessionOfABrokenFileSaysSo(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "broken."+sessionExt)
	if err := os.WriteFile(path, []byte("{\"version\": 99}"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.openSession(path)
	if len(a.tabs) != 0 {
		t.Errorf("a broken session opened %d tabs, want none", len(a.tabs))
	}
	if want := "E306"; !strings.Contains(a.message, want) {
		t.Errorf("the window says %q, want it to name %s", a.message, want)
	}
}
