package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"sumi/internal/codec"
	uiw "sumi/internal/ui"
)

func TestCancelExternalReloadKeepsConflict(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "file.txt")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("base")
	a := newApp()
	a.open(path)
	tab := a.current()
	tab.buf.Set("mine")
	write("other application's edits")
	calls := 0
	a.dialog = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		calls++
		if calls == 1 && (o.CancelButton != o.DefaultButton || o.CancelButton == o.DestructiveButtons[0]) {
			t.Fatalf("unsafe cancel: %+v", o)
		}
		return mygo.MessageResult{Button: o.CancelButton}, nil
	}
	a.CheckDisk()
	a.CheckDisk()
	a.autoSave()
	if calls != 1 || tab.buf.String() != "mine" || !a.fileMoved(tab) {
		t.Fatalf("lost conflict, prompts=%d", calls)
	}
	a.SaveFile()
	if got, err := os.ReadFile(path); err != nil || string(got) != "other application's edits" || calls != 2 {
		t.Fatalf("disk %q, prompts=%d, err=%v", got, calls, err)
	}
}

func TestLoadingTabCannotWrite(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "queued.txt")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	a := newApp()
	a.reading = true
	a.openLater(path)
	tab := a.current()
	if !tab.st.ReadOnly {
		t.Fatal("placeholder editable")
	}
	for _, id := range []string{"saveFile", "saveFileAs", "replace", "encoding", "lineEndingCrLf", "reloadFile"} {
		if a.enabled(id) {
			t.Errorf("enabled %s", id)
		}
	}
	a.SaveFile()
	a.SaveFileAs()
	a.SetEncoding(codec.UTF16LE)
	if got, err := os.ReadFile(path); err != nil || string(got) != "original" || tab.modified() {
		t.Fatalf("disk %q, err=%v", got, err)
	}
	a.pending = nil
	a.fill(tab, tab.buf.Version(), codec.Decoded{Text: "original", Encoding: codec.UTF8}, nil)
	if tab.st.ReadOnly || !a.enabled("saveFile") {
		t.Fatal("loaded file is still blocked")
	}
}

func TestClosingBackgroundTabAndCancellingBatch(t *testing.T) {
	a := tabsOf("a", "b", "c")
	front := a.current()
	a.CloseTab(0)
	if a.current() != front {
		t.Fatal("closing a background tab switched documents")
	}
	for _, tab := range a.tabs {
		tab.buf.Set("dirty")
		tab.draftID = tab.title
	}
	n := 0
	a.dialog = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		n++
		return mygo.MessageResult{Button: n - 1}, nil
	}
	a.CloseAllTabs()
	if n != 2 || len(a.tabs) != 2 || front.draftID != "b" {
		t.Fatal("cancel discarded part of the batch")
	}
}

func TestSaveOnCloseTargetsBackgroundTab(t *testing.T) {
	noRealSettings(t)
	a := tabsOf("a", "b", "c")
	front := a.current()
	tab := a.tabs[0]
	tab.path = filepath.Join(t.TempDir(), "a")
	tab.buf.Set("edited")
	a.dialog = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		if len(o.Buttons) != 3 || o.DefaultButton != 2 || o.CancelButton != 1 {
			t.Fatalf("unexpected close choices %+v", o)
		}
		return mygo.MessageResult{Button: o.DefaultButton}, nil
	}
	a.CloseTab(0)
	if got, err := os.ReadFile(tab.path); err != nil || string(got) != "edited" || a.current() != front || len(a.tabs) != 2 {
		t.Fatalf("saved %q, err=%v", got, err)
	}
	front.path = filepath.Join(t.TempDir(), "missing", "b")
	front.buf.Set("edited")
	a.CloseTab(0)
	if a.current() != front || !front.modified() {
		t.Fatal("failed save closed the document")
	}
}

func TestDuplicateTabLabels(t *testing.T) {
	a := tabsOf("main.go", "main.go", "note")
	a.tabs[0].path = filepath.Join("one", "src", "main.go")
	a.tabs[1].path = filepath.Join("two", "src", "main.go")
	rows := a.state().Tabs
	if rows[0].Title == rows[1].Title || rows[2].Title != "note" {
		t.Fatal(rows)
	}
}

func TestPaletteBlocksBackgroundActions(t *testing.T) {
	a := tabsOf("a", "b")
	a.Do("commandPalette")
	a.Do("closeTab")
	if len(a.tabs) != 2 || a.menu().ItemByID("closeTab").IsEnabled() {
		t.Fatal("palette allowed a background close")
	}
	a.Do("commandPalette")
	if !a.enabled("closeTab") {
		t.Fatal("palette left actions disabled")
	}
}

func TestRepeatedNewTabClicks(t *testing.T) {
	a := tabsOf("first")
	tt := ui.NewTester(uiw.View(a.state, a), 520, 320)
	tt.Frame()
	tt.ClickAt(24, 20) // The toolbar opens the second tab.
	tt.Frame()
	if len(a.tabs) != 2 || a.active != 1 {
		t.Fatal("toolbar did not open the second tab")
	}
	for i := 2; i <= 30; i++ {
		// The plus button stays at the right edge as the strip starts scrolling.
		tt.ClickAt(498, 60)
		tt.Frame()
		if len(a.tabs) != i+1 || a.active != i {
			t.Fatalf("click %d: %d tabs, active %d", i, len(a.tabs), a.active)
		}
	}
}
