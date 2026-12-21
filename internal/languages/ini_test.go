package languages

import (
	"slices"
	"testing"
)

func TestIsINI(t *testing.T) {
	for _, name := range []string{"INI", "ini", "iNi", "properties", "PROPERTIES"} {
		if !IsINI(name) {
			t.Errorf("language %q was not recognized", name)
		}
	}
	for _, name := range []string{"", "Go", "TOML", " ini", "ini "} {
		if IsINI(name) {
			t.Errorf("language %q was unexpectedly recognized", name)
		}
	}
}

func TestINISectionHeader(t *testing.T) {
	for _, tc := range []struct {
		line  string
		start int
		ok    bool
	}{
		{"[x]", 0, true},
		{"[]", 0, false},
		{"[ ]", 0, true},
		{" \t[中文] \r", 2, true},
		{"\u3000[标题]", 0, true},
		{"[x] ; comment", 0, false},
		{";[x]", 0, false},
		{"[x", 0, false},
		{"", 0, false},
	} {
		start, ok := INISectionHeader(tc.line)
		if start != tc.start || ok != tc.ok {
			t.Errorf("header %q = (%d, %v), want (%d, %v)", tc.line, start, ok, tc.start, tc.ok)
		}
	}
}

func TestINISectionsOffsets(t *testing.T) {
	value := "; comment\r\n \t[中文] \r\nkey=value\r\n[]\r\n[末]\n"
	want := []INISection{
		{Line: 1, Start: len("; comment\r\n \t"), End: len("; comment\r\n \t[中文] \r")},
		{Line: 4, Start: len("; comment\r\n \t[中文] \r\nkey=value\r\n[]\r\n"), End: len(value) - 1},
	}
	if got := INISections(value); !slices.Equal(got, want) {
		t.Fatalf("sections = %+v, want %+v", got, want)
	}
	if got := INISections("\n[]\nkey=value\n"); len(got) != 0 {
		t.Fatalf("unexpected headers %+v", got)
	}
}
