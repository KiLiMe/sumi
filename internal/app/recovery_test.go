package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"

	"sumi/internal/codec"
	"sumi/internal/draft"
	"sumi/internal/i18n"
	"sumi/internal/session"
	"sumi/internal/store"
	"sumi/internal/sys"
)

func TestQuitSavesOnlyCheckedFiles(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		a.open(path)
		a.current().doc.Insert("new")
	}
	d := openTest(t, a)
	closed := false
	a.requestClose(func() { closed = true })
	d.Paint()
	d.Advance(time.Second)
	clickRole(t, d, "b.txt", gfx.RoleCheckbox)
	if a.dialog.choices[1].Save || !a.dialog.choices[0].Save {
		t.Fatal("wrong selection")
	}
	clickButton(t, d, i18n.T("saveSelected"))
	if !closed {
		t.Fatal("did not exit")
	}
	for i, want := range []string{"newold", "old"} {
		b, err := os.ReadFile(a.tabs[i].path)
		if err != nil || string(b) != want {
			t.Fatalf("tab %d: %s, %v", i, b, err)
		}
	}
}

func TestQuitCancelledPickerLeavesAllTabs(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.current().doc.Insert("draft")
	a.NewFile()
	a.current().doc.Insert("other")
	old := saveFileDialog
	defer func() { saveFileDialog = old }()
	saveFileDialog = func(vapp.SaveFileOptions) (string, error) { return "", vapp.ErrCanceled }
	a.requestClose(func() { t.Fatal("closed despite cancellation") })
	a.answerDialog(2)
	if len(a.tabs) != 2 || !a.tabs[0].modified() || !a.tabs[1].modified() {
		t.Fatal("lost edits")
	}
}

func TestKeepDraftsAcrossRestart(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.current().doc.Insert("中文\nline")
	a.current().ending = "\r\n"
	a.current().doc.SetSelection(text.Range{Start: 4, End: 1})
	a.NewFile()
	a.current().doc.Insert("another")
	a.FirstTab()
	d := openTest(t, a)
	closed := false
	a.requestClose(func() { closed = true })
	d.Paint()
	d.Advance(time.Second)
	clickButton(t, d, i18n.T("keepDraftsExit"))
	if !closed {
		t.Fatal("failed to keep")
	}
	b := newApp()
	b.NewFile()
	b.loadDrafts()
	if n := b.restoreDrafts(); n != 2 {
		t.Fatalf("restored %d", n)
	}
	doc := b.current().doc
	if doc.String() != "中文\nline" || doc.Caret() != 1 || doc.Selection().End != 4 || !b.current().modified() {
		t.Fatalf("restored %q %+v", doc.String(), doc.Selection())
	}
	b.CloseTab(0)
	b.answerDialog(0)
	b.loadDrafts()
	if len(b.drafts.Entries) != 1 {
		t.Fatal("discarded draft remained")
	}
}

func TestKeepDraftsRequiresWritableIndex(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.current().doc.Insert("keep me")
	dir, err := sys.DraftsDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, draftIndexName), 0700); err != nil {
		t.Fatal(err)
	}
	a.requestClose(func() { t.Fatal("exited without index") })
	a.Do("dialog:keepDrafts")
	if !a.messageError || !a.current().modified() {
		t.Fatal("failure hidden")
	}
}

func TestSessionRestoresViewAndTree(t *testing.T) {
	a, d, path := openText(t, strings.Repeat("中文"+strings.Repeat("a", 180)+"\n", 100))
	dir := filepath.Dir(path)
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	a.revealSide()
	a.showSide(dir)
	a.SideRow(sub)
	tb := a.current()
	tb.doc.SetSelection(text.Range{Start: 7, End: 1})
	d.Paint()
	tb.view.Code.SetScrollX(60)
	tb.view.Code.SetScrollY(250)
	d.Paint()
	a.saveLastSession()
	b := newApp()
	if !b.restoreLastSession() {
		t.Fatal("no session")
	}
	if !b.side.shown || !b.side.open[sub] {
		t.Fatalf("tree: %v", b.side.open)
	}
	if b.current().doc.Caret() != 1 || b.current().doc.Selection().End != 7 {
		t.Fatal("backward selection lost")
	}
	d2 := openTest(t, b)
	d2.Paint()
	d2.Paint()
	code := &b.current().view.Code
	if code.ScrollX() != 60 || code.ScrollY() != 250 {
		t.Fatalf("scroll %v,%v", code.ScrollX(), code.ScrollY())
	}
}

func TestPendingReadRestoresSessionAndRespectsDraft(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	tb := a.current()
	tb.loading = true
	a.restoreTab(tb, session.File{Caret: 3, Zoom: 125})
	a.finishRead(pendingRead{tab: tb}, codec.Decoded{Text: "hello"}, nil)
	if tb.doc.Caret() != 3 || tb.zoomOf() != 125 {
		t.Fatal("lost pending session")
	}
	tb.loading = true
	a.putDraft(tb, draft.Entry{Caret: 2}, "unsaved")
	a.finishRead(pendingRead{tab: tb}, codec.Decoded{Text: "stale"}, nil)
	if tb.doc.String() != "unsaved" || tb.loading {
		t.Fatal("draft overwritten")
	}
}

func TestSettingsSearchAndNumbers(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	d := openTest(t, a)
	a.OpenSettings()
	d = toolDriver(t, a, a.settingsPage, 640, 520)
	d.Paint()
	d.Advance(time.Second)
	if err := d.Type("fontSize"); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	rows := a.settingRows()
	if len(rows) != 1 || rows[0].Name != "fontSize" || rows[0].Group == "" {
		t.Fatalf("filter %q, %d rows", a.settingsQuery, len(rows))
	}
	clickRole(t, d, i18n.T("settingFontSize"), gfx.RoleTextField)
	d.ShortcutChord(ui.Primary, 'a')
	d.Type("19")
	d.Key(gfx.KeyEnter, 0)
	d.Paint()
	if a.settings.FontSize != 19 {
		t.Fatalf("size %v, input %s", a.settings.FontSize, *a.numberInputs["fontSize"])
	}
	clickButton(t, d, i18n.T("resetSetting"))
	if a.settings.FontSize != store.Default().FontSize {
		t.Fatal("reset failed")
	}
	*a.numberInputs["fontSize"] = "999"
	a.Do("settingsDone")
	if !a.settingsOpen || !a.settingRows()[0].Invalid {
		t.Fatal("invalid input accepted")
	}
}

func TestRecoveredLargeFileRemainsDirty(t *testing.T) {
	a, _, path := openText(t, strings.Repeat("1234567\n", 20000))
	tb := a.current()
	if !tb.trackText {
		t.Fatal("test requires journal tracking")
	}
	a.putDraft(tb, draft.Entry{Path: path, ID: draft.IDFor(path)}, "recovered")
	if !tb.modified() {
		t.Fatal("draft compared to old document journal")
	}
	a.SaveFile()
	if tb.modified() {
		t.Fatal("save did not clear recovery marker")
	}
}

func TestKeepDraftsMixedTabs(t *testing.T) {
	a, _, path := openText(t, "original")
	a.NewFile()
	a.current().doc.Insert("scratch")
	a.MoveTab(1, 0)
	a.SelectTab(1)
	a.requestClose(func() {})
	a.Do("dialog:keepDrafts")
	b := newApp()
	if !b.restoreLastSession() {
		t.Fatal("missing session")
	}
	b.loadDrafts()
	b.restoreDrafts()
	if len(b.tabs) != 2 || b.current().path != path || b.tabs[0].doc.String() != "scratch" {
		t.Fatal("lost tab order or active file")
	}
}

func TestKeepDraftsUnavailableForIneligibleTabs(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.current().doc.Insert("draft")
	a.settings.KeepUnsaved = false
	a.requestClose(func() {})
	if a.dialog.keepDrafts != nil {
		t.Fatal("keep offered with recovery disabled")
	}
	a.answerDialog(1)
	a.settings.KeepUnsaved = true
	a.current().readOnly = true
	a.requestClose(func() {})
	if a.dialog.keepDrafts != nil {
		t.Fatal("keep offered for read-only document")
	}
}
