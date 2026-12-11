package app

import (
	"testing"

	"github.com/egoist/mygo"

	"sumi/internal/codec"
)

// checkedLanguage is the scheme the language menu shows as chosen.
func checkedLanguage(m *mygo.MenuItem) string {
	for _, it := range m.Submenu {
		if it.Checked {
			return it.Label
		}
	}
	return ""
}

// TestLanguageMenuFollowsTheTabInFront: the menu marks the scheme the tab
// in front is read with, and choosing one changes the tab and the mark.
func TestLanguageMenuFollowsTheTabInFront(t *testing.T) {
	a := newApp()
	a.tabs = []*tab{a.newTab("main.go", "main.go", codec.Decoded{Text: "package main\n"})}
	a.active = 0
	if got := checkedLanguage(a.languageMenu()); got != "Go" {
		t.Fatalf("the menu marks %q, want Go", got)
	}

	a.SetLanguage("Python")
	if got := a.tabs[0].buf.Language().Name; got != "Python" {
		t.Errorf("the tab is read with %q, want Python", got)
	}
	if got := checkedLanguage(a.languageMenu()); got != "Python" {
		t.Errorf("the menu marks %q, want Python", got)
	}

	a.SetLanguage("")
	if got := a.tabs[0].buf.Language(); got != nil {
		t.Errorf("plain text is no scheme, got %q", got.Name)
	}
}

// TestChosenSchemeOutlivesAnotherName: a scheme picked in the menu is the
// tab's, so saving the tab as a .txt does not drop it.
func TestChosenSchemeOutlivesAnotherName(t *testing.T) {
	a := newApp()
	a.tabs = []*tab{a.newTab("", "untitled", codec.Decoded{Text: "package main\n"})}
	a.active = 0
	a.SetLanguage("Go")
	if !a.tabs[0].langChosen {
		t.Fatal("picking a scheme marks it as the tab's")
	}
}

// TestINIIsItsOwnLanguage: .ini is INI, not the TOML mygo aliases it to,
// and the menu marks it as the scheme of the tab.
func TestINIIsItsOwnLanguage(t *testing.T) {
	a := newApp()
	a.tabs = []*tab{a.newTab("/notes/settings.ini", "settings.ini", codec.Decoded{Text: "[main]\nname = sumi\n; note\n"})}
	a.active = 0
	if got := a.tabs[0].buf.Language(); got == nil || got.Name != "INI" {
		t.Fatalf("the tab is read with %v, want INI", got)
	}
	if got := a.languageName(); got != "INI" {
		t.Errorf("the bar names %q, want INI", got)
	}
	if got := checkedLanguage(a.languageMenu()); got != "INI" {
		t.Errorf("the menu marks %q, want INI", got)
	}
	a.SetLanguage("TOML")
	if got := a.tabs[0].buf.Language().Name; got != "TOML" {
		t.Errorf("the tab is read with %q after TOML, want TOML", got)
	}
}
