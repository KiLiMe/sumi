package store

import (
	"strings"
	"testing"
)

// TestParseKeepsTheDefaultsOfTheFieldsTheFileLeavesOut: a settings file
// names what it changed, not everything.
func TestParseKeepsTheDefaultsOfTheFieldsTheFileLeavesOut(t *testing.T) {
	s, err := Parse([]byte(`{"wrap": true}`))
	if err != nil {
		t.Fatal(err)
	}
	if !s.Wrap {
		t.Error("wrap false, want the file is true")
	}
	if s.FontSize != Default().FontSize || s.TabSize != Default().TabSize {
		t.Errorf("fontSize %v tabSize %d, want the defaults %v and %d", s.FontSize, s.TabSize, Default().FontSize, Default().TabSize)
	}
	if s.FontFamily != "" {
		t.Errorf("fontFamily %q, want the system's empty one", s.FontFamily)
	}
}

// TestParseRefusesWhatIsNotSettings: a file of something else is an error,
// and the app starts on the defaults rather than on a guess.
func TestParseRefusesWhatIsNotSettings(t *testing.T) {
	if _, err := Parse([]byte("not json")); err == nil {
		t.Fatal("no error for a file that is not JSON")
	}
	if _, err := Parse([]byte(`{"fontSize": "big"}`)); err == nil {
		t.Fatal("no error for a field of the wrong type")
	}
}

// TestValidateClampsAndSaysWhatItChanged: the window shows what it can and
// the log says what it changed, so a hand-edited 9000 is not silent.
func TestValidateClampsAndSaysWhatItChanged(t *testing.T) {
	s, notes := Validate(Settings{FontSize: 9000, LineHeight: 0.1, TabSize: 99, Theme: "neon"})
	if s.FontSize != MaxFontSize || s.LineHeight != MinLineHeight || s.TabSize != MaxTabSize || s.Theme != "" {
		t.Fatalf("settings %+v, want the limits", s)
	}
	if len(notes) != 4 {
		t.Fatalf("notes %q, want one per changed field", notes)
	}
	if !strings.HasPrefix(notes[0], "fontSize 9000 → 48") {
		t.Errorf("first note %q, want the fontSize change first", notes[0])
	}
	if _, notes := Validate(Default()); len(notes) != 0 {
		t.Errorf("notes %q for the defaults, want none", notes)
	}
}

// TestValidateTrimsTheFontFamily: a family with spaces around it is the
// same family, and the page does not show the spaces.
func TestValidateTrimsTheFontFamily(t *testing.T) {
	s := Default()
	s.FontFamily = "  Hack  "
	s, notes := Validate(s)
	if s.FontFamily != "Hack" {
		t.Errorf("fontFamily %q, want Hack", s.FontFamily)
	}
	if len(notes) != 0 {
		t.Errorf("notes %q, want none", notes)
	}
}

// TestMarshalParsesBack: what the app writes is what it reads.
func TestMarshalParsesBack(t *testing.T) {
	want := Settings{Wrap: true, FontFamily: "Hack", FontSize: 15, LineHeight: 1.6, TabSize: 2, Theme: "dark", Language: "zh-Hans"}
	data, err := Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("parsed %+v, want %+v", got, want)
	}
	if !strings.HasSuffix(string(data), "\n") {
		t.Error("the file does not end with a newline")
	}
}
