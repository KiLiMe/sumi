package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"sumi/internal/codec"
	"sumi/internal/store"
)

// TestZoomStepsTheSizeOfTheText: a step is one DIP, the bar counts it from
// the size of a fresh install, and the window's limits hold the ends.
func TestZoomStepsTheSizeOfTheText(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	a.tabs = []*tab{a.newTab("notes.txt", "notes.txt", codec.Decoded{Text: "alpha"})}
	a.active = 0
	if got := zoomPercent(a.settings.FontSize); got != 100 {
		t.Fatalf("a fresh install is at %d%%, want 100%%", got)
	}

	a.ZoomIn()
	if a.settings.FontSize != 14 || zoomPercent(a.settings.FontSize) != 108 {
		t.Errorf("one step up is %v (%d%%), want 14 (108%%)", a.settings.FontSize, zoomPercent(a.settings.FontSize))
	}
	if got := a.tabs[0].st.Font.Size; got != 14 {
		t.Errorf("the tab's text is %v, want 14", got)
	}

	a.ResetZoom()
	if a.settings.FontSize != zoomBase {
		t.Errorf("actual size is %v, want %v", a.settings.FontSize, float32(zoomBase))
	}

	for range 100 {
		a.ZoomOut()
	}
	if a.settings.FontSize != store.MinFontSize {
		t.Errorf("zooming out stops at %v, got %v", float32(store.MinFontSize), a.settings.FontSize)
	}
}

// TestLineEndingIsAChange: the file on disk keeps its ending until the user
// saves, so converting the ending marks the tab changed.
func TestLineEndingIsAChange(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	a.tabs = []*tab{a.newTab("notes.txt", "notes.txt", codec.Decoded{Text: "alpha"})}
	a.active = 0
	if a.tabs[0].modified() {
		t.Fatal("a tab read from a file starts unchanged")
	}
	a.SetLineEnding("\r\n")
	if got := a.tabs[0].ending; got != "\r\n" {
		t.Errorf("the tab is written with %q, want CR+LF", got)
	}
	if !a.tabs[0].modified() {
		t.Error("a converted ending is a change to save")
	}
	a.SetLineEnding("\r\n")
	if !a.tabs[0].modified() {
		t.Error("the same ending twice keeps the change")
	}
}

// TestSavingWritesTheEndingTheBarNames: saving writes every line break the
// one way the tab says, and the tab stops counting as changed.
func TestSavingWritesTheEndingTheBarNames(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &App{settings: store.Default()}
	a.tabs = []*tab{a.newTab(path, filepath.Base(path), codec.Decoded{Text: "one\ntwo\n"})}
	a.active = 0
	if got := a.tabs[0].ending; got != "\n" {
		t.Fatalf("an LF file is read as %q, want LF", got)
	}

	a.SetLineEnding("\r\n")
	a.SaveFile()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "one\r\ntwo\r\n" {
		t.Errorf("the file holds %q, want %q", data, "one\r\ntwo\r\n")
	}
	if a.tabs[0].modified() {
		t.Error("the tab still has changes after being written")
	}
}

// TestNewFileOnWindowsIsCrLf: a new file is written the way Notepad writes
// it, and the bar says so before the first save.
func TestNewFileOnWindowsIsCrLf(t *testing.T) {
	a := &App{settings: store.Default()}
	a.tabs = []*tab{a.newTab("", "untitled", codec.Decoded{})}
	want := "\n"
	if runtime.GOOS == "windows" {
		want = "\r\n"
	}
	if got := a.tabs[0].ending; got != want {
		t.Errorf("a new file is written with %q, want %q", got, want)
	}
	if a.tabs[0].modified() {
		t.Error("a new file with no text is not a change")
	}
}
