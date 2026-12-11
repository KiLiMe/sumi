package app

import (
	"testing"

	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

// languages is what the settings offer besides the system's own.
var languages = []string{"zh-Hans", "en"}

// TestEachPrefMovesAndComesBack: every line of the page changes the field it
// names, and changes it back, so that no line is drawn with an arrow that
// does nothing.
func TestEachPrefMovesAndComesBack(t *testing.T) {
	s := store.Default()
	for _, p := range prefs {
		if p.value(s) == "" {
			t.Errorf("%s shows nothing", p.name)
		}
		switch p.kind {
		case uiw.SettingSwitch:
			if p.toggle == nil || !p.toggle(&s) || !p.toggle(&s) {
				t.Errorf("%s does not turn over", p.name)
			}
		case uiw.SettingNumber, uiw.SettingChoice:
			if p.step == nil || !p.step(&s, 1, languages) || !p.step(&s, -1, languages) {
				t.Errorf("%s does not step both ways", p.name)
			}
		case uiw.SettingSelect:
			if p.set == nil || !p.set(&s, "monospace") || !p.set(&s, p.value(store.Default())) {
				t.Errorf("%s does not choose and come back", p.name)
			}
		}
	}
}

// TestNumbersHoldAtTheirEnds: an arrow pressed past the end of a range
// changes nothing, which is how the page knows not to write the file.
func TestNumbersHoldAtTheirEnds(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(*store.Settings, float32)
		at   float32
		dir  int
	}{
		{"fontSize", func(s *store.Settings, v float32) { s.FontSize = v }, store.MaxFontSize, 1},
		{"fontSize", func(s *store.Settings, v float32) { s.FontSize = v }, store.MinFontSize, -1},
		{"lineHeight", func(s *store.Settings, v float32) { s.LineHeight = v }, store.MaxLineHeight, 1},
		{"lineHeight", func(s *store.Settings, v float32) { s.LineHeight = v }, store.MinLineHeight, -1},
	} {
		s := store.Default()
		c.set(&s, c.at)
		if prefByName(c.name).step(&s, c.dir, nil) {
			t.Errorf("%s moved past %v", c.name, c.at)
		}
	}
}
