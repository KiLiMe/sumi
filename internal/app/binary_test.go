package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sumi/internal/codec"
	"sumi/internal/session"
)

func binaryFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "large.AppImage")
	if err := os.WriteFile(path, []byte("\x7fELF\x02\x01\x01\x00AI\x02"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 53<<20); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBinaryStartup(t *testing.T) {
	a := testApp(t)
	file := binaryFixture(t)
	if err := a.writeSession(lastSessionFile(), []session.File{{Path: file, Encoding: "UTF-8", Caret: 5425}}, 0); err != nil {
		t.Fatal(err)
	}
	if a.restoreLastSession() || a.dialog.active || a.reading || len(a.tabs) != 0 {
		t.Fatal("binary reopened on startup")
	}
	other := filepath.Join(t.TempDir(), "ok.txt")
	if err := os.WriteFile(other, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.writeSession(lastSessionFile(), []session.File{{Path: other}, {Path: file, Encoding: string(codec.UTF16LERaw)}}, 1); err != nil {
		t.Fatal(err)
	}
	if !a.restoreLastSession() || a.dialog.active || a.reading || len(a.tabs) != 1 || a.current().path != other {
		t.Fatal("mixed session")
	}
}

func TestBinaryPreview(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	d := openTest(t, a)
	path := binaryFixture(t)
	a.open(path)
	d.Paint()
	if !a.dialog.active || a.reading || a.current().path != "" {
		t.Fatal("large binary bypassed prompt")
	}
	a.answerDialog(0)
	d.Paint()
	tab := a.current()
	body := tab.doc.String()
	if !tab.preview || !tab.readOnly || !strings.Contains(body, "7f 45 4c 46") || strings.ContainsRune(body, 0) || len(body) > 64<<10 {
		t.Fatal("unsafe preview")
	}
	if a.enabled("saveFile") || a.enabled("saveFileAs") || a.writeTab(tab, path) {
		t.Fatal("preview could overwrite file")
	}
	if files, _ := a.sessionFiles(); len(files) != 0 {
		t.Fatal("preview was persisted")
	}
	if a.reload(tab) || tab.doc.String() != body || a.reading {
		t.Fatal("unsafe reload")
	}
}

func TestBinaryReloadKeepsBuffer(t *testing.T) {
	a, _, path := openText(t, "original")
	tab := a.current()
	tab.doc.Insert("local")
	value := tab.doc.String()
	if err := os.WriteFile(path, []byte(strings.Repeat("a", codec.SniffBytes+1)+"\x00"), 0600); err != nil {
		t.Fatal(err)
	}
	if a.reload(tab) || tab.doc.String() != value || !tab.modified() {
		t.Fatal("reload discarded edits")
	}
}

func TestReopenUTF16Preview(t *testing.T) {
	a, _, _ := openText(t, "a\x00b\x00")
	a.answerDialog(0)
	tab := a.current()
	if !tab.preview {
		t.Fatal("expected preview")
	}
	if !a.reloadAs(tab, codec.UTF16LERaw, true) || tab.doc.String() != "ab" || tab.preview || tab.readOnly {
		t.Fatal("cannot reopen UTF-16")
	}
}
