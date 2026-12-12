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

// TestSessionKeepsWhatTheWindowWasTold: the encoding a tab writes and a scheme
// the user picked are in the session — a re-read of the file gives back neither
// — and come back with the tabs.
func TestSessionKeepsWhatTheWindowWasTold(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("alpha\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &App{settings: store.Default()}
	a.open(path)
	a.SetEncoding(codec.GB18030)
	a.SetLanguage("Go")
	files, _ := a.sessionFiles()
	if len(files) != 1 {
		t.Fatalf("the session names %d files, want 1", len(files))
	}
	if files[0].Encoding != string(codec.GB18030) {
		t.Errorf("the session says %q, want the chosen encoding", files[0].Encoding)
	}
	if files[0].Language != "Go" {
		t.Errorf("the session says the scheme %q, want the one the user picked", files[0].Language)
	}

	spath := filepath.Join(dir, "kept."+sessionExt)
	if err := a.writeSession(spath, files, 0); err != nil {
		t.Fatalf("writing the session: %v", err)
	}
	b := &App{settings: store.Default()}
	if opened, _, ok := b.loadSession(spath, true); !ok || opened != 1 {
		t.Fatalf("the session opened %d files (ok %v), want 1", opened, ok)
	}
	tab := b.tabs[0]
	if tab.enc != codec.GB18030 || !tab.encDirty {
		t.Errorf("the tab writes %q (changed %v), want GB18030 and a change to save", tab.enc, tab.encDirty)
	}
	if !tab.langChosen || tab.lang != "Go" {
		t.Errorf("the tab reads %q (chosen %v), want the Go the user picked", tab.lang, tab.langChosen)
	}
	if l := tab.buf.Language(); l == nil || l.Name != "Go" {
		t.Errorf("the buffer reads %v, want the Go scheme", l)
	}
}

// TestASessionDoesNotPinTheSchemeOfAFile: a tab whose scheme comes from the
// file does not name it in the session, so that the file still says what it is
// when it is opened again.
func TestASessionDoesNotPinTheSchemeOfAFile(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte("package main\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.open(path)

	files, _ := a.sessionFiles()
	if files[0].Language != "" {
		t.Errorf("the session names the scheme %q, want it left to the file", files[0].Language)
	}
	if files[0].Encoding != string(codec.UTF8) {
		t.Errorf("the session says %q, want the encoding the tab writes", files[0].Encoding)
	}
}

// TestASessionNamingAnUnknownEncodingLeavesTheFilesOwn: a session from a version
// with more encodings than this one is not taken at its word.
func TestASessionNamingAnUnknownEncodingLeavesTheFilesOwn(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("alpha\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.open(path)

	a.restoreTab(a.tabs[0], session.File{Path: path, Encoding: "KOI8-R"})

	if got := a.tabs[0].enc; got != codec.UTF8 {
		t.Errorf("the tab writes %q, want the UTF-8 the file is in", got)
	}
	if a.tabs[0].encDirty {
		t.Error("a name the window does not know counts as a change to save")
	}
}

// TestTheZoomOfATabComesBackWithTheSession: the zoom is the tab's own and not a
// setting, so the session is what keeps it; a tab drawn at the settings' size
// says nothing about it (ADR-025).
func TestTheZoomOfATabComesBackWithTheSession(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("alpha\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &App{settings: store.Default()}
	a.open(path)
	a.SetZoom(150)
	files, _ := a.sessionFiles()
	if files[0].Zoom != 150 {
		t.Fatalf("the session says zoom %d, want 150", files[0].Zoom)
	}

	b := &App{settings: store.Default()}
	b.open(path)
	if got := b.tabs[0].zoomOf(); got != 100 {
		t.Fatalf("the tab opens at %d%%, want the settings' 100%%", got)
	}
	b.restoreTab(b.tabs[0], files[0])
	if got := b.tabs[0].zoomOf(); got != 150 {
		t.Errorf("the tab came back at %d%%, want 150%%", got)
	}
	if got, want := b.tabs[0].st.Font.Size, store.Default().FontSize*1.5; got != want {
		t.Errorf("the text came back at %v, want %v", got, want)
	}

	c := &App{settings: store.Default()}
	c.open(path)
	if files, _ := c.sessionFiles(); files[0].Zoom != 0 {
		t.Errorf("a tab at the settings' size records zoom %d, want none", files[0].Zoom)
	}
}
