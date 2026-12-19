package app

import (
	"path/filepath"
	"testing"

	"sumi/internal/codec"
	"sumi/internal/i18n"
)

func TestNewFilePreferences(t *testing.T) {
	a := testApp(t)
	old := a.place("old.txt", codec.Decoded{Text: "existing\n", Encoding: codec.UTF8})
	defer old.cancelCount()
	a.Do("settingDefaultEncoding")
	if a.encodingDialog == nil || !a.encodingDialog.ForNewFiles {
		t.Fatal("no encoding picker")
	}
	d := toolDriver(t, a, a.encodingPage, 340, 440)
	if err := d.Type("936"); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	clickButton(t, d, i18n.T("ok"))
	if a.encodingDialog != nil || a.settings.DefaultEncoding != string(codec.GBK) {
		t.Fatalf("picked %q: %s", a.settings.DefaultEncoding, a.message)
	}
	for _, key := range []string{"defaultEndingCRLF", "settingHardTabs", "settingDetectIndent", "settingTrimTrailing", "settingFinalNewline"} {
		a.Do(key)
		if !a.checked(key) {
			t.Fatalf("not checked %s: %s", key, a.message)
		}
	}
	if old.enc != codec.UTF8 || old.ending != "\n" || old.modified() {
		t.Fatal("new file settings changed existing file")
	}
	b := newApp()
	b.settingsFile = a.settingsFile
	if err := b.readPreferences(); err != nil {
		t.Fatal(err)
	}
	b.NewFile()
	fresh := b.current()
	defer fresh.cancelCount()
	if fresh.enc != codec.GBK || fresh.ending != "\r\n" || fresh.modified() || !b.settings.HardTabs || !b.settings.DetectIndent || !b.settings.InsertFinalNewline || !b.settings.TrimTrailingWhitespace {
		t.Fatalf("preferences lost: %+v", b.settings)
	}
	fresh.doc.Insert("中文  ")
	path := filepath.Join(t.TempDir(), "out.txt")
	want, _ := codec.Encode("中文\r\n", codec.GBK)
	if !b.writeTab(fresh, path) || configBytes(t, path) != string(want) {
		t.Fatal("wrong bytes", b.message)
	}
	b.Do("defaultEndingLF")
	b.NewFile()
	defer b.current().cancelCount()
	if b.current().ending != "\n" || fresh.ending != "\r\n" {
		t.Fatal("line ending default affected previous tab")
	}
}

func TestManualReadOnly(t *testing.T) {
	a := testApp(t)
	path := filepath.Join(t.TempDir(), "locked.txt")
	putConfig(t, path, "before")
	a.open(path)
	tab := a.current()
	defer tab.cancelCount()
	s := openResizeSession(t, a, 1)
	if err := s.Type("a"); err != nil {
		t.Fatal(err)
	}
	a.Do("toggleReadOnly")
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	if !a.checked("toggleReadOnly") || !a.draftWanted(tab) || !tab.view.Snapshot.ReadOnly {
		t.Fatal("manual lock lost draft or status")
	}
	for _, id := range []string{"undo", "paste", "upperCase", "lineEndingCrLf", "toggleComment", "encoding"} {
		if a.enabled(id) {
			t.Fatal(id)
		}
		a.Do(id)
	}
	for _, key := range []string{"Enter", "Backspace", "Tab", "Alt+Shift+Down"} {
		_ = s.Keys(key)
	}
	_ = s.Type("blocked")
	a.autoSave()
	if got := tab.doc.String(); got != "abefore" || configBytes(t, path) != "before" {
		t.Fatalf("mutated %q", got)
	}
	a.Do("selectAll")
	if selectedText(tab.doc, tab.doc.Selection()) != "abefore" {
		t.Fatal("selection blocked")
	}
	a.Do("toggleReadOnly")
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	if err := s.Type("after"); err != nil || tab.doc.String() != "after" {
		t.Fatalf("unlock %v %q", err, tab.doc.String())
	}
	tab.readOnly = true
	a.Do("toggleReadOnly")
	if a.enabled("toggleReadOnly") || !tab.isReadOnly() || tab.locked {
		t.Fatal("forced read-only was overridden")
	}
}

func TestTabKeyIndentPreference(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	defer a.current().cancelCount()
	s := openResizeSession(t, a, 1)
	for _, want := range []string{"    ", "\t"} {
		if err := s.Keys("Tab"); err != nil {
			t.Fatal(err)
		}
		if got := a.current().doc.String(); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
		a.Do("undo")
		a.Do("settingHardTabs")
		if err := s.Frame(); err != nil {
			t.Fatal(err)
		}
	}
}
