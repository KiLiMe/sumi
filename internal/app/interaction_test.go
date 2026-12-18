package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"

	"sumi/internal/i18n"
)

func TestQuitAfterEscape(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.current().doc.Insert("unsaved")
	d := openTest(t, a)
	a.requestClose(func() { t.Fatal("dismissal approved closing") })
	d.Paint()
	d.Advance(time.Second)
	if err := d.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	d.Advance(time.Second)
	d.Paint()
	if a.dialog.active {
		t.Fatal("escape left the quit prompt active")
	}
	a.requestClose(func() { t.Fatal("cancel approved closing") })
	d.Paint()
	if !a.dialog.open {
		t.Fatal("second close did not ask")
	}
	a.answerDialog(1)
	if !a.current().modified() {
		t.Fatal("cancel discarded edits")
	}
}

func TestDiskPromptsWaitForEachAnswer(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		a.open(p)
		if err := os.WriteFile(p, []byte("updated"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d := openTest(t, a)
	a.showAbout()
	a.CheckDisk()
	d.Paint()
	if a.dialog.title != i18n.T("aboutApp") {
		t.Fatal("disk prompt replaced the current question")
	}
	d.Advance(time.Second)
	clickButton(t, d, i18n.T("ok"))
	d.Paint()
	if !strings.Contains(a.dialog.message, "a.txt") {
		t.Fatal(a.dialog.message, a.tabs[0].doc.String(), a.tabs[1].doc.String(), a.message)
	}
	a.CheckDisk()
	d.Advance(time.Second)
	// The toolbar and the modal can share the translated Reload label.
	var reload gfx.Rect
	for _, h := range d.Snapshot().Hits {
		if h.Label == i18n.T("reload") && h.Role == gfx.RoleButton && h.Bounds.Y > reload.Y {
			reload = h.Bounds
		}
	}
	if err := d.Click(reload.X+reload.Width/2, reload.Y+reload.Height/2); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if !strings.Contains(a.dialog.message, "b.txt") || a.tabs[0].doc.String() != "updated" {
		t.Fatal(a.dialog.message, a.tabs[0].doc.String(), a.tabs[1].doc.String(), a.message)
	}
	clickButton(t, d, i18n.T("keepAsIs"))
	a.CheckDisk()
	if a.dialog.active || a.tabs[1].doc.String() != "old" {
		t.Fatal("keep answer ignored")
	}
}

func TestCompactTabStripAndMessage(t *testing.T) {
	a := testApp(t)
	for i := 0; i < 13; i++ {
		a.NewFile()
		a.current().title = fmt.Sprintf("long-project-configuration-file-%02d.json", i)
	}
	d := openTest(t, a)
	if err := d.Resize(520, 320); err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{12, 0, 7} {
		a.SelectTab(index)
		d.Paint()
		b, ok := roleHit(d, a.current().title, gfx.RoleButton)
		if !ok || b.X < 0 || b.X+b.Width > 490 || b.Width < 80 {
			t.Fatalf("tab %d is not visible: %+v", index, b)
		}
	}
	a.say(strings.Repeat("long status message ", 10))
	d.Paint()
	clickButton(t, d, i18n.T("dismissMessage"))
	if a.message != "" {
		t.Fatal("message still covers format choices")
	}
	if _, ok := roleHit(d, "UTF-8", gfx.RoleButton); !ok {
		t.Fatal("encoding choice did not return")
	}
}

func TestCompactReplaceScroll(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	d := openTest(t, a)
	if err := d.Resize(520, 320); err != nil {
		t.Fatal(err)
	}
	a.Replace()
	d.Paint()
	d = toolDriver(t, a, a.findPage, 440, 260)
	d.Advance(time.Second)
	if err := d.Scroll(gfx.ScrollEvent{X: 120, Y: 165, DeltaY: 500}); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	label := i18n.T("searchMonospace")
	b, ok := roleHit(d, label, gfx.RoleCheckbox)
	if !ok || b.Y < 0 || b.Y+b.Height > 260 {
		t.Fatalf("lower checkbox inaccessible: %+v", b)
	}
	clickRole(t, d, label, gfx.RoleCheckbox)
	if !a.current().find.Monospace {
		t.Fatal("checkbox did not toggle")
	}
}
