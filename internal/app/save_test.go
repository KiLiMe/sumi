package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/store"
)

// TestTheFileIsBackedUpBeforeASave: with the setting on, a save keeps the file
// it is about to write as <path>.bak — one copy, of the version before the
// save.
func TestTheFileIsBackedUpBeforeASave(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := writeTop(t, dir, "notes.txt", "before\n")

	a := &App{settings: store.Default()}
	a.settings.BackupOnSave = true
	a.open(path)
	replaceText(a.tabs[0], "after\n")
	a.SaveFile()

	if got, want := readFile(t, path), "after\n"; got != want {
		t.Errorf("the file holds %q, want %q", got, want)
	}
	if got, want := readFile(t, path+backupSuffix), "before\n"; got != want {
		t.Errorf("the backup holds %q, want the text before the save %q", got, want)
	}

	// A second save keeps the version before it, not the first one.
	replaceText(a.tabs[0], "again\n")
	a.SaveFile()
	if got, want := readFile(t, path+backupSuffix), "after\n"; got != want {
		t.Errorf("the backup holds %q, want the text before the second save %q", got, want)
	}
}

// TestNoBackupWhenTheSettingIsOff: the default leaves the folder as it was.
func TestNoBackupWhenTheSettingIsOff(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := writeTop(t, dir, "notes.txt", "before\n")

	a := &App{settings: store.Default()}
	a.open(path)
	replaceText(a.tabs[0], "after\n")
	a.SaveFile()

	if _, err := os.Stat(path + backupSuffix); err == nil {
		t.Error("a backup was written with the setting off")
	}
	if got, want := readFile(t, path), "after\n"; got != want {
		t.Errorf("the file holds %q, want %q", got, want)
	}
}

// TestANewFileHasNothingToBackUp: the first save of a file writes it, and there
// is no older version to keep.
func TestANewFileHasNothingToBackUp(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "new.txt")

	a := &App{settings: store.Default()}
	a.settings.BackupOnSave = true
	a.place(path, codec.Decoded{Text: "new\n", Encoding: codec.UTF8})
	a.SaveFile()

	if got, want := readFile(t, path), "new\n"; got != want {
		t.Errorf("the file holds %q, want %q", got, want)
	}
	if _, err := os.Stat(path + backupSuffix); err == nil {
		t.Error("a backup was written for a file that had none")
	}
}

// TestAutoSaveWritesTheTextsThatHaveChanges: the periodic save writes every
// text with changes to its own file, and says nothing.
func TestAutoSaveWritesTheTextsThatHaveChanges(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	first := writeTop(t, dir, "one.txt", "one\n")
	second := writeTop(t, dir, "two.txt", "two\n")

	a := &App{settings: store.Default()}
	a.open(first)
	a.open(second)
	replaceText(a.tabs[0], "one, edited\n")

	a.autoSave()

	if got, want := readFile(t, first), "one, edited\n"; got != want {
		t.Errorf("the edited file holds %q, want %q", got, want)
	}
	if a.tabs[0].modified() {
		t.Error("the tab still has changes after the file was written")
	}
	if got, want := readFile(t, second), "two\n"; got != want {
		t.Errorf("the untouched file holds %q, want %q", got, want)
	}
	if a.message != "" {
		t.Errorf("the bar says %q, want nothing from a save nobody asked for", a.message)
	}
}

// TestAutoSaveLeavesAFileAnotherProgramChanged: a save nobody asked for must
// not write over another program's text, and the question a save would ask has
// no place in a timer.
func TestAutoSaveLeavesAFileAnotherProgramChanged(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := writeTop(t, dir, "notes.txt", "mine\n")

	a := &App{settings: store.Default()}
	a.open(path)
	replaceText(a.tabs[0], "mine, edited\n")
	// Another program writes the file while the window has the text.
	if err := os.WriteFile(path, []byte("theirs\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a.autoSave()

	if got, want := readFile(t, path), "theirs\n"; got != want {
		t.Errorf("the file holds %q, want the other program's text %q", got, want)
	}
	if !a.tabs[0].modified() {
		t.Error("the tab is marked saved over a file that was not written")
	}
}

// TestAutoSaveDoesNotWriteBackAFileThatIsGone: a timer that writes files must
// not put one back that the user deleted.
func TestAutoSaveDoesNotWriteBackAFileThatIsGone(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := writeTop(t, dir, "notes.txt", "mine\n")

	a := &App{settings: store.Default()}
	a.open(path)
	replaceText(a.tabs[0], "mine, edited\n")
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	a.autoSave()

	if _, err := os.Stat(path); err == nil {
		t.Error("the periodic save wrote back a file that was removed")
	}
	if !a.tabs[0].modified() {
		t.Error("the tab is marked saved over a file that was not written")
	}
}

// TestAutoSaveSkipsATextWithNoFile: an untitled tab is the user's to name, and
// a timer cannot answer the question a save would ask.
func TestAutoSaveSkipsATextWithNoFile(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	a.NewFile()
	replaceText(a.tabs[0], "an untitled text\n")

	a.autoSave()

	if !a.tabs[0].modified() {
		t.Error("an untitled text was marked saved")
	}
	if len(a.tabs) != 1 {
		t.Errorf("the window holds %d tabs, want the one", len(a.tabs))
	}
}

// replaceText puts text in the tab in place of what it holds, as typing over a
// selection does.
func replaceText(t *tab, text string) {
	t.buf.Edit(editor.Edit{Start: 0, End: t.buf.Len(), Text: text})
}

// readFile is what a file holds, for the tests that check what a save wrote.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	return string(data)
}
