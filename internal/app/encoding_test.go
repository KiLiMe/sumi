package app

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/store"
)

// TestOpenAndSaveKeepTheEncoding: a file written in GB18030, UTF-16 or with
// a UTF-8 mark comes back byte for byte, and the bar names what it is. A
// save that turned the file into UTF-8 would be a change the user never
// asked for.
func TestOpenAndSaveKeepTheEncoding(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		enc  codec.Encoding
	}{
		{"gb18030.txt", codec.GB18030},
		{"utf16le.txt", codec.UTF16LE},
		{"utf8bom.txt", codec.UTF8BOM},
		{"utf8.txt", codec.UTF8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const text = "中文\n"
			path := filepath.Join(dir, tc.name)
			original, err := codec.Encode(text, tc.enc)
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if err := os.WriteFile(path, original, 0o644); err != nil {
				t.Fatal(err)
			}

			a := &App{settings: store.Default()}
			a.open(path)
			tab := a.current()
			if tab == nil {
				t.Fatal("open left no tab in front")
			}
			if tab.enc != tc.enc {
				t.Errorf("the tab reads %s, want %s", tab.enc, tc.enc)
			}
			if got := a.state().Tabs[0].Encoding; got != string(tc.enc) {
				t.Errorf("the bar says %q, want %q", got, string(tc.enc))
			}
			if tab.buf.String() != text {
				t.Fatalf("the tab reads %q, want %q", tab.buf.String(), text)
			}

			tab.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "x"})
			if !a.save(tab, path) {
				t.Fatal("save failed")
			}
			written, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want, err := codec.Encode("x"+text, tc.enc)
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if !bytes.Equal(written, want) {
				t.Errorf("the file is now % x, want % x", written, want)
			}
		})
	}
}

// TestSaveOfAReadOnlyFileFails: Windows will not replace a read-only file,
// so the window says so instead of pretending the text went to disk. A save
// on the other systems writes a new file and renames it over the old one,
// which replaces a read-only file as any rename does, so the test speaks
// only where the behaviour it guards exists.
func TestSaveOfAReadOnlyFileFails(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("replacing a read-only file is refused on Windows only")
	}
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "readonly.txt")
	if err := os.WriteFile(path, []byte("text"), 0o444); err != nil {
		t.Fatal(err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	if a.save(a.current(), path) {
		t.Fatal("save of a read-only file reported success")
	}
	if a.message == "" {
		t.Error("the window said nothing about the failed save")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "text" {
		t.Errorf("the file is now %q, %v; want it untouched", got, err)
	}
}

// TestSaveIntoAReadOnlyFolderFails: a save that cannot write says so and
// leaves the window's tab changed, so the text is still the user's to keep.
func TestSaveIntoAReadOnlyFolderFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("folder permissions do not keep a file from being written on Windows")
	}
	noRealSettings(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	a.current().buf.Edit(editor.Edit{Start: 0, End: 0, Text: "new "})
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o755) })

	if a.save(a.current(), path) {
		t.Fatal("save into a read-only folder reported success")
	}
	if a.message == "" {
		t.Error("the window said nothing about the failed save")
	}
	if !a.current().modified() {
		t.Error("a failed save leaves the text unsaved, not saved")
	}
}

// TestEncodingMenuTicksTheTabsEncoding: the submenu is a radio group, and
// the tick follows the tab in front rather than a setting of the window.
func TestEncodingMenuTicksTheTabsEncoding(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	gb, err := codec.Encode("中文\n", codec.GB18030)
	if err != nil {
		t.Fatal(err)
	}
	gbPath := filepath.Join(dir, "gb.txt")
	if err := os.WriteFile(gbPath, gb, 0o644); err != nil {
		t.Fatal(err)
	}
	a := &App{settings: store.Default()}
	a.open(gbPath)

	if got := tickedEncoding(a.encodingMenu()); got != codec.GB18030 {
		t.Errorf("the menu ticks %q, want GB18030", got)
	}
	a.NewFile()
	if got := tickedEncoding(a.encodingMenu()); got != codec.UTF8 {
		t.Errorf("a new file ticks %q, want UTF-8", got)
	}
}

// TestSetEncodingWritesTheFileAnotherWay: changing the encoding leaves the
// text alone, marks the tab changed, and the next save writes the new bytes.
func TestSetEncodingWritesTheFileAnotherWay(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("中文\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &App{settings: store.Default()}
	a.open(path)
	tab := a.current()
	if tab.modified() {
		t.Fatal("a file just opened counts as changed")
	}

	a.SetEncoding(codec.UTF16LE)
	if !tab.modified() {
		t.Error("another encoding does not count as a change")
	}
	if got := tab.buf.String(); got != "中文\n" {
		t.Errorf("the text is now %q, want it unchanged", got)
	}
	if got := a.state().Tabs[0].Encoding; got != string(codec.UTF16LE) {
		t.Errorf("the bar says %q, want UTF-16 LE", got)
	}
	if !a.save(tab, path) {
		t.Fatal("save failed")
	}
	if tab.modified() {
		t.Error("the tab still counts as changed after a save")
	}
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := codec.Encode("中文\n", codec.UTF16LE)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(written, want) {
		t.Errorf("the file is now % x, want % x", written, want)
	}
}

// tickedEncoding is the encoding the submenu shows as chosen.
func tickedEncoding(m *mygo.MenuItem) codec.Encoding {
	for _, it := range m.Submenu {
		if it.Checked {
			return codec.Encoding(strings.TrimPrefix(it.ID, "encoding:"))
		}
	}
	return ""
}
