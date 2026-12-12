package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/store"
)

// TestLongestLine: a line is what lies between two breaks, so the measure is
// of the longest of them whatever the text ends with, and a line that runs
// across the chunks the buffer reads by is counted whole.
func TestLongestLine(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		want int
	}{
		{"empty", "", 0},
		{"one line", "abc", 3},
		{"no break at the end", "a\nbbb", 3},
		{"break at the end", "aa\nbbbb\n", 4},
		{"blank lines", "\n\n", 0},
		{"across chunks", strings.Repeat("x", 5000) + "\n" + strings.Repeat("y", 6000), 6000},
		{"long first line", strings.Repeat("z", 9000) + "\nshort\n", 9000},
	} {
		if got := longestLine(editor.NewBuffer(tc.text)); got != tc.want {
			t.Errorf("%s: longestLine = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// TestALongLineIsReadWithoutHighlighting: a text with a line past
// highlightLineLimit is laid out plainly, since a whole line is painted on
// every frame — and the tab keeps naming the scheme it would be read with, so
// that the bar says "unlit" rather than "plain text".
func TestALongLineIsReadWithoutHighlighting(t *testing.T) {
	text := strings.Repeat("a", highlightLineLimit+1) + "\n"
	a := &App{settings: store.Default()}
	tab := a.newTab("big.js", "big.js", codec.Decoded{Text: text})

	if l := tab.buf.Language(); l != nil {
		t.Errorf("the buffer reads %s, want no scheme", l.Name)
	}
	if tab.lang == "" {
		t.Error("the tab names no scheme, want the one the bar shows beside the word unlit")
	}
	if !tab.unlit {
		t.Error("the tab does not mark its text as unlit")
	}
	if tab.st.ReadOnly {
		t.Error("a line of 128 KB is drawn plainly, not made read-only")
	}
	if a.message != "" {
		t.Errorf("the bar says %q, want nothing: the scheme cell carries the word", a.message)
	}
}

// TestAVeryLongLineIsReadOnly: a line past readOnlyLineLimit is not edited
// either, and the window says so in the bar rather than leaving the user to
// type into a text that swallows it.
func TestAVeryLongLineIsReadOnly(t *testing.T) {
	text := strings.Repeat("a", readOnlyLineLimit+1)
	a := &App{settings: store.Default()}
	tab := a.newTab("big.js", "big.js", codec.Decoded{Text: text})

	if !tab.st.ReadOnly {
		t.Error("the tab is editable, want it read-only")
	}
	if !tab.unlit {
		t.Error("a read-only text is not highlighted either")
	}
	if a.message == "" {
		t.Error("the bar says nothing, want a word about the line that made it read-only")
	}
}

// TestAShortTextIsReadAsBefore: the thresholds change nothing for a text whose
// lines are ordinary ones.
func TestAShortTextIsReadAsBefore(t *testing.T) {
	a := &App{settings: store.Default()}
	tab := a.newTab("main.go", "main.go", codec.Decoded{Text: "package main\n"})

	if l := tab.buf.Language(); l == nil || l.Name != "Go" {
		t.Errorf("the buffer reads %v, want the Go scheme", l)
	}
	if tab.lang != "Go" {
		t.Errorf("the tab names %q, want Go", tab.lang)
	}
	if tab.unlit || tab.st.ReadOnly {
		t.Error("an ordinary text is neither unlit nor read-only")
	}
}

// TestOpeningALongLinedFileSaysItIsReadOnly: the file is opened down the same
// path as any other, and the word about its line outlives the open rather than
// being cleared with the last message on the way in.
func TestOpeningALongLinedFileSaysItIsReadOnly(t *testing.T) {
	noRealSettings(t)
	path := filepath.Join(t.TempDir(), "one-line.json")
	text := `{"line":"` + strings.Repeat("x", readOnlyLineLimit) + `"}`
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := newApp()
	a.open(path)

	if len(a.tabs) != 1 {
		t.Fatalf("the window holds %v, want one tab", titlesOf(a))
	}
	tab := a.tabs[0]
	if !tab.st.ReadOnly {
		t.Error("the tab is editable, want it read-only")
	}
	if a.message == "" {
		t.Error("the bar says nothing, want a word about the line that made it read-only")
	}
}

// TestAFilledFileWithALongLineIsReadOnly: a file big enough to arrive in the
// background lands under the same rules as one read on the way in.
func TestAFilledFileWithALongLineIsReadOnly(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	tab := a.place("big.js", codec.Decoded{})
	tab.loading = true
	version := tab.buf.Version()

	a.fill(tab, version, codec.Decoded{Text: strings.Repeat("a", readOnlyLineLimit+1), Encoding: codec.UTF8}, nil)

	if !tab.st.ReadOnly {
		t.Error("the filled tab is editable, want it read-only")
	}
	if !tab.unlit || tab.lang == "" {
		t.Errorf("scheme %q unlit %v, want a named scheme that is not lit", tab.lang, tab.unlit)
	}
}

// TestALongLineOfPlainTextIsNotCalledUnlit: a file with no scheme has nothing
// to leave unlit, so the bar names it plain text and stops there, while the
// line still makes the text read-only.
func TestALongLineOfPlainTextIsNotCalledUnlit(t *testing.T) {
	a := &App{settings: store.Default()}
	tab := a.newTab("notes.log", "notes.log", codec.Decoded{Text: strings.Repeat("a", readOnlyLineLimit+1)})

	if tab.lang != "" {
		t.Errorf("the tab names %q, want no scheme", tab.lang)
	}
	if tab.unlit {
		t.Error("a text with no scheme is not called unlit")
	}
	if !tab.st.ReadOnly {
		t.Error("the tab is editable, want it read-only")
	}
}
