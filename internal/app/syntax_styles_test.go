package app

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"

	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/sys"
)

func TestSyntaxStyleWindow(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	openTest(t, a)
	a.settings.Theme = "light"
	original := *a.syntaxStyles()
	a.customizeSyntax()
	a.syntaxDialog.Styles.Styles[languages.Keyword].Italic = true
	a.closeSyntax()
	if *a.syntaxStyles() != original {
		t.Fatal("cancel changed styles")
	}
	a.customizeSyntax()
	driver := toolDriver(t, a, a.syntaxPage, 620, 530)
	clickRole(t, driver, i18n.T("syntaxShowCommon"), gfx.RoleCheckbox)
	clickRole(t, driver, i18n.T("syntaxShowRecent"), gfx.RoleCheckbox)
	style := &a.syntaxDialog.Styles.Styles[languages.Keyword]
	style.Color = gfx.RGB(12, 34, 56)
	clickButton(t, driver, i18n.T("syntaxStyleReset"))
	if *style != original[languages.Keyword] {
		t.Fatal("reset failed")
	}
	style.Color = gfx.RGB(12, 34, 56)
	clickRole(t, driver, i18n.T("syntaxItalic"), gfx.RoleCheckbox)
	if !style.Italic {
		t.Fatal("keyword italic")
	}

	clickButton(t, driver, i18n.T("ok"))
	if a.syntaxDialog != nil {
		t.Fatal("still open")
	}
	for _, name := range []string{"Go", "JSON", "Go"} {
		a.SelectSyntax(name)
	}
	b := newApp()
	b.settingsFile = a.settingsFile
	b.settings.Theme = "light"
	if b.syntaxStyles()[languages.Keyword] != *style {
		t.Fatal("style lost")
	}
	common, recent := b.SyntaxGroups()
	if len(common) != 0 || !slices.Equal(recent, []string{"Go", "JSON"}) {
		t.Fatal(common, recent)
	}
	b.settings.Theme = "dark"
	if b.syntaxStyles()[languages.Keyword] == *style {
		t.Fatal("shared themes")
	}
}

func TestSyntaxInvalidPreferences(t *testing.T) {
	a := testApp(t)
	path := a.configPath(syntaxFile)
	if err := sys.WriteConfig(path, []byte("{")); err != nil {
		t.Fatal(err)
	}
	a.NewFile()
	openTest(t, a)
	a.SelectSyntax("Go")
	data, _, err := sys.ReadConfig(path)
	if err != nil || string(data) != "{" || !a.syntaxStyles()[languages.Comment].Italic {
		t.Fatal(string(data), err)
	}
}
