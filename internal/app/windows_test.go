package app

import (
	"testing"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"

	"sumi/internal/i18n"
	"sumi/internal/store"
)

func TestFindWindowChangesDocumentWithoutReusingOffsets(t *testing.T) {
	a, editor, _ := openText(t, "first one one")
	first := a.current()
	first.doc.SetSelection(text.Range{Start: 6, End: 9})
	a.NewFile()
	second := a.current()
	second.doc.Insert("one one")
	second.doc.SetSelection(text.Range{Start: 0, End: 3})
	a.FirstTab()
	a.Replace()
	editor.Paint()
	if _, ok := roleHit(editor, i18n.T("searchText"), gfx.RoleTextField); ok {
		t.Fatal("find field rendered in editor")
	}
	f := toolDriver(t, a, a.findPage, 540, 360)
	setFindReplacement(t, a, "two")
	a.LastTab()
	f.Paint()
	if first.find.Open || !second.find.Replacing || second.find.Session.Query.String() != "one" || second.find.Session.Replacement.String() != "two" {
		t.Fatal("search did not follow active tab")
	}
	clickButton(t, f, i18n.T("searchReplaceInSelection"))
	if second.doc.String() != "two one" || first.doc.String() != "first one one" {
		t.Fatalf("wrong replacement scope: %q, %q", second.doc.String(), first.doc.String())
	}
	a.removeTab(second)
	if a.findTarget != first || !first.find.Open {
		t.Fatal("window did not return to remaining document")
	}
	a.removeTab(first)
	if a.findTarget != nil || first.find.Open {
		t.Fatal("search survived closing the final document")
	}
}

func TestSettingsWindowGroupsAndEscape(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	editor := openTest(t, a)
	a.OpenSettings()
	editor.Paint()
	if _, ok := findHit(editor, i18n.T("settingsSearch")); ok {
		t.Fatal("settings rendered in editor")
	}
	d := toolDriver(t, a, a.settingsPage, 640, 520)
	clickButton(t, d, i18n.T("settingsEditor"))
	d.Paint()
	if _, ok := roleHit(d, i18n.T("settingTabSize"), gfx.RoleTextField); !ok {
		t.Fatal("editor group missing")
	}
	a.OpenSettings()
	if a.settingsGroup != "settingsEditor" {
		t.Fatal("reopening reset the selected group")
	}
	clickRole(t, d, i18n.T("settingsSearch"), gfx.RoleTextField)
	if err := d.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	if a.settingsOpen {
		t.Fatal("escape left settings open")
	}
}

func TestToolWindowRestoration(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.OpenSettings()
	b := store.WindowBounds{X: 120, Y: 85, Width: 700, Height: 480}
	a.settingsWindow.bounds = b
	*a.numberInputs["fontSize"] = "17"
	a.Do("settingsDone")
	data, err := store.Marshal(a.settings)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := store.Parse(data)
	if err != nil || restored.SettingsWindow != b || restored.FontSize != 17 {
		t.Fatalf("restore %v, %v", restored, err)
	}
	screens := []vapp.Monitor{{Width: 1920, Height: 1080, Scale: 2}}
	if pt := toolOrigin(b, screens); pt == nil || pt.X != 120 || pt.Y != 85 {
		t.Fatal("lost valid origin")
	}
	b.X = 1800
	if toolOrigin(b, screens) != nil {
		t.Fatal("restored off-screen window")
	}
}

func TestToolWindowsWaitForExitDecision(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.current().doc.Insert("changed")
	a.Replace()
	a.OpenSettings()
	a.requestClose(func() { t.Fatal("unexpected exit") })
	a.answerDialog(1)
	if !a.settingsOpen || !a.current().find.Open {
		t.Fatal("cancel closed tools")
	}
	a.requestClose(func() {})
	a.answerDialog(0)
	if a.settingsOpen || a.findTarget != nil || a.current().find.Open {
		t.Fatal("tool survived exit")
	}
}

func TestViewTogglesStayOutOfPreferences(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.OpenSettings()
	a.settingsGroup = "settingsEditor"
	before := a.settings
	for _, r := range a.settingRows() {
		switch r.Name {
		case "wrap", "lineNumbers", "showWhitespace":
			t.Fatalf("duplicate view toggle %s", r.Name)
		}
	}
	for _, id := range []string{"toggleWrap", "toggleLineNumbers", "toggleWhitespace"} {
		a.Do(id)
	}
	if a.settings.Wrap == before.Wrap || a.settings.LineNumbers == before.LineNumbers || a.settings.ShowWhitespace == before.ShowWhitespace || !store.Equal(a.settings, a.lastSettings) {
		t.Fatal("view toggles did not update saved preferences")
	}
}
