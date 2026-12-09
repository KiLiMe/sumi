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
			{Name: "fontSize", Label: "Text size", Value: "13", Kind: SettingNumber},
			{Name: "theme", Label: "Appearance", Value: "System", Kind: SettingChoice},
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

	for _, text := range []string{"Settings", "Text size", "13", "Appearance", "System", "Wrap long lines", "Off", "Done"} {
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

// TestSettingsArrowsSendTheChange: each arrow sends its line and direction,
// and the button that closes the page sends the action that opened it.
func TestSettingsArrowsSendTheChange(t *testing.T) {
	acts := &recorder{}
	s := State{Tabs: []Tab{tabOf("one.go", "package one\n")}, Settings: settingsOf()}
	tt := ui.NewTester(View(func() State { return s }, acts), 900, 600)

	for _, click := range []string{"Text size ◂", "Text size ▸", "Appearance ▸", "Wrap long lines", "Done"} {
		if err := tt.Click(click); err != nil {
			t.Fatalf("clicking %q: %v (texts %q)", click, err, tt.Texts())
		}
	}
	want := map[string]int{
		"settingStep:fontSize:-1": 1,
		"settingStep:fontSize:1":  1,
		"settingChoose:theme:1":   1,
		"settingToggle:wrap":      1,
		"preferences":             1,
	}
	for id, n := range want {
		if acts.done[id] != n {
			t.Errorf("%q was sent %d times, want %d (sent %v)", id, acts.done[id], n, acts.done)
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
