package app

import (
	"testing"

	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

// TestEachPrefMovesAndComesBack: every line of the page changes the field it
// names, and changes it back, so that no line is drawn with an arrow that
// does nothing.
func TestEachPrefMovesAndComesBack(t *testing.T) {
	s := store.Default()
	for _, p := range prefs {
		if p.value(s) == "" {
			t.Errorf("%s shows nothing", p.name)
		}
		// A switch is turned over and back; a number and a choice step one way
		// and the other.
		dir := 1
		if p.kind == uiw.SettingSwitch {
			dir = 0
		}
		if !p.change(&s, dir) || !p.change(&s, -dir) {
			t.Errorf("%s does not change and change back", p.name)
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
		if prefByName(c.name).change(&s, c.dir) {
			t.Errorf("%s moved past %v", c.name, c.at)
		}
	}
}
