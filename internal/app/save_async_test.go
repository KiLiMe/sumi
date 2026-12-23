package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	vapp "github.com/vivaui/viva/app"

	"sumi/internal/codec"
)

func TestPrepareLoaded(t *testing.T) {
	doc := codec.Decoded{Text: "a\r\n" + strings.Repeat("x", readOnlyLineLimit) + "\n"}
	loaded := prepareLoaded(&doc)
	if loaded.ending != "\r\n" || loaded.longest != readOnlyLineLimit {
		t.Fatalf("loaded = ending %q, longest %d", loaded.ending, loaded.longest)
	}
	if strings.ContainsRune(loaded.value, '\r') || doc.Text != loaded.value {
		t.Fatal("prepared text was not normalized in place")
	}
}

func TestLargeSaveRunsInBackground(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.txt")
	a := testApp(t)
	a.settings.BackupOnSave = false
	big := strings.Repeat("0123456789abcdef\n", (saveAsyncBytes/17)+1)
	tab := a.place(path, codec.Decoded{Text: big, Encoding: codec.UTF8})
	defer tab.cancelCount()
	tab.ending = "\r\n"
	tab.doc.Insert("head ")
	want := strings.ReplaceAll(tab.doc.String(), "\n", "\r\n")
	a.SaveFile()
	if tab.saveJob == nil {
		t.Fatal("large save ran synchronously")
	}
	deadline := time.Now().Add(10 * time.Second)
	for tab.saveJob != nil {
		a.pollSaves()
		if time.Now().After(deadline) {
			t.Fatal("large save did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
	disk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(disk) != want {
		t.Fatalf("saved %d bytes, want %d", len(disk), len(want))
	}
	if tab.modified() {
		t.Fatal("tab still modified after background save")
	}
}

func TestLargeSaveAsRunsInBackground(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "renamed.txt")
	a := testApp(t)
	a.settings.BackupOnSave = false
	big := strings.Repeat("abcdefghijklmnop\n", (saveAsyncBytes/17)+1)
	tab := a.place("", codec.Decoded{Text: big})
	defer tab.cancelCount()
	tab.doc.Insert("x")
	oldDialog := saveFileDialog
	t.Cleanup(func() { saveFileDialog = oldDialog })
	saveFileDialog = func(vapp.SaveFileOptions) (string, error) { return path, nil }
	a.SaveFileAs()
	if tab.saveJob == nil {
		t.Fatal("large Save As ran synchronously")
	}
	deadline := time.Now().Add(10 * time.Second)
	for tab.saveJob != nil {
		a.pollSaves()
		if time.Now().After(deadline) {
			t.Fatal("large Save As did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if tab.path != path || tab.title != "renamed.txt" {
		t.Fatalf("save as path %q title %q", tab.path, tab.title)
	}
	disk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(disk) != tab.doc.String() || tab.modified() {
		t.Fatalf("saved %d bytes, doc %d, modified %v", len(disk), len(tab.doc.String()), tab.modified())
	}
}

func TestLargeSaveKeepsEditsMadeWhileWriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.txt")
	a := testApp(t)
	a.settings.BackupOnSave = false
	big := strings.Repeat("0123456789abcdef\n", (saveAsyncBytes/17)+1)
	tab := a.place(path, codec.Decoded{Text: big, Encoding: codec.UTF8})
	defer tab.cancelCount()
	tab.doc.Insert("first ")
	want := tab.doc.String()
	a.SaveFile()
	if tab.saveJob == nil {
		t.Fatal("large save ran synchronously")
	}
	tab.doc.Insert("second ")
	deadline := time.Now().Add(10 * time.Second)
	for tab.saveJob != nil {
		a.pollSaves()
		if time.Now().After(deadline) {
			t.Fatal("large save did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
	disk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(disk) != want {
		t.Fatal("disk does not hold the snapshot taken when saving started")
	}
	if !tab.modified() {
		t.Fatal("edit made during save was marked clean")
	}
}

func TestCloseAfterLargeSaveKeepsEditsMadeWhileWriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.txt")
	a := testApp(t)
	a.settings.BackupOnSave = false
	big := strings.Repeat("0123456789abcdef\n", (saveAsyncBytes/17)+1)
	tab := a.place(path, codec.Decoded{Text: big, Encoding: codec.UTF8})
	defer tab.cancelCount()
	tab.doc.Insert("first ")
	a.CloseTab(0)
	if !a.dialog.active {
		t.Fatal("close dialog missing")
	}
	a.answerDialog(2) // Save
	if tab.saveJob == nil {
		t.Fatal("large save ran synchronously")
	}
	tab.doc.Insert("second ")
	deadline := time.Now().Add(10 * time.Second)
	for tab.saveJob != nil {
		a.pollSaves()
		if time.Now().After(deadline) {
			t.Fatal("large save did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !a.isOpen(tab) {
		t.Fatal("tab closed with an edit made during the save")
	}
	if !strings.Contains(tab.doc.String(), "second ") || !tab.modified() {
		t.Fatal("edit made during save was not kept")
	}
}

func TestSaveTabsDoesNotApproveCloseAfterEditDuringSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.txt")
	a := testApp(t)
	a.settings.BackupOnSave = false
	big := strings.Repeat("0123456789abcdef\n", (saveAsyncBytes/17)+1)
	tb := a.place(path, codec.Decoded{Text: big, Encoding: codec.UTF8})
	defer tb.cancelCount()
	tb.doc.Insert("first ")
	approved := false
	a.saveTabs([]*tab{tb}, func() { approved = true })
	if tb.saveJob == nil {
		t.Fatal("large save ran synchronously")
	}
	tb.doc.Insert("second ")
	deadline := time.Now().Add(10 * time.Second)
	for tb.saveJob != nil {
		a.pollSaves()
		if time.Now().After(deadline) {
			t.Fatal("large save did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if approved {
		t.Fatal("save completion approved closing after a new edit")
	}
	if !a.isOpen(tb) || !tb.modified() {
		t.Fatal("tab edit was lost")
	}
}
