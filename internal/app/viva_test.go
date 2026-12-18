package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	vapp "github.com/vivaui/viva/app"
	vgfx "github.com/vivaui/viva/gfx"
	vui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"

	"sumi/internal/i18n"
	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

// openTest paints the app's page in a headless window, as the real window
// would, and returns the driver and a cleanup.
func openTest(t testing.TB, a *App) *vapp.Driver {
	t.Helper()
	if a.invalid == nil {
		a.invalid = new(vapp.Invalidator)
	}
	a.theme = uiw.Theme(a.settings.Theme, false)
	page := vui.NewPage(vui.PageConfig{View: a.page, Theme: &a.theme})
	driver, err := vapp.NewDriver(desktop.Configure(page, vapp.Config{
		Width: 900, Height: 600, Invalidator: a.invalid,
		OnPointer: a.view.MenuPointer,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	return driver
}

func testApp(t testing.TB) *App {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := newApp()
	a.settings = store.Default()
	a.lastSettings = a.settings
	writeSettings = func([]byte) error { return nil }
	t.Cleanup(func() { writeSettings = func(b []byte) error { return nil } })
	return a
}

func TestEditorTypesAndSaves(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("abc\ndef\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	driver := openTest(t, a)
	if got := a.current().doc.String(); got != "abc\ndef\n" {
		t.Fatalf("opened text %q", got)
	}
	if err := driver.Type("X"); err != nil {
		t.Fatalf("type: %v", err)
	}
	if got := a.current().doc.String(); !strings.HasPrefix(got, "X") {
		t.Fatalf("typed text %q, want a leading X", got)
	}
	// The shortcut the catalog names saves the tab.
	if _, err := driver.ShortcutChord(vui.Primary, 's'); err != nil {
		t.Fatal(err)
	}
	disk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(disk), "X") {
		t.Fatalf("saved %q, want the typed text", disk)
	}
}

func TestCloseTabAsksAndDiscards(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	driver := openTest(t, a)
	if err := driver.Type("Z"); err != nil {
		t.Fatal(err)
	}
	a.CloseTab(0)
	driver.Paint()
	if !a.dialog.active {
		t.Fatal("closing a changed tab should ask")
	}
	// The first button is Don't Save.
	a.Do("dialog:0")
	if len(a.tabs) != 0 {
		t.Fatalf("tabs after discarding: %d, want 0", len(a.tabs))
	}
}

func TestSettingsWindowOpens(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	driver := openTest(t, a)
	a.Do("preferences")
	driver = toolDriver(t, a, a.settingsPage, 640, 520)
	driver.Paint()
	if !a.settingsOpen {
		t.Fatal("preferences should open the settings window")
	}
	snap := driver.Snapshot()
	found := false
	for _, hit := range snap.Hits {
		if strings.Contains(hit.Label, "Text size") || strings.Contains(hit.Label, "文本大小") || strings.Contains(hit.Label, "文字大小") || strings.Contains(hit.Label, "字号") {
			found = true
		}
	}
	for _, label := range snap.Labels {
		if strings.Contains(label.Value, "Text size") || strings.Contains(label.Value, "文本大小") || strings.Contains(label.Value, "文字大小") || strings.Contains(label.Value, "字号") {
			found = true
		}
	}
	if !found {
		var got []string
		for _, hit := range snap.Hits {
			got = append(got, hit.Label)
		}
		for _, label := range snap.Labels {
			got = append(got, label.Value)
		}
		t.Fatalf("the settings page did not draw its rows: %v", got)
	}
}

// editorBounds finds the editor control in the current snapshot.
func editorBounds(t *testing.T, d *vapp.Driver) (float32, float32) {
	t.Helper()
	for _, hit := range d.Snapshot().Hits {
		if hit.Label == "Editor" {
			return hit.Bounds.X + hit.Bounds.Width/2, hit.Bounds.Y + 20
		}
	}
	t.Fatal("no editor on screen")
	return 0, 0
}

func TestClickFocusAndCaret(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("abc\ndef\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	driver := openTest(t, a)
	x, y := editorBounds(t, driver)
	if err := driver.Click(x, y); err != nil {
		t.Fatal(err)
	}
	if err := driver.Type("X"); err != nil {
		t.Fatalf("type after click: %v", err)
	}
	if got := a.current().doc.String(); !strings.HasPrefix(got, "abcX") {
		t.Fatalf("after click and typing: %q", got)
	}
}

func TestEditKeysHeadless(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("abc\ndef\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	driver := openTest(t, a)
	x, y := editorBounds(t, driver)
	if err := driver.Click(x, y); err != nil {
		t.Fatal(err)
	}
	if err := driver.Type("X"); err != nil {
		t.Fatal(err)
	}
	if err := driver.Key(vgfx.KeyBackspace, 0); err != nil {
		t.Fatalf("backspace: %v", err)
	}
	if err := driver.Key(vgfx.KeyRight, 0); err != nil {
		t.Fatalf("right: %v", err)
	}
	if err := driver.Type("Y"); err != nil {
		t.Fatal(err)
	}
	if err := driver.Key(vgfx.KeyEnter, 0); err != nil {
		t.Fatalf("enter: %v", err)
	}
}

func openText(t *testing.T, text string) (*App, *vapp.Driver, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	driver := openTest(t, a)
	return a, driver, path
}

func caretPoint(t *testing.T, a *App, dx, dy float32) (float32, float32) {
	t.Helper()
	r, ok := a.current().view.Code.CaretBounds()
	if !ok {
		t.Fatal("no painted caret")
	}
	return r.X + dx, r.Y + r.Height/2 + dy
}

func selectionText(t *tab) string {
	return selectedText(t.doc, t.doc.Selection())
}

func TestDragSelectsAndTypingReplaces(t *testing.T) {
	a, driver, _ := openText(t, "hello world\nsecond line\n")
	x, y := caretPoint(t, a, 20, 0)
	if err := driver.Press(x, y, vgfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if err := driver.Move(x+40, y+20); err != nil {
		t.Fatal(err)
	}
	if err := driver.Release(x+40, y+20, vgfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if sel := selectionText(a.current()); sel == "" {
		t.Fatal("dragging selected nothing")
	}
	if err := driver.Type("Q"); err != nil {
		t.Fatal(err)
	}
	if got := a.current().doc.String(); strings.Contains(got, "hello world\nsecond line") {
		t.Fatalf("typing did not replace the selection: %q", got)
	}
}

func TestDoubleClickSelectsWord(t *testing.T) {
	a, driver, _ := openText(t, "hello world\n")
	x, y := caretPoint(t, a, 20, 0)
	if err := driver.DoubleClick(x, y); err != nil {
		t.Fatal(err)
	}
	if sel := selectionText(a.current()); sel == "" {
		t.Fatal("double click selected nothing")
	}
}

func TestUndoRedoAndSelectAll(t *testing.T) {
	a, driver, _ := openText(t, "abc\ndef\n")
	if err := driver.Type("X"); err != nil {
		t.Fatal(err)
	}
	if got := a.current().doc.String(); got != "Xabc\ndef\n" {
		t.Fatalf("text %q", got)
	}
	if _, err := driver.ShortcutChord(vui.Primary, 'z'); err != nil {
		t.Fatal(err)
	}
	if got := a.current().doc.String(); got != "abc\ndef\n" {
		t.Fatalf("after undo: %q", got)
	}
	if _, err := driver.ShortcutChord(vui.Primary, 'y'); err != nil {
		t.Fatal(err)
	}
	if got := a.current().doc.String(); got != "Xabc\ndef\n" {
		t.Fatalf("after redo: %q", got)
	}
	if _, err := driver.ShortcutChord(vui.Primary, 'a'); err != nil {
		t.Fatal(err)
	}
	if sel := selectionText(a.current()); sel != "Xabc\ndef\n" {
		t.Fatalf("select all gave %q", sel)
	}
}

func TestClipboardActions(t *testing.T) {
	a, driver, _ := openText(t, "hello\n")
	driver.SetClipboard("")
	if _, err := driver.ShortcutChord(vui.Primary, 'a'); err != nil {
		t.Fatal(err)
	}
	a.Do("copy")
	if got := driver.Clipboard(); got != "hello\n" {
		t.Fatalf("clipboard after copy %q", got)
	}
	a.Do("cut")
	if got := a.current().doc.String(); got != "" {
		t.Fatalf("after cut %q", got)
	}
	driver.SetClipboard("pasted")
	a.Do("paste")
	if got := a.current().doc.String(); got != "pasted" {
		t.Fatalf("after paste %q", got)
	}
}

func TestTabIndents(t *testing.T) {
	a, driver, _ := openText(t, "if x {\n}\n")
	// Move to the start of the second line and press Tab.
	a.current().doc.MoveTo(7, false)
	driver.Paint()
	if err := driver.Key(vgfx.KeyTab, 0); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if got := a.current().doc.String(); !strings.HasPrefix(got, "if x {\n    }") {
		t.Fatalf("after tab %q", got)
	}
}

func findHit(d *vapp.Driver, label string) (vgfx.Rect, bool) {
	for _, hit := range d.Snapshot().Hits {
		if hit.Label == label {
			return hit.Bounds, true
		}
	}
	return vgfx.Rect{}, false
}

func TestMenuBarCreatesTab(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	driver := openTest(t, a)
	fileLabel := i18n.T("fileMenu")
	newLabel := i18n.T("newFile")
	b, ok := findHit(driver, fileLabel)
	if !ok {
		var labels []string
		for _, h := range driver.Snapshot().Hits {
			labels = append(labels, h.Label)
		}
		t.Fatalf("no %q in %v", fileLabel, labels)
	}
	if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	nb, ok := findHit(driver, newLabel)
	if !ok {
		var labels []string
		for _, h := range driver.Snapshot().Hits {
			labels = append(labels, h.Label)
		}
		t.Fatalf("menu open, but no %q in %v", newLabel, labels)
	}
	if err := driver.Click(nb.X+nb.Width/2, nb.Y+nb.Height/2); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if len(a.tabs) != 2 {
		t.Fatalf("tabs after New = %d, want 2", len(a.tabs))
	}
}

func TestFocusReturnsToEditorAfterMenu(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	driver := openTest(t, a)
	fileLabel := i18n.T("fileMenu")
	if b, ok := findHit(driver, fileLabel); ok {
		if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
			t.Fatal(err)
		}
		driver.Paint()
	}
	newLabel := i18n.T("newFile")
	if b, ok := findHit(driver, newLabel); ok {
		if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
			t.Fatal(err)
		}
		driver.Paint()
	}
	if err := driver.Type("Z"); err != nil {
		t.Fatalf("type after menu action: %v", err)
	}
	if got := a.current().doc.String(); !strings.HasPrefix(got, "Z") {
		t.Fatalf("editor did not take the keyboard after the menu: %q", got)
	}
}

func TestFindStepsAndReplacesSelection(t *testing.T) {
	a, driver, _ := openText(t, "one two one\nalpha one\n")
	editor := driver
	if _, err := driver.ShortcutChord(vui.Primary, 'f'); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if !a.current().find.Open {
		t.Fatal("Ctrl+F did not open the find window")
	}
	driver = toolDriver(t, a, a.findPage, 540, 360)
	if err := driver.Type("one"); err != nil {
		t.Fatalf("type query: %v", err)
	}
	driver.Paint()
	query := a.current().find.Session.Query.String()
	if query != "one" {
		t.Fatalf("query = %q, want one", query)
	}
	if got := len(a.current().find.Session.Matches()); got != 3 {
		t.Fatalf("matches = %d, want 3", got)
	}
	first := selectionText(a.current())
	if first != "one" {
		t.Fatalf("first selection = %q", first)
	}
	// Enter steps to the next match.
	if err := driver.Key(vgfx.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if got := selectionText(a.current()); got != "one" {
		t.Fatalf("after Enter selection = %q", got)
	}
	if a.current().doc.Selection().Start == 0 {
		t.Fatal("Enter did not move to the next match")
	}
	// Escape closes the window; typing replaces the selected match.
	if err := driver.Key(vgfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if a.current().find.Open {
		t.Fatal("Escape did not close the find window")
	}
	editor.Paint()
	if err := editor.Type("X"); err != nil {
		t.Fatalf("type after close: %v", err)
	}
	if got := a.current().doc.String(); !strings.Contains(got, "X") {
		t.Fatalf("typing after close gave %q", got)
	}
}

func TestReplaceAllFromWindow(t *testing.T) {
	a, driver, _ := openText(t, "one two one\n")
	if _, err := driver.ShortcutChord(vui.Primary, 'h'); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if !a.current().find.Open || !a.current().find.Replacing {
		t.Fatal("Ctrl+H did not open the replace window")
	}
	driver = toolDriver(t, a, a.findPage, 540, 360)
	if err := driver.Type("one"); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	// Click the replacement field and type the replacement.
	label := i18n.T("searchReplacementText")
	b, ok := findHit(driver, label)
	if !ok {
		var labels []string
		for _, h := range driver.Snapshot().Hits {
			labels = append(labels, h.Label)
		}
		t.Fatalf("no replacement field %q in %v", label, labels)
	}
	if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
		t.Fatal(err)
	}
	if err := driver.Type("1"); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if got := a.current().find.Session.Replacement.String(); got != "1" {
		t.Fatalf("replacement = %q", got)
	}
	allLabel := i18n.T("searchReplaceAll")
	b, ok = findHit(driver, allLabel)
	if !ok {
		var labels []string
		for _, h := range driver.Snapshot().Hits {
			labels = append(labels, h.Label)
		}
		t.Fatalf("no Replace All button %q in %v", allLabel, labels)
	}
	if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if got := a.current().doc.String(); got != "1 two 1\n" {
		t.Fatalf("after replace all: %q", got)
	}
}

func TestGoToLineMovesCaret(t *testing.T) {
	a, driver, _ := openText(t, "one\ntwo\nthree\n")
	a.Do("goToLine")
	driver.Paint()
	if !a.current().find.GotoOpen {
		t.Fatal("go to line did not open")
	}
	if err := driver.Type("2"); err != nil {
		t.Fatalf("type line: %v", err)
	}
	if err := driver.Key(vgfx.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if a.current().find.GotoOpen {
		t.Fatal("go to line stayed open")
	}
	got := a.current().doc.String()
	caret := a.current().doc.ByteOffset(a.current().doc.Caret())
	if caret != len("one\n") {
		t.Fatalf("caret at %d in %q, want start of line 2", caret, got)
	}
}

func TestCommandPaletteRunsAction(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	driver := openTest(t, a)
	if _, err := driver.ShortcutChord(vui.Primary|vui.Shift, 'p'); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	driver.Paint()
	if !a.palette.open {
		t.Fatal("Ctrl+Shift+P did not open the palette")
	}
	title := i18n.T("newFile")
	if err := driver.Type(title); err != nil {
		t.Fatalf("type query: %v", err)
	}
	driver.Paint()
	if len(a.palette.kept) == 0 {
		var labels []string
		for _, h := range driver.Snapshot().Hits {
			labels = append(labels, h.Label)
		}
		t.Fatalf("nothing kept for %q, hits=%v", title, labels)
	}
	if err := driver.Key(vgfx.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if a.palette.open {
		t.Fatal("choosing an item did not close the palette")
	}
	if len(a.tabs) != 2 {
		t.Fatalf("tabs after palette New = %d, want 2", len(a.tabs))
	}
	// Typing goes back to the editor.
	if err := driver.Type("Q"); err != nil {
		t.Fatalf("type after palette: %v", err)
	}
	if got := a.current().doc.String(); !strings.HasPrefix(got, "Q") {
		t.Fatalf("editor did not take the keyboard after palette: %q", got)
	}
}

func TestCommandPaletteEscape(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	driver := openTest(t, a)
	a.Do("commandPalette")
	driver.Paint()
	if !a.palette.open {
		t.Fatal("palette did not open")
	}
	if err := driver.Key(vgfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	if a.palette.open {
		t.Fatal("Escape did not close the palette")
	}
	if err := driver.Type("R"); err != nil {
		t.Fatalf("type after Escape: %v", err)
	}
	if got := a.current().doc.String(); !strings.HasPrefix(got, "R") {
		t.Fatalf("editor did not take the keyboard after Escape: %q", got)
	}
}

func TestSidebarOpensFilesAndFolders(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	old := openDirPicker
	openDirPicker = func(vapp.OpenDirectoryOptions) (string, error) { return dir, nil }
	t.Cleanup(func() { openDirPicker = old })
	a.NewFile()
	driver := openTest(t, a)
	a.Do("toggleSide")
	a.Do("openFolder")
	driver.Paint()
	if a.side.root != dir {
		t.Fatalf("side root = %q, want %q", a.side.root, dir)
	}
	if b, ok := findHit(driver, "a.txt"); ok {
		if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
			t.Fatal(err)
		}
	} else {
		var labels []string
		for _, h := range driver.Snapshot().Hits {
			labels = append(labels, h.Label)
		}
		t.Fatalf("no file row in hits %v", labels)
	}
	driver.Paint()
	if a.tabIndex(filepath.Join(dir, "a.txt")) < 0 {
		var labels []string
		for _, h := range driver.Snapshot().Hits {
			labels = append(labels, h.Label)
		}
		t.Fatalf("clicking a file in the tree did not open it; tabs=%d hits=%v", len(a.tabs), labels)
	}
	// Open the folder row, then click the file inside it.
	if b, ok := findHit(driver, "sub"); ok {
		if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
			t.Fatal(err)
		}
	}
	driver.Paint()
	if b, ok := findHit(driver, "b.txt"); ok {
		if err := driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
			t.Fatal(err)
		}
	} else {
		var labels []string
		for _, h := range driver.Snapshot().Hits {
			labels = append(labels, h.Label)
		}
		t.Fatalf("no b.txt after opening folder, hits %v", labels)
	}
	driver.Paint()
	if a.tabIndex(filepath.Join(dir, "sub", "b.txt")) < 0 {
		t.Fatal("clicking a nested file did not open it")
	}
}

func TestDraftIsWrittenAndRestored(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	driver := openTest(t, a)
	if err := driver.Type("X"); err != nil {
		t.Fatal(err)
	}
	driver.Paint()
	tb := a.current()
	if !tb.modified() {
		t.Fatal("typed text should mark the tab changed")
	}
	// Pretend the text has held still long enough to be copied.
	tb.draftSeen = tb.doc.TrackEdits()
	tb.draftIdleAt = time.Now().Add(-2 * time.Second)
	tb.draftFirstAt = tb.draftIdleAt
	a.trackDrafts()
	if len(a.drafts.Entries) != 1 {
		t.Fatalf("draft entries = %d, want 1", len(a.drafts.Entries))
	}
	// A later window opens the file and puts the unsaved text back.
	a.tabs = nil
	a.active = -1
	a.open(path)
	a.loadDrafts()
	if got := a.restoreDrafts(); got != 1 {
		t.Fatalf("restored drafts = %d, want 1", got)
	}
	if got := a.current().doc.String(); got != "Xabc\n" {
		t.Fatalf("restored text = %q", got)
	}
	if !a.current().modified() {
		t.Fatal("restored text should count as unsaved")
	}
}

func TestCheckDiskOffersReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	driver := openTest(t, a)
	if err := os.WriteFile(path, []byte("changed on disk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.CheckDisk()
	driver.Paint()
	if !a.dialog.active {
		t.Fatal("a file changed on disk should ask before replacing the text")
	}
	// The first button of the unmodified offer is Read Again.
	a.Do("dialog:0")
	driver.Paint()
	if got := a.current().doc.String(); got != "changed on disk\n" {
		t.Fatalf("text after reload = %q", got)
	}
}

func TestMenuBarFollowsPointer(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	driver := openTest(t, a)

	trigger := func(label string) (float32, float32) {
		t.Helper()
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == label && hit.Bounds.Y < 40 {
				return hit.Bounds.X + hit.Bounds.Width/2, hit.Bounds.Y + hit.Bounds.Height/2
			}
		}
		t.Fatalf("no menubar trigger %q", label)
		return 0, 0
	}
	hasItem := func(label string) bool {
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == label && hit.Bounds.Y >= 32 {
				return true
			}
		}
		return false
	}

	fileLabel := i18n.T("fileMenu")
	editLabel := i18n.T("editMenu")
	viewLabel := i18n.T("viewMenu")
	fx, fy := trigger(fileLabel)
	ex, ey := trigger(editLabel)
	vx, vy := trigger(viewLabel)

	if err := driver.Click(fx, fy); err != nil {
		t.Fatal(err)
	}
	if !hasItem(i18n.T("quit")) {
		t.Fatal("clicking the File trigger did not open its menu")
	}

	if err := driver.Move(ex, ey); err != nil {
		t.Fatal(err)
	}
	driver.Advance(300 * time.Millisecond)
	if !hasItem(i18n.T("selectAll")) || hasItem(i18n.T("quit")) {
		t.Fatal("moving over Edit did not switch the open menu")
	}

	if err := driver.Move(vx, vy); err != nil {
		t.Fatal(err)
	}
	driver.Advance(300 * time.Millisecond)
	if !hasItem(i18n.T("toggleWrap")) || hasItem(i18n.T("selectAll")) {
		var labels []string
		for _, hit := range driver.Snapshot().Hits {
			if hit.Bounds.Y > 30 {
				labels = append(labels, hit.Label)
			}
		}
		t.Fatalf("moving over View did not switch the open menu: toggleWrap=%v selectAll=%v at=%g,%g labels=%v", hasItem(i18n.T("toggleWrap")), hasItem(i18n.T("selectAll")), vx, vy, labels)
	}

	if err := driver.Move(fx, fy); err != nil {
		t.Fatal(err)
	}
	driver.Advance(300 * time.Millisecond)
	if !hasItem(i18n.T("quit")) {
		t.Fatal("moving back over File did not reopen its menu")
	}

	// Once the pointer rests on Edit its menu is already open, so a click
	// toggles it closed.
	if err := driver.Click(ex, ey); err != nil {
		t.Fatal(err)
	}
	driver.Advance(300 * time.Millisecond)
	if hasItem(i18n.T("selectAll")) {
		t.Fatal("clicking the open trigger left its menu open")
	}
}

func toolDriver(t *testing.T, a *App, view func(), width, height int) *vapp.Driver {
	t.Helper()
	page := vui.NewPage(vui.PageConfig{View: view, Theme: &a.theme})
	d, err := vapp.NewDriver(desktop.Configure(page, vapp.Config{Width: width, Height: height}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	d.Paint()
	return d
}
