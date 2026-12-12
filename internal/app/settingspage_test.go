package app

import (
	"testing"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
)

// TestStepChangesANumber: an arrow on a number moves it by the step of that
// number, and the ends of the range hold it there.
func TestStepChangesANumber(t *testing.T) {
	cases := []struct {
		name    string
		from    store.Settings
		msg     string
		want    store.Settings
		changed bool
	}{
		{
			name: "font size up",
			from: store.Default(),
			msg:  "fontSize:1",
			want: func() store.Settings {
				s := store.Default()
				s.FontSize = 14
				return s
			}(),
			changed: true,
		},
		{
			name: "font size down",
			from: store.Default(),
			msg:  "fontSize:-1",
			want: func() store.Settings {
				s := store.Default()
				s.FontSize = 12
				return s
			}(),
			changed: true,
		},
		{
			name: "font size at the top",
			from: func() store.Settings {
				s := store.Default()
				s.FontSize = store.MaxFontSize
				return s
			}(),
			msg:     "fontSize:1",
			changed: false,
		},
		{
			name: "tab size at the bottom",
			from: func() store.Settings {
				s := store.Default()
				s.TabSize = store.MinTabSize
				return s
			}(),
			msg:     "tabSize:-1",
			changed: false,
		},
		{
			name: "tab size up",
			from: store.Default(),
			msg:  "tabSize:1",
			want: func() store.Settings {
				s := store.Default()
				s.TabSize = 5
				return s
			}(),
			changed: true,
		},
		{
			name:    "a field no line names",
			from:    store.Default(),
			msg:     "noSuchField:1",
			changed: false,
		},
		{
			name:    "a message that is not a setting",
			from:    store.Default(),
			msg:     "openFile",
			changed: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, changed := changeSettings(c.from, c.msg)
			if changed != c.changed {
				t.Fatalf("changed %v for %q, want %v", changed, c.msg, c.changed)
			}
			if c.changed && got != c.want {
				t.Errorf("settings %+v for %q, want %+v", got, c.msg, c.want)
			}
		})
	}
}

// TestLineHeightStepsInTenths: the line spacing moves in tenths of a line,
// and the settings file says 1.6 rather than 1.5999999.
func TestLineHeightStepsInTenths(t *testing.T) {
	s := store.Default() // 1.5
	s, changed := changeSettings(s, "lineHeight:1")
	if !changed || s.LineHeight != 1.6 {
		t.Errorf("line spacing %v (changed %v) after a press on +, want 1.6", s.LineHeight, changed)
	}
	s, _ = changeSettings(s, "lineHeight:-1")
	s, _ = changeSettings(s, "lineHeight:-1")
	if s.LineHeight != 1.4 {
		t.Errorf("line spacing %v after two presses on −, want 1.4", s.LineHeight)
	}
}

// TestChoiceGoesRound: the last value of a choice leads back to the first,
// as the three appearances do.
func TestChoiceGoesRound(t *testing.T) {
	s := store.Default()
	steps := []string{"light", "dark", ""}
	for _, want := range steps {
		var changed bool
		s, changed = changeSettings(s, "theme:1")
		if !changed || s.Theme != want {
			t.Fatalf("theme %q (changed %v), want %q", s.Theme, changed, want)
		}
	}
	// And the same way back.
	for _, want := range []string{"dark", "light", ""} {
		s, _ = changeSettings(s, "theme:-1")
		if s.Theme != want {
			t.Fatalf("theme %q after a press on ◂, want %q", s.Theme, want)
		}
	}
}

// TestLanguageChoiceStartsWithTheSystems: the choice runs from the system's
// language through the catalogs and back, so that every language the window
// can be in is one press away.
func TestLanguageChoiceStartsWithTheSystems(t *testing.T) {
	choices := append([]string{""}, i18n.Languages()...)
	if len(choices) < 2 {
		t.Skip("no catalog is translated")
	}
	s := store.Default()
	for _, want := range choices[1:] {
		s, _ = changeSettings(s, "language:1")
		if s.Language != want {
			t.Fatalf("language %q after a press on ▸, want %q", s.Language, want)
		}
	}
	// The last choice leads back to the system's language.
	s, _ = changeSettings(s, "language:1")
	if s.Language != "" {
		t.Fatalf("language %q after the last press, want the system's", s.Language)
	}
	s, _ = changeSettings(s, "language:-1")
	if want := choices[len(choices)-1]; s.Language != want {
		t.Fatalf("language %q after a press on ◂, want %q", s.Language, want)
	}
}

// TestToggles: a switch turns over, and a second press turns it back.
func TestToggles(t *testing.T) {
	s := store.Default()
	s, changed := changeSettings(s, "wrap")
	if !changed || !s.Wrap {
		t.Fatalf("wrap %v (changed %v) after a press, want on", s.Wrap, changed)
	}
	s, _ = changeSettings(s, "wrap")
	if s.Wrap {
		t.Fatal("wrap is still on after two presses")
	}
	s, _ = changeSettings(s, "resumeSession")
	if s.ResumeSession {
		t.Fatal("resuming the session is still on: the default is on, so a press turns it off")
	}
}

// TestThePageNamesEveryField: every field of the settings has a line on the
// page, and the line says what the file says.
func TestThePageNamesEveryField(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	page := a.settingsPage()
	names := make([]string, len(page.Rows))
	for i, row := range page.Rows {
		names[i] = row.Name
		if row.Label == "" || row.Label == row.Name {
			t.Errorf("the line of %q is not named in the language of the window: %q", row.Name, row.Label)
		}
	}
	want := []string{"fontFamily", "fontSize", "lineHeight", "tabSize", "theme", "language", "wrap", "lineNumbers", "showWhitespace", "resumeSession", "keepUnsaved", "backupOnSave", "autoSaveMinutes"}
	if len(names) != len(want) {
		t.Fatalf("the page has the lines %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("the page has the lines %v, want %v", names, want)
		}
	}
	if got := page.Rows[1].Value; got != "13" {
		t.Errorf("the size of the text is shown as %q, want 13", got)
	}
	if got := page.Rows[2].Value; got != "1.5" {
		t.Errorf("the line spacing is shown as %q, want 1.5", got)
	}
	if got := page.Rows[4].Value; got == "" {
		t.Error("the appearance is shown as nothing")
	}
	if got := page.Rows[6].Value; got == "" {
		t.Error("wrapping is shown as nothing")
	}
}

// TestChangingASettingReachesTheTabsAndTheFile: a change on the page gives
// every tab the new option and is kept in settings.json.
func TestChangingASettingReachesTheTabsAndTheFile(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	a.tabs = []*tab{a.newTab("/notes/a.txt", "a.txt", codec.Decoded{Text: "a"})}
	if got := a.tabs[0].st.Font.Size; got != store.Default().FontSize {
		t.Fatalf("the text is %v before the change, want %v", got, store.Default().FontSize)
	}
	a.changeSetting("fontSize:1")
	if got := a.tabs[0].st.Font.Size; got != store.Default().FontSize+1 {
		t.Errorf("the text is %v after a press on +, want %v", got, store.Default().FontSize+1)
	}
	data, exists, err := sys.ReadSettings()
	if err != nil || !exists {
		t.Fatalf("settings.json was not written (%v, exists %v)", err, exists)
	}
	s, err := store.Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if s.FontSize != store.Default().FontSize+1 {
		t.Errorf("settings.json says %v, want %v", s.FontSize, store.Default().FontSize+1)
	}
}

// TestPreferencesOpensThePage: the action of the Preferences item opens the
// settings page, and the same action — the page's own button — closes it.
func TestPreferencesOpensThePage(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	if a.state().Settings != nil {
		t.Fatal("the settings page is open before it is asked for")
	}
	a.Do("preferences")
	if a.state().Settings == nil {
		t.Fatal("the settings page did not open")
	}
	a.Do("preferences")
	if a.state().Settings != nil {
		t.Fatal("the settings page is still open after being closed")
	}
}

// TestTheSystemFontFamilyIsTheEmptyOne: the page names the system's
// monospaced font, and settings.json keeps "" for it.
func TestTheSystemFontFamilyIsTheEmptyOne(t *testing.T) {
	if got := fontFamilyName(store.Default()); got != i18n.T("settingSystemMonospace") {
		t.Errorf("the family is shown as %q, want the system's", got)
	}
}

// TestChoosingAFontFamilyReachesTheTabsAndTheFile: stepping the family line
// gives the editor the family and writes it to settings.json. The system's
// choice is ""; the first real choice is the first font the list offers.
func TestChoosingAFontFamilyReachesTheTabsAndTheFile(t *testing.T) {
	if len(fontNames()) == 0 {
		t.Skip("this machine lists no monospaced font")
	}
	noRealSettings(t)
	a := newApp()
	a.tabs = []*tab{a.newTab("/notes/a.txt", "a.txt", codec.Decoded{Text: "a"})}
	first := fontNames()[0]
	a.changeSetting("fontFamily:1")
	if got := a.tabs[0].st.Font.Family; got != first {
		t.Errorf("the text is in %q, want %q", got, first)
	}
	data, _, err := sys.ReadSettings()
	if err != nil {
		t.Fatalf("settings.json was not written: %v", err)
	}
	s, err := store.Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if s.FontFamily != first {
		t.Errorf("settings.json says %q, want %q", s.FontFamily, first)
	}
	a.changeSetting("fontFamily:-1")
	if got := a.tabs[0].st.Font.Family; got != "" {
		t.Errorf("the text is in %q after stepping back, want the system's", got)
	}
}
