package app

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/text"

	"sumi/internal/action"
	"sumi/internal/codec"
	"sumi/internal/i18n"
)

func TestToolbarPreferencesAndRecovery(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	s := openResizeSession(t, a, 1)
	for _, pair := range [][2]string{{"Alt+F11", "toggleMenu"}, {"Ctrl+F11", "toggleToolbar"}, {"Shift+F11", "toggleStatus"}} {
		for _, visible := range []bool{false, true} {
			if err := s.Keys(pair[0]); err != nil {
				t.Fatal(err)
			}
			if err := s.Frame(); err != nil {
				t.Fatal(err)
			}
			if a.checked(pair[1]) != visible {
				t.Fatalf("%v visible=%v: %s", pair, visible, a.message)
			}
		}
	}
	for _, id := range []string{"cancel", "ok"} {
		a.Do("customizeToolbar")
		d := toolDriver(t, a, a.customizePage, 720, 510)
		clickButton(t, d, i18n.T("toolbarClassic"))
		clickButton(t, d, i18n.T(id))
		if a.customizeDialog != nil {
			t.Fatal("still open")
		}
		if slices.Equal(a.settings.Toolbar.Buttons, action.ToolbarClassic()) != (id == "ok") {
			t.Fatal(id, a.settings.Toolbar.Buttons)
		}
	}
	b := newApp()
	b.settingsFile = a.settingsFile
	if err := b.readPreferences(); err != nil || !slices.Equal(b.settings.Toolbar.Buttons, action.ToolbarClassic()) {
		t.Fatal(err, b.settings.Toolbar)
	}
}

func TestMenuDocumentActions(t *testing.T) {
	a := testApp(t)
	tab := a.place("test.go", codec.Decoded{Text: "abc abc\n"})
	defer tab.cancelCount()
	d := tab.doc
	d.SetSelection(text.Range{End: 3})
	a.Do("delete")
	if d.String() != " abc\n" {
		t.Fatal(d.String())
	}
	a.Do("undo")
	a.Do("clearDocument")
	if d.String() != "" {
		t.Fatal(d.String())
	}
	a.Do("undo")
	if d.String() != "abc abc\n" {
		t.Fatal(d.String())
	}
	a.Do("syntaxPlain")
	if !a.checked("syntaxPlain") {
		t.Fatal(tab.lang)
	}
	a.Do("syntaxAuto")
	if tab.lang != "Go" {
		t.Fatal(tab.lang)
	}
	a.Do("toggleReadOnly")
	for _, id := range []string{"delete", "clearDocument", "jsonFormat"} {
		if a.enabled(id) {
			t.Fatal(id)
		}
	}
}
