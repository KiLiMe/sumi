package app

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
)

// noRealSettings points the settings of the app at temporary directories: a
// test that changes a setting must not rewrite the settings of the machine
// that runs it.
func noRealSettings(t *testing.T) {
	t.Helper()
	t.Setenv("AppData", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

// TestToggleLineNumbersAppliesToEveryTabAndKeepsIt: the numbers of the lines
// go from the gutter of every tab at once, and the setting outlives the
// window.
func TestToggleLineNumbersAppliesToEveryTabAndKeepsIt(t *testing.T) {
	noRealSettings(t)
	keep := writeSettings
	defer func() { writeSettings = keep }()
	var written []byte
	writeSettings = func(b []byte) error { written = b; return nil }

	a := newApp()
	a.tabs = []*tab{
		a.newTab("one.go", "one.go", codec.Decoded{Text: "package one\n"}),
		a.newTab("two.go", "two.go", codec.Decoded{Text: "package two\n"}),
	}
	if a.tabs[0].st.LineNumbers != editor.LineNumbersOn {
		t.Fatalf("a new tab has %v, want the numbers on by default", a.tabs[0].st.LineNumbers)
	}

	a.ToggleLineNumbers()
	if a.settings.LineNumbers {
		t.Error("the setting still says the numbers are on")
	}
	for i, tab := range a.tabs {
		if tab.st.LineNumbers != editor.LineNumbersOff {
			t.Errorf("tab %d has %v, want the numbers off", i, tab.st.LineNumbers)
		}
	}
	if written == nil || bytes.Contains(written, []byte(`"lineNumbers": true`)) {
		t.Errorf("the settings written are %q, want lineNumbers false in them", written)
	}

	a.ToggleLineNumbers()
	if !a.settings.LineNumbers || a.tabs[0].st.LineNumbers != editor.LineNumbersOn {
		t.Error("the second toggle does not put the numbers back")
	}
}

// TestToggleWhitespaceDrawsEverySpace: the spaces and tabs are drawn when the
// setting says so, and the selection's alone when it does not.
func TestToggleWhitespaceDrawsEverySpace(t *testing.T) {
	noRealSettings(t)
	keep := writeSettings
	defer func() { writeSettings = keep }()
	writeSettings = func([]byte) error { return nil }

	a := newApp()
	a.tabs = []*tab{a.newTab("one.go", "one.go", codec.Decoded{Text: "\tone\n"})}
	if a.tabs[0].st.Whitespace != editor.WhitespaceSelection {
		t.Fatalf("a new tab has %v, want only the selection's whitespace", a.tabs[0].st.Whitespace)
	}

	a.ToggleWhitespace()
	if !a.settings.ShowWhitespace || a.tabs[0].st.Whitespace != editor.WhitespaceAll {
		t.Errorf("the setting is %v and the tab has %v, want every space drawn",
			a.settings.ShowWhitespace, a.tabs[0].st.Whitespace)
	}
}
