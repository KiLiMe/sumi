package app

import (
	"testing"

	"github.com/vivaui/viva/gfx"

	"sumi/internal/codec"
	"sumi/internal/i18n"
)

func TestSyntaxPicker(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	main := openTest(t, a)
	clickButton(t, main, i18n.T("statusNoLanguage"))
	if a.syntaxDialog == nil {
		t.Fatal("status")
	}
	d := toolDriver(t, a, a.syntaxPage, 340, 440)
	if err := d.Type(".md"); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if v, ok := a.syntaxDialog.Choice(); !ok || v != "Markdown" {
		t.Fatal(v, ok)
	}
	clickRole(t, d, i18n.T("syntaxDefault"), gfx.RoleCheckbox)
	clickRole(t, d, i18n.T("syntaxAuto"), gfx.RoleCheckbox)
	clickButton(t, d, i18n.T("ok"))
	if a.syntaxDialog != nil || a.current().lang != "Markdown" {
		t.Fatal(a.message)
	}
	b := newApp()
	b.settingsFile = a.settingsFile
	if err := b.readPreferences(); err != nil {
		t.Fatal(err)
	}
	b.NewFile()
	if b.current().lang != "Markdown" || b.settings.AutoSyntax || b.settings.SyntaxUses["Markdown"] != 1 {
		t.Fatal(b.settings)
	}
	if b.newTab("x.go", "x.go", codec.Decoded{}).lang != "Markdown" {
		t.Fatal("auto off")
	}
	b.settings.AutoSyntax = true
	if b.newTab("x.go", "x.go", codec.Decoded{}).lang != "Go" {
		t.Fatal("auto on")
	}
}

func TestSyntaxKeyboardAndDoubleClick(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	openTest(t, a)
	a.SetLanguage("YAML")
	a.Do("language")
	d := toolDriver(t, a, a.syntaxPage, 310, 300)
	d.Paint()
	for range 6 {
		d.Advance(16000000)
		d.Paint()
	}
	if _, ok := findHit(d, "YAML"); !ok {
		t.Fatal("current item not visible")
	}
	d.Key(gfx.KeyEscape, 0)
	d.Paint()
	if a.syntaxDialog != nil || a.current().lang != "YAML" {
		t.Fatal("escape")
	}
	a.Do("language")
	d = toolDriver(t, a, a.syntaxPage, 340, 440)
	d.Type("js")
	d.Paint()
	d.Key(gfx.KeyDown, 0)
	d.Paint()
	if name, _ := a.syntaxDialog.Choice(); name != "JSON" {
		t.Fatal(name)
	}
	d.Key(gfx.KeyEnter, 0)
	d.Paint()
	if a.syntaxDialog != nil || a.current().lang != "JSON" {
		t.Fatal("enter", a.current().lang)
	}
	a.Do("language")
	d = toolDriver(t, a, a.syntaxPage, 340, 440)
	r, ok := findHit(d, "Go")
	if !ok {
		t.Fatal("Go")
	}
	d.DoubleClick(r.X+24, r.Y+10)
	d.Paint()
	if a.syntaxDialog != nil || a.current().lang != "Go" {
		t.Fatal("double click", a.current().lang)
	}
	a.Do("language")
	a.NewFile()
	if a.syntaxDialog != nil {
		t.Fatal("stale dialog")
	}
}

func TestSyntaxPlainSession(t *testing.T) {
	a, _, _ := openText(t, "package main")
	tab := a.current()
	tab.path = "main.go"
	a.SetLanguage("")
	files, _ := a.sessionFiles()
	if len(files) != 1 {
		t.Fatal(files)
	}
	restored := a.newTab(tab.path, "main.go", codec.Decoded{})
	a.restoreTab(restored, files[0])
	if !restored.langChosen || restored.lang != "" {
		t.Fatal(restored.lang)
	}
}

func TestSyntaxMenuAndGroups(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	main := openTest(t, a)
	for _, key := range []string{"viewMenu", "language"} {
		r, ok := findHit(main, i18n.T(key))
		if !ok {
			t.Fatal(key)
		}
		if err := main.Click(r.X+r.Width/2, r.Y+r.Height/2); err != nil {
			t.Fatal(err)
		}
		main.Paint()
	}
	if a.syntaxDialog == nil {
		t.Fatal("view menu")
	}
	d := toolDriver(t, a, a.syntaxPage, 340, 440)
	clickButton(t, d, i18n.T("syntaxCommon"))
	d.Paint()
	clickButton(t, d, "C")
	d.Paint()
	clickButton(t, d, "C++")
	clickButton(t, d, i18n.T("ok"))
	if a.current().lang != "C++" {
		t.Fatal(a.current().lang)
	}
	a.Do("language")
	d = toolDriver(t, a, a.syntaxPage, 340, 440)
	if _, ok := findHit(d, "C++"); !ok {
		t.Fatal("frequent")
	}
	d.Type("no-such-scheme")
	d.Paint()
	d.Key(gfx.KeyEnter, 0)
	d.Paint()
	if a.syntaxDialog == nil {
		t.Fatal("accepted empty results")
	}
}

func TestAutoSyntaxJSONLines(t *testing.T) {
	a := testApp(t)
	for _, name := range []string{"events.jsonl", "events.JSONL", "events.ndjson"} {
		tab := a.newTab(name, name, codec.Decoded{Text: "{\"id\":1}\n{\"id\":2}\n"})
		if tab.lang != "JSON" || tab.unlit {
			t.Errorf("%s: language %q, unlit %v", name, tab.lang, tab.unlit)
		}
	}
}
