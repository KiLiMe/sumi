package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// settingsOf is a page of three lines, one of each kind, as the app builds
// it from settings.json.
func settingsOf() *SettingsPage {
	return &SettingsPage{
		Title: "Settings",
		Rows: []Setting{
			{Name: "fontSize", Label: "Text size", Value: "13", Kind: SettingNumber, Number: NumberSetting{13, 6, 72, 1}},
			{Name: "theme", Label: "Appearance", Value: "System", Kind: SettingChoice, Options: []string{"System", "Dark"}},
			{Name: "wrap", Label: "Wrap long lines", Value: "Off", Kind: SettingSwitch},
		},
		Done:      "Done",
		FileLabel: "Settings file:",
		File:      "/home/me/.config/sumi/settings.json",
	}
}

// TestSettingsPageSaysWhatIsSet: the page names every line, shows what is
// set now, and says where the file is.
func TestSettingsPageSaysWhatIsSet(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Settings: settingsOf()}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	for _, text := range []string{"Settings", "Text size", "Increase", "Decrease", "Appearance", "System", "Wrap long lines", "Done"} {
		if !tt.HasText(text) {
			t.Errorf("texts %q: the page says %q", tt.Texts(), text)
		}
	}
	if !tt.HasText("/home/me/.config/sumi/settings.json") {
		t.Errorf("texts %q: the page says where the settings file is", tt.Texts())
	}
	// The editor under the page is still drawn: what is changed on the page
	// is seen in it as it changes.
	if !tt.HasText("one.go") {
		t.Errorf("texts %q: the tabs are still there under the page", tt.Texts())
	}
}

func TestSettingsControls(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Settings: settingsOf()}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)
	for _, click := range []string{"Increase", "Decrease", "System", "Dark", "Wrap long lines", "Done"} {
		if err := tt.Click(click); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	for _, id := range []string{"setting:fontSize:1", "setting:fontSize:-1", "setting:theme:1", "setting:wrap", "preferences"} {
		if acts.done[id] != 1 {
			t.Errorf("expected %s once, got %v", id, acts.done)
		}
	}
}

// TestNoSettingsPageDrawsNothing: with no page open, none of its words are
// on the window.
func TestNoSettingsPageDrawsNothing(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)
	if tt.HasText("Settings") || tt.HasText("Done") {
		t.Errorf("texts %q: a closed page is drawn", tt.Texts())
	}
}

func TestSettingsEscape(t *testing.T) {
	acts := &recorder{}
	s := State{Settings: settingsOf()}
	tt := ui.NewTester(View(func() State { return s }, acts), 520, 320)
	tt.Key(0, ui.KeyEscape)
	if acts.done["preferences"] != 1 {
		t.Fatalf("escape: %v", acts.done)
	}
}
