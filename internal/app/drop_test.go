package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestDesktopDrop(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	d := openTest(t, a)
	dir := t.TempDir()
	file := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	first := file("中文 1.txt", "first")
	second := file("two.txt", "second")
	drop := func(phase gfx.FileDropPhase, want bool, paths ...string) {
		t.Helper()
		ok, err := d.Drop(gfx.FileDropEvent{Phase: phase, X: 320, Y: 210, Paths: paths})
		if err != nil || ok != want {
			t.Fatal(phase, ok, err)
		}
		d.Paint()
	}
	drop(gfx.FileDropOver, true)
	drop(gfx.FileDropLeave, false)
	if a.current().path != "" {
		t.Fatal("hover changed tabs")
	}
	drop(gfx.FileDropDrop, true, dir, first, second)
	if !a.side.shown || a.side.root != dir || len(a.tabs) != 2 || a.current().path != second {
		t.Fatal("multi drop")
	}
	a.current().doc.Insert("edited")
	drop(gfx.FileDropDrop, true, first, second)
	if !a.current().modified() || len(a.tabs) != 2 {
		t.Fatal("duplicate replaced edits")
	}
	binary := file("binary", "\x00\x01")
	drop(gfx.FileDropDrop, true, binary, first)
	if !a.dialog.active || a.current().path != second {
		t.Fatal("lost prompt")
	}
	drop(gfx.FileDropOver, false)
	a.answerDialog(1)
	if a.current().path != first || len(a.tabs) != 2 {
		t.Fatal("did not resume")
	}
}
