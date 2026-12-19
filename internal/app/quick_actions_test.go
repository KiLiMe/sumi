package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

func TestFindWindowKeepsEditorUsable(t *testing.T) {
	a, d, _ := openText(t, "hello hello")
	a.Find()
	editor := d
	d = toolDriver(t, a, a.findPage, 540, 300)
	if err := d.Type("hello"); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	f := &a.current().find
	if f.Session.Searched() {
		t.Fatal("typing ran a search")
	}
	clickButton(t, d, i18n.T("findNext"))
	if !f.Open || len(f.Session.Matches()) != 2 {
		t.Fatal("missing search results")
	}
	if err := d.Key(gfx.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if a.current().doc.Selection().Start != 6 {
		t.Fatal("Enter did not advance")
	}
	d = editor
	d.Paint()
	if err := d.Click(200, 120); err != nil {
		t.Fatal(err)
	}
	if err := d.Type("!"); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if !strings.Contains(a.current().doc.String(), "!") || !f.Open || f.Session.Query.String() != "hello" {
		t.Fatal("editing went to the wrong field", a.current().doc.String(), f.Session.Query.String())
	}
	if err := d.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if f.Open {
		t.Fatal("Escape in editor did not close search")
	}
}

func TestFindWindowSwitchTabsAndOptions(t *testing.T) {
	a, d, _ := openText(t, "One one")
	editor := d
	a.Find()
	d = toolDriver(t, a, a.findPage, 540, 300)
	if err := d.Type("one"); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	clickButton(t, d, i18n.T("searchMatchCase"))
	d.Paint()
	if a.current().find.Session.Searched() {
		t.Fatal("option ran a search")
	}
	a.FindAll()
	if len(a.current().find.Session.Matches()) != 1 {
		t.Fatal("case-sensitive search returned unexpected matches")
	}
	d = editor
	d.Paint()
	if _, err := d.ShortcutChord(ui.Primary, 'n'); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if len(a.tabs) != 2 || !a.current().find.Open || a.current().find.Session.Query.String() != "one" {
		t.Fatal("find blocked new tab")
	}
	a.FirstTab()
	d.Paint()
	if !a.current().find.Open || a.current().find.Session.Searched() || a.current().find.Session.Query.String() != "one" {
		t.Fatal("lost tab search")
	}
}

func TestFindWindowEditInvalidatesSelection(t *testing.T) {
	a, d, _ := openText(t, "first second")
	doc := a.current().doc
	doc.SetSelection(text.Range{End: 5})
	a.Replace()
	d.Paint()
	doc.Insert("other")
	d.Paint()
	if a.current().find.HasSelection {
		t.Fatal("stale selection kept after editing")
	}
}

func TestSideContextCopiesWithoutOpening(t *testing.T) {
	a, d, path := openText(t, "abc")
	dir := filepath.Dir(path)
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(sub, "other.txt")
	if err := os.WriteFile(other, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a.revealSide()
	a.showSide(dir)
	a.SideRow(sub)
	d.Paint()
	b, ok := findHit(d, "other.txt")
	if !ok {
		t.Fatal("missing tree row")
	}
	if err := d.ClickButton(b.X+10, b.Y+10, gfx.PointerButtonSecondary); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	item, ok := findHit(d, i18n.T("copyRelative"))
	if !ok {
		t.Fatal("no context menu")
	}
	if err := d.Click(item.X+10, item.Y+10); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if d.Clipboard() != filepath.Join("sub", "other.txt") || a.current().path != path || len(a.tabs) != 1 {
		t.Fatal("context target", d.Clipboard(), a.current().path)
	}
	if a.currentConfirmation() == "" {
		t.Fatal("no feedback")
	}
	a.confirmationUntil = time.Now().Add(-time.Second)
	if a.currentConfirmation() != "" {
		t.Fatal("confirmation never expired")
	}
	clickButton(t, d, i18n.T("collapseSide"))
	if a.side.open[sub] {
		t.Fatal("folder still expanded")
	}
}
func TestOverflowMenuSelectsHiddenTab(t *testing.T) {
	a := testApp(t)
	for range 8 {
		a.NewFile()
	}
	d := openTest(t, a)
	if err := d.Resize(520, 400); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	clickButton(t, d, i18n.T("openTabs"))
	for _, h := range d.Snapshot().Hits {
		if h.Label == a.tabs[0].title && h.Bounds.Y > 94 {
			if err := d.Click(h.Bounds.X+10, h.Bounds.Y+10); err != nil {
				t.Fatal(err)
			}
			d.Paint()
			break
		}
	}
	if a.active != 0 {
		t.Fatal("hidden tab could not be selected")
	}
}

func TestFindWindowReusesAndSelectsQuery(t *testing.T) {
	a, d, _ := openText(t, "one two")
	a.Find()
	d = toolDriver(t, a, a.findPage, 540, 300)
	if err := d.Type("one"); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	a.FindClose()
	d.Paint()
	a.Find()
	d.Paint()
	if err := d.Type("two"); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if got := a.current().find.Session.Query.String(); got != "two" {
		t.Fatalf("query after reopening = %q", got)
	}
}

func TestSaveFailureKeepsEditsAndOutlastsConfirmation(t *testing.T) {
	a, d, path := openText(t, "before")
	tab := a.current()
	tab.doc.Insert("edited")
	a.confirm("previous")
	if a.writeTab(tab, filepath.Dir(path)) {
		t.Fatal("unexpected write to directory")
	}
	d.Paint()
	if !tab.modified() || !a.messageError || a.message == "" || a.currentConfirmation() != "" {
		t.Fatal("missing failure or edits", a.message)
	}
	a.SaveFile()
	if tab.modified() || a.message != "" || !strings.Contains(a.currentConfirmation(), filepath.Base(path)) {
		t.Fatal("save retry failed", a.message)
	}
}

func TestRevealTabAndTreeFile(t *testing.T) {
	a, d, path := openText(t, "abc")
	other := filepath.Join(filepath.Dir(path), "另一个 #2.txt")
	if err := os.WriteFile(other, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a.NewFile()
	d.Paint()
	b, ok := findHit(d, filepath.Base(path))
	if !ok {
		t.Fatal("missing tab")
	}
	if err := d.ClickButton(b.X+10, b.Y+10, gfx.PointerButtonSecondary); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	item, ok := findHit(d, i18n.T("revealFile"))
	if !ok {
		t.Fatal("missing reveal command")
	}
	if err := d.Click(item.X+10, item.Y+10); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if got, ok := d.LastRevealedPath(); !ok || got != path {
		t.Fatalf("tab revealed %q, want %q", got, path)
	}
	a.showSide(filepath.Dir(path))
	a.Do("sideReveal:" + other)
	if got, ok := d.LastRevealedPath(); !ok || got != other {
		t.Fatalf("tree revealed %q, want %q", got, other)
	}
}
