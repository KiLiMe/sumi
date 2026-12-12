package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"sumi/internal/codec"
	"sumi/internal/store"
)

// TestZoomStepsTheSizeOfTheTextOfOneTab: a step is ten percent of the settings'
// size, the tab in front is the one it grows, and the window's limits hold the
// ends — the settings themselves are not touched (ADR-025).
func TestZoomStepsTheSizeOfTheTextOfOneTab(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	a.tabs = []*tab{
		a.newTab("one.txt", "one.txt", codec.Decoded{Text: "alpha"}),
		a.newTab("two.txt", "two.txt", codec.Decoded{Text: "beta"}),
	}
	a.active = 0
	if got := a.tabs[0].zoomOf(); got != 100 {
		t.Fatalf("a fresh tab is at %d%%, want 100%%", got)
	}

	a.ZoomIn()
	if got := a.tabs[0].zoomOf(); got != 110 {
		t.Errorf("one step up is %d%%, want 110%%", got)
	}
	if got := a.tabs[0].st.Font.Size; got != 14.3 {
		t.Errorf("the tab's text is %v, want the 14.3 that 110%% of 13 names", got)
	}
	if got := a.tabs[1].zoomOf(); got != 100 {
		t.Errorf("the other tab is at %d%%, want the 100 it was left at", got)
	}
	if a.settings.FontSize != store.Default().FontSize {
		t.Errorf("the settings say %v, want the zoom to stay out of them", a.settings.FontSize)
	}

	a.ResetZoom()
	if got := a.tabs[0].st.Font.Size; got != store.Default().FontSize {
		t.Errorf("actual size is %v, want the settings' %v", got, store.Default().FontSize)
	}

	for range 100 {
		a.ZoomOut()
	}
	// The smallest size the window shows is the end of the zoom, and the bar
	// says the percent that goes with it rather than one the text has not.
	if got := a.tabs[0].st.Font.Size; got != store.MinFontSize {
		t.Errorf("zooming out stops at %v, got %v", float32(store.MinFontSize), got)
	}
	if got, want := a.tabs[0].zoomOf(), clampZoom(0, a.settings.FontSize); got != want {
		t.Errorf("the bar says %d%%, want the %d%% of the smallest size", got, want)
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
