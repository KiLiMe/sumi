package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/store"
	"sumi/internal/sys"
)

// configHome puts the settings folder of the test in a folder of its own, so
// that the session the window keeps for itself is not the one of the machine
// running the test.
func configHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("APPDATA", dir)
	return dir
}

// TestLastSessionComesBackWithCarets: the tabs the window has when it closes
// come back at the next start, each with its caret where it was, and the tab
// that was in front in front again.
func TestLastSessionComesBackWithCarets(t *testing.T) {
	noRealSettings(t)
	configHome(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "one.txt")
	second := filepath.Join(dir, "two.txt")
	for _, p := range []string{first, second} {
		if err := os.WriteFile(p, []byte("first line\nsecond line\n"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	a := &App{settings: store.Default()}
	a.tabs = []*tab{
		a.newTab(first, "one.txt", codec.Decoded{Text: "first line\nsecond line\n"}),
		a.newTab(second, "two.txt", codec.Decoded{Text: "first line\nsecond line\n"}),
	}
	a.active = 1
	caret := len("first line\nsec")
	a.tabs[0].st.SetSelections(editor.Selection{Anchor: caret, Head: caret})
	a.saveLastSession()

	path := lastSessionFile()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the session was not written: %v", err)
	}

	b := &App{settings: store.Default()}
	if !b.restoreLastSession() {
		t.Fatal("the session of the last window did not come back")
	}
	if len(b.tabs) != 2 {
		t.Fatalf("the session opened %d tabs, want 2", len(b.tabs))
	}
	if b.tabs[0].path != first || b.tabs[1].path != second {
		t.Errorf("the tabs edit %q and %q, want %q and %q", b.tabs[0].path, b.tabs[1].path, first, second)
	}
	if b.active != 1 {
		t.Errorf("the tab in front is %d, want 1", b.active)
	}
	if got := b.tabs[0].st.Cursor(); got != caret {
		t.Errorf("the caret of the first tab is at %d, want %d", got, caret)
	}
}

// TestLastSessionIsRemovedWhenNoFileIsOpen: a window that closed with only
// an untitled tab leaves nothing to come back to, and the session kept
// before it would open tabs the user closed.
func TestLastSessionIsRemovedWhenNoFileIsOpen(t *testing.T) {
	noRealSettings(t)
	configHome(t)
	path := lastSessionFile()
	if err := os.WriteFile(path, []byte(`{"version": 2, "files": [{"path": "/gone"}]}`), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &App{settings: store.Default()}
	a.tabs = []*tab{a.newTab("", "untitled", codec.Decoded{})}
	a.saveLastSession()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the session of the last window is still there (%v)", err)
	}
	if b := (&App{settings: store.Default()}); b.restoreLastSession() {
		t.Error("a window with no session opened tabs")
	}
}

// TestNoLastSessionOnTheFirstStart: a start with no session kept says
// nothing, since a first start is not a fault.
func TestNoLastSessionOnTheFirstStart(t *testing.T) {
	noRealSettings(t)
	configHome(t)
	a := &App{settings: store.Default()}
	if a.restoreLastSession() {
		t.Error("a first start opened tabs")
	}
	if a.message != "" {
		t.Errorf("a first start says %q, want nothing", a.message)
	}
	if len(a.tabs) != 0 {
		t.Errorf("a first start opened %d tabs, want none", len(a.tabs))
	}
}

// TestResumeSessionOffKeepsNoSession: the setting turns the session the
// window keeps for itself off, and then the last start leaves nothing.
func TestResumeSessionOffKeepsNoSession(t *testing.T) {
	noRealSettings(t)
	configHome(t)
	settings := store.Default()
	settings.ResumeSession = false
	a := &App{settings: settings}
	a.tabs = []*tab{a.newTab("/notes/a.txt", "a.txt", codec.Decoded{Text: "a"})}
	a.saveLastSession()
	if _, err := os.Stat(lastSessionFile()); !os.IsNotExist(err) {
		t.Errorf("a session was written with resuming turned off (%v)", err)
	}
}

// TestTheSessionIsKeptBesideTheSettings: the session the window keeps for
// itself lives in the folder of the settings, under the name of a session
// file, so that the user can open it like any other.
func TestTheSessionIsKeptBesideTheSettings(t *testing.T) {
	noRealSettings(t)
	configHome(t)
	path := lastSessionFile()
	dir, err := sys.ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir: %v", err)
	}
	if want := filepath.Join(dir, "last."+sessionExt); path != want {
		t.Errorf("the session is kept at %q, want %q", path, want)
	}
	if !filepath.IsAbs(path) {
		t.Errorf("the session is kept at %q, which is not a full path", path)
	}
}
