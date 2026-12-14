package app

import (
	"os"
	"path/filepath"
	"sumi/internal/codec"
	"sumi/internal/store"
	"sumi/internal/sys"
	"testing"
)

func TestSaveThroughLink(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	target := writeTop(t, dir, "file", "old")
	if err := os.Chmod(target, 0600); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(sub, "link")
	if err := os.Symlink("../file", link); err != nil {
		t.Fatal(err)
	}
	a := &App{settings: store.Default()}
	a.open(link)
	tb := a.current()
	tb.buf.Set("new")
	a.SaveFile()
	if _, err := os.Readlink(link); err != nil || tb.path != link {
		t.Fatalf("link lost: %v, path %q", err, tb.path)
	}
	checkSavedFile(t, target, "new", 0600)
}
func TestSaveDanglingLink(t *testing.T) {
	p := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink("missing", p); err != nil {
		t.Fatal(err)
	}
	if sys.WriteText(p, "new", codec.UTF8) == nil {
		t.Fatal("saved through dangling link")
	}
	if _, err := os.Readlink(p); err != nil {
		t.Fatal(err)
	}
}
func checkSavedFile(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || string(b) != text {
		t.Fatalf("%s: %q %v", path, b, err)
	}
	s, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Mode().Perm() != mode {
		t.Errorf("%s mode %o want %o", path, s.Mode().Perm(), mode)
	}
}
func TestBackupPermissions(t *testing.T) {
	for _, tc := range []struct{ source, old, want os.FileMode }{{0600, 0, 0600}, {0600, 0644, 0600}, {0644, 0600, 0600}} {
		dir := t.TempDir()
		p := writeTop(t, dir, "file", "original")
		if err := os.Chmod(p, tc.source); err != nil {
			t.Fatal(err)
		}
		bak := p + ".bak"
		if tc.old != 0 {
			writeTop(t, dir, "file.bak", "older")
			if err := os.Chmod(bak, tc.old); err != nil {
				t.Fatal(err)
			}
		}
		if err := sys.CopyFile(p, bak); err != nil {
			t.Fatal(err)
		}
		checkSavedFile(t, bak, "original", tc.want)
		checkSavedFile(t, p, "original", tc.source)
	}
}
