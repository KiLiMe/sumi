package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
)

// TestStampFollowsTheFile: opening a file records what it looked like, and a
// write by another program moves the stamp away from the one the tab keeps,
// which is how the window knows to ask about it.
func TestStampFollowsTheFile(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	t0 := a.tabs[0]
	if !t0.stamp.Known() {
		t.Fatal("the tab of a file has no stamp")
	}

	// Another program writes the file, a moment later and with other text:
	// the size alone would already tell, but the time is what a save of the
	// same length is noticed by.
	later := time.Now().Add(2 * time.Second)
	if err := os.WriteFile(path, []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}
	st, err := sys.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if st == t0.stamp {
		t.Error("the tab's stamp did not move with the file another program wrote")
	}
}

// TestSavingRecordsTheNewStamp: the window does not take its own writing for
// another program's, so a tab that was just saved is not offered for
// reloading.
func TestSavingRecordsTheNewStamp(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	tab := a.tabs[0]
	tab.buf.Set("one\ntwo\n")
	if !a.save(tab, path) {
		t.Fatal("save failed")
	}
	st, err := sys.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if st != tab.stamp {
		t.Errorf("the stamp of the tab is %+v, the file's is %+v", tab.stamp, st)
	}
}

// TestCheckDiskOfAnUnchangedFileSaysNothing: the window that comes back to
// the front with nothing changed on the disk says nothing.
func TestCheckDiskOfAnUnchangedFileSaysNothing(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	a.message = ""
	a.CheckDisk()
	if a.message != "" {
		t.Errorf("the window says %q about a file nobody touched", a.message)
	}
}

// TestCheckDiskSaysWhenAFileIsGoneOnce: a file that went away is said to be
// gone, and said once rather than on every look.
func TestCheckDiskSaysWhenAFileIsGoneOnce(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "gone.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	a.message = ""
	a.CheckDisk()
	first := a.message
	if !strings.Contains(first, "gone.txt") {
		t.Fatalf("the window says %q, want it to name the file that is gone", first)
	}
	a.message = ""
	a.CheckDisk()
	if a.message != "" {
		t.Errorf("the window says %q about the same file twice", a.message)
	}
}

// TestReloadReadsTheFileAgain: reading the file again replaces the text, the
// encoding and the line ending with the file's, so what the window shows is
// what the disk holds.
func TestReloadReadsTheFileAgain(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	tab := a.tabs[0]
	tab.buf.Set("mine\n")
	if !tab.modified() {
		t.Fatal("the tab does not report the text typed into it")
	}

	if err := os.WriteFile(path, []byte("other\r\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if !a.reload(tab) {
		t.Fatal("reload failed")
	}
	if got := tab.buf.String(); got != "other\n" {
		t.Errorf("the text is %q, want the file's %q", got, "other\n")
	}
	if tab.modified() {
		t.Error("a tab that was just read again reports changes")
	}
	if tab.ending != "\r\n" {
		t.Errorf("the ending is %q, want the file's CRLF", tab.ending)
	}
}

// TestReloadFileReadsTheTabInFrontAgain: the action reads the file of the
// tab in front, so a file changed by another program can be taken as it is
// without waiting for the window to come back to the front.
func TestReloadFileReadsTheTabInFrontAgain(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	a.active = 0

	if err := os.WriteFile(path, []byte("two\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a.ReloadFile()
	if got := a.tabs[0].buf.String(); got != "two\n" {
		t.Errorf("the text is %q, want the file's %q", got, "two\n")
	}
	if want := i18n.F("reloaded", map[string]any{"path": path}); a.message != want {
		t.Errorf("the status bar says %q, want %q", a.message, want)
	}
}

// TestReloadFileSaysWhenTheTabHasNoFile: a tab that was never saved has
// nothing to read, and says so rather than doing nothing.
func TestReloadFileSaysWhenTheTabHasNoFile(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	a.tabs = []*tab{a.newTab("", "draft", codec.Decoded{Text: "draft\n"})}
	a.active = 0

	a.ReloadFile()
	if want := i18n.T("reloadNoFile"); a.message != want {
		t.Errorf("the status bar says %q, want %q", a.message, want)
	}
	if got := a.tabs[0].buf.String(); got != "draft\n" {
		t.Errorf("the text is %q, want the text of the tab", got)
	}
}
