package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/draft"
	"sumi/internal/store"
	"sumi/internal/sys"
)

// draftFile is the path of the copy of id, whether it is there or not.
func draftFile(t *testing.T, id string) string {
	t.Helper()
	dir, err := sys.DraftsDir()
	if err != nil {
		t.Fatalf("DraftsDir: %v", err)
	}
	return filepath.Join(dir, id)
}

// writeTop puts a file of a few lines in a folder of the test.
func writeTop(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

// aChangedTab is an app of one named file with text typed over it: what a copy
// is made of.
func aChangedTab(t *testing.T, dir string) (*App, *tab) {
	t.Helper()
	path := writeTop(t, dir, "notes.txt", "alpha\nbeta\n")
	a := &App{settings: store.Default()}
	a.open(path)
	tb := a.tabs[0]
	tb.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "mine\n"})
	return a, tb
}

// TestTheCopyIsTheBytesOfASave: a copy holds what Ctrl+S would have written, in
// the encoding and the ending of the tab, so that reading it back needs no
// conversion and no person needs a tool to look at it.
func TestTheCopyIsTheBytesOfASave(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())
	tb.enc = codec.UTF8BOM
	tb.ending = "\r\n"

	a.writeDraft(tb)

	if tb.draftID == "" {
		t.Fatal("the tab names no copy after one was written")
	}
	data, err := os.ReadFile(draftFile(t, tb.draftID))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	want := "\ufeffmine\r\nalpha\r\nbeta\r\n"
	if got := string(data); got != want {
		t.Errorf("the copy holds %q, want %q", got, want)
	}
	entry, ok := a.drafts.Find(tb.draftID)
	if !ok {
		t.Fatalf("the index holds %v, want the copy of the tab", a.drafts.Entries)
	}
	if entry.Encoding != string(codec.UTF8BOM) || entry.Ending != "\r\n" {
		t.Errorf("the entry reads %+v, want the encoding and ending of the tab", entry)
	}
	if entry.Path != tb.path {
		t.Errorf("the entry names %q, want %q", entry.Path, tb.path)
	}
}

// TestTheTextThatHoldsStillIsCopied: the tracker waits for the text to stop
// changing before it copies, and copies once the second has gone.
func TestTheTextThatHoldsStillIsCopied(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())

	a.trackDrafts()
	if tb.draftID != "" {
		t.Fatal("a copy was written the moment the text changed")
	}

	// A second later, with no other change: the text has held still.
	tb.draftIdleAt = tb.draftIdleAt.Add(-draftIdle)
	a.trackDrafts()
	if tb.draftID == "" {
		t.Fatal("the text held still for a second and no copy was written")
	}
	if tb.draftCopy != tb.buf.Version() {
		t.Error("the copy does not hold the text it was made of")
	}

	// A text that keeps changing is copied on its own account: the first
	// change of a run is old enough now.
	tb.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "again "})
	tb.draftSeen = 0
	tb.draftFirstAt = time.Now().Add(-draftMax)
	a.trackDrafts()
	if tb.draftCopy != tb.buf.Version() {
		t.Error("a text changing for longer than draftMax was not copied")
	}
}

// TestTheTextIsCopiedBeforeTheWindowDrawsAgain: a timer looks at the text
// between frames, so a text that stopped changing is copied in a window the
// user is not drawing.
func TestTheTextIsCopiedBeforeTheWindowDrawsAgain(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())

	if !a.draftsPending() {
		t.Fatal("a changed text is not waiting for a copy")
	}
	if a.draftsTimer != nil {
		t.Error("a timer is armed before the tracker looked at the text")
	}
	a.trackDrafts()
	if a.draftsTimer != nil {
		t.Error("a timer was armed in a window with none: the test has no event loop")
	}
	// The pending copy is what the timer is for: the tracker says so.
	if !a.draftsPending() {
		t.Error("the copy of a text that just changed is not pending any more")
	}
	if tb.draftID != "" {
		t.Error("the copy was written without the text holding still")
	}
}

// TestTheCopyComesBackAtTheNextStart: the unsaved text of a window that did not
// close comes back in the tab of its file, as changes, with the scheme the user
// picked and a word about it in the bar.
func TestTheCopyComesBackAtTheNextStart(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := writeTop(t, dir, "main.go", "package main\n")

	a := &App{settings: store.Default()}
	a.open(path)
	a.SetLanguage("Go")
	tb := a.tabs[0]
	tb.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "// typed but not saved\n"})
	a.writeDraft(tb)

	// The next start: the file opens from the disk, then the copy goes in.
	b := &App{settings: store.Default()}
	b.loadDrafts()
	b.open(path)
	if got := b.restoreDrafts(); got != 1 {
		t.Fatalf("the window put back %d changes, want 1", got)
	}
	if len(b.tabs) != 1 {
		t.Fatalf("the window holds %d tabs, want the one tab of the file", len(b.tabs))
	}
	tab := b.tabs[0]
	if got, want := tab.buf.String(), "// typed but not saved\npackage main\n"; got != want {
		t.Errorf("the tab holds %q, want the text that was not saved %q", got, want)
	}
	if !tab.modified() {
		t.Error("the text that came back does not count as a change")
	}
	if !tab.langChosen || tab.lang != "Go" {
		t.Errorf("the tab reads %q (chosen %v), want the scheme the user picked", tab.lang, tab.langChosen)
	}
	if b.message == "" {
		t.Error("the bar says nothing about the changes that came back")
	}
}

// TestACopyOfATabThatWasNeverSavedOpensOne: a text that never had a file comes
// back as an untitled tab, taking the empty tab a fresh window starts with.
func TestACopyOfATabThatWasNeverSavedOpensOne(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	a.NewFile()
	tb := a.tabs[0]
	tb.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "a draft of an email\n"})
	a.writeDraft(tb)

	b := &App{settings: store.Default()}
	b.loadDrafts()
	b.NewFile()
	if got := b.restoreDrafts(); got != 1 {
		t.Fatalf("the window put back %d changes, want 1", got)
	}
	if len(b.tabs) != 1 {
		t.Fatalf("the window holds %d tabs, want the one empty tab taking the text", len(b.tabs))
	}
	if got, want := b.tabs[0].buf.String(), "a draft of an email\n"; got != want {
		t.Errorf("the tab holds %q, want %q", got, want)
	}
	if b.tabs[0].path != "" {
		t.Errorf("the tab names the file %q, want none", b.tabs[0].path)
	}
}

// TestSavingDropsTheCopy: the text is on the disk, so there is nothing left for
// a copy to keep.
func TestSavingDropsTheCopy(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())
	a.writeDraft(tb)
	id := tb.draftID

	a.save(tb, tb.path)

	if tb.draftID != "" {
		t.Errorf("the tab still names the copy %q", tb.draftID)
	}
	if _, err := os.Stat(draftFile(t, id)); err == nil {
		t.Error("the copy of a saved text is still on the disk")
	}
	if _, ok := a.drafts.Find(id); ok {
		t.Error("the index still names the copy of a saved text")
	}
}

// TestClosingATabDropsItsCopy: a tab the user closed had its question about
// losing the changes answered, so nothing of it is kept.
func TestClosingATabDropsItsCopy(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())
	a.writeDraft(tb)
	id := tb.draftID
	a.dialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 0}, nil // close without saving
	}

	a.CloseTab(0)

	if len(a.tabs) != 0 {
		t.Fatalf("the window holds %d tabs, want none", len(a.tabs))
	}
	if _, err := os.Stat(draftFile(t, id)); err == nil {
		t.Error("the copy of a closed tab is still on the disk")
	}
}

// TestAReadAgainTextDropsItsCopy: the text of the file wins over the copy when
// the user asks for the file, so the copy goes with it.
func TestAReadAgainTextDropsItsCopy(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())
	a.writeDraft(tb)
	id := tb.draftID

	a.put(tb, codec.Decoded{Text: "the file\n", Encoding: codec.UTF8})

	if _, err := os.Stat(draftFile(t, id)); err == nil {
		t.Error("the copy of a text read again from the disk is still there")
	}
}

// TestOnlyEditableTextOfAReasonableSizeIsCopied: a read-only text and a text
// too large to copy are not copied, however changed they are.
func TestOnlyEditableTextOfAReasonableSizeIsCopied(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := writeTop(t, dir, "big.txt", "alpha\n")

	a := &App{settings: store.Default()}
	a.open(path)
	tb := a.tabs[0]
	tb.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "mine\n"})

	tb.st.ReadOnly = true
	if a.draftWanted(tb) {
		t.Error("a read-only text is copied")
	}
	tb.st.ReadOnly = false

	if a.draftWanted(tb) && tb.buf.Len() > draftLimit {
		t.Fatal("the test text is bigger than draftLimit already")
	}
	tb.buf.Reset(string(make([]byte, draftLimit+1)))
	tb.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "mine\n"})
	if a.draftWanted(tb) {
		t.Error("a text past draftLimit is copied")
	}
}

// TestQuittingDiscardsTheCopies: a window that closes with the changes
// discarded keeps nothing, since the user said so; a window that is killed
// never gets this far, and its copies come back.
func TestQuittingDiscardsTheCopies(t *testing.T) {
	noRealSettings(t)
	configHome(t)
	a, tb := aChangedTab(t, t.TempDir())
	a.writeDraft(tb)
	id := tb.draftID
	a.dialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 0}, nil // close without saving
	}

	a.onClose(&mygo.CloseEvent{})

	if _, err := os.Stat(draftFile(t, id)); err == nil {
		t.Error("the copy is still there after the window closed over it")
	}
}

// TestTheSettingOffClearsTheCopies: a window that does not keep unsaved text
// leaves none behind, on turning the setting over and on starting.
func TestTheSettingOffClearsTheCopies(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())
	a.writeDraft(tb)
	id := tb.draftID

	a.settings.KeepUnsaved = false
	a.keepUnsavedChanged()

	if _, err := os.Stat(draftFile(t, id)); err == nil {
		t.Error("the copy is still there after the setting was turned off")
	}
	if len(a.drafts.Entries) != 0 {
		t.Errorf("the index still holds %v", a.drafts.Entries)
	}
	if a.draftWanted(tb) {
		t.Error("a window that keeps no unsaved text still wants a copy")
	}
}

// TestACopyOfAFileThatIsGoneComesBackWithItsName: losing the file under the
// window is no reason to lose the text too: the tab keeps the name, so that a
// save writes the file again.
func TestACopyOfAFileThatIsGoneComesBackWithItsName(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	path := writeTop(t, dir, "gone.txt", "alpha\n")

	a := &App{settings: store.Default()}
	a.open(path)
	tb := a.tabs[0]
	tb.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "mine\n"})
	a.writeDraft(tb)
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	b := &App{settings: store.Default()}
	b.loadDrafts()
	if got := b.restoreDrafts(); got != 1 {
		t.Fatalf("the window put back %d changes, want 1", got)
	}
	tabs := b.tabs
	if len(tabs) != 1 || tabs[0].path != path {
		t.Fatalf("the window holds %+v, want one tab of %q", tabs, path)
	}
	if got, want := tabs[0].buf.String(), "mine\nalpha\n"; got != want {
		t.Errorf("the tab holds %q, want the text that was not saved %q", got, want)
	}
	if !tabs[0].modified() {
		t.Error("the text that came back does not count as a change")
	}
}

// TestDraftsOfAFileStayOneCopy: the copy of a file is one file however often it
// is written, and its entry is updated rather than repeated.
func TestDraftsOfAFileStayOneCopy(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())

	a.writeDraft(tb)
	first := tb.draftID
	tb.buf.Edit(editor.Edit{Start: 0, End: 0, Text: "more "})
	a.writeDraft(tb)

	if tb.draftID != first {
		t.Errorf("the copy of the file moved from %q to %q", first, tb.draftID)
	}
	if got := len(a.drafts.Entries); got != 1 {
		t.Errorf("the index holds %d entries, want the one copy", got)
	}
	if got := tb.draftID; got != draft.IDFor(tb.path) {
		t.Errorf("the copy is named %q, want the id of the file", got)
	}
}

func TestDraftIndexRetry(t *testing.T) {
	for _, action := range []string{"recover", "save", "close", "disable"} {
		t.Run(action, func(t *testing.T) {
			noRealSettings(t)
			a := &App{settings: store.Default()}
			a.NewFile()
			tb := a.current()
			tb.buf.Set("mine")
			p := draftFile(t, draftIndexName)
			if err := os.Mkdir(p, 0700); err != nil {
				t.Fatal(err)
			}
			a.trackDrafts()
			tb.draftIdleAt = time.Now().Add(-draftIdle)
			a.trackDrafts()
			id := tb.draftID
			if id == "" || !a.draftsPending() {
				t.Fatal("missing pending copy")
			}
			switch action {
			case "save":
				if !a.save(tb, filepath.Join(t.TempDir(), "file")) {
					t.Fatal("save failed")
				}
			case "close":
				a.dialog = func(mygo.MessageOptions) (mygo.MessageResult, error) { return mygo.MessageResult{Button: 0}, nil }
				a.CloseTab(0)
			case "disable":
				a.settings.KeepUnsaved = false
				a.keepUnsavedChanged()
			}
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			a.trackDrafts()
			if _, err := os.Stat(p); !os.IsNotExist(err) {
				t.Fatal("retried immediately")
			}
			if !a.draftIndexRetry.IsZero() {
				a.draftIndexRetry = time.Now().Add(-draftIdle)
			}
			a.trackDrafts()
			b := &App{settings: store.Default()}
			b.loadDrafts()
			b.NewFile()
			n := b.restoreDrafts()
			if action == "recover" {
				if n != 1 || b.current().buf.String() != "mine" || b.current().draftID != id || a.draftsPending() {
					t.Fatal("copy not recovered")
				}
			} else if n != 0 || len(a.drafts.Entries) != 0 {
				t.Fatal("discarded copy returned")
			}
		})
	}
}

// Force a single copy without waiting for the idle timer.
func (a *App) writeDraft(t *tab) {
	if a.writeDraftBody(t) {
		a.commitDraftIndex()
	}
}
