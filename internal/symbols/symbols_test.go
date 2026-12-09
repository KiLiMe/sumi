package symbols

import (
	"strings"
	"testing"
)

// names is the names of the symbols, in the order they come.
func names(syms []Symbol) []string {
	out := make([]string, len(syms))
	for i, s := range syms {
		out[i] = s.Name
	}
	return out
}

// TestGoListsWhatTheFileDeclares: functions, methods, types, variables and
// constants, in the order of the text, with the line each starts on.
func TestGoListsWhatTheFileDeclares(t *testing.T) {
	text := `package p

import "fmt"

// A doc comment names nothing.
const answer = 42

var x, y int

type Point struct {
	X, Y int
}

type List[T any] struct{ items []T }

func (l *List[T]) Add(v T) {}

func Open(path string) error {
	fmt.Print(path, answer, x, y)
	return nil
}

func (p Point) String() string { return "" }
`
	got := Of("Go", text)
	want := []struct {
		name string
		kind Kind
		line int
	}{
		{"answer", Value, 5},
		{"x", Value, 7},
		{"y", Value, 7},
		{"Point", Type, 9},
		{"List", Type, 13},
		{"List.Add", Func, 15},
		{"Open", Func, 17},
		{"Point.String", Func, 22},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", names(got), want)
	}
	for i, w := range want {
		if got[i].Name != w.name || got[i].Kind != w.kind || got[i].Line != w.line {
			t.Errorf("symbol %d is %q %s on line %d, want %q %s on line %d",
				i, got[i].Name, got[i].Kind, got[i].Line, w.name, w.kind, w.line)
		}
	}
}

// TestGoKeepsWhatParses: a half-written file still lists its declarations,
// which is what a text under the cursor usually is.
func TestGoKeepsWhatParses(t *testing.T) {
	text := "package p\n\nfunc Open() {}\n\nfunc Broken( {\n"
	got := names(Of("Go", text))
	if len(got) != 2 || got[0] != "Open" || got[1] != "Broken" {
		t.Errorf("got %v, want both declarations of the broken text", got)
	}
}

// TestGoSkipsTheBlankName: _ is a name the file does not keep.
func TestGoSkipsTheBlankName(t *testing.T) {
	if got := names(Of("Go", "package p\n\nvar _ = 1\n")); len(got) != 0 {
		t.Errorf("got %v, want nothing for a blank name", got)
	}
}

// TestMarkdownListsHeadings: the headings of a text laid out as Markdown,
// with the number signs taken off, and not the comments of fenced code.
func TestMarkdownListsHeadings(t *testing.T) {
	text := `# Overview

Text.

## One, a heading ##

<!--
### Not a heading: it is in a comment.
-->

` + "```sh\n# a comment, not a heading\n```\n" + `
#hashtag is not a heading

### Level three

C # is a name, not a heading's end

#### Deep
`
	got := Of("Markdown", text)
	want := []string{"Overview", "One, a heading", "Level three", "Deep"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", names(got), want)
	}
	for i := range want {
		if got[i].Name != want[i] || got[i].Kind != Heading {
			t.Errorf("heading %d is %q %s, want %q heading", i, got[i].Name, got[i].Kind, want[i])
		}
	}
	if got[0].Line != 0 || got[1].Line != 4 {
		t.Errorf("headings are on the lines %d and %d, want 0 and 4", got[0].Line, got[1].Line)
	}
}

// TestOfKnowsTheLanguagesItReads: a text of a language this package does not
// read lists nothing, rather than guessing.
func TestOfKnowsTheLanguagesItReads(t *testing.T) {
	for _, lang := range []string{"", "Python", "JSON"} {
		if got := Of(lang, "func Open() {}\n# A heading\n"); len(got) != 0 {
			t.Errorf("%q listed %v, want nothing", lang, names(got))
		}
	}
	if got := Of("go", "package p\nfunc Open() {}\n"); len(got) != 1 {
		t.Errorf("the scheme's name in lower case listed %v, want Open", names(got))
	}
}

// TestLimitHoldsTheList: a text with more symbols than the palette can use
// lists the first of them and stops.
func TestLimitHoldsTheList(t *testing.T) {
	var b strings.Builder
	b.WriteString("package p\n")
	for i := 0; i < Limit+20; i++ {
		b.WriteString("func F")
		b.WriteString(strings.Repeat("x", i%3))
		b.WriteString("() {}\n")
	}
	if got := Of("Go", b.String()); len(got) != Limit {
		t.Errorf("got %d symbols, want %d", len(got), Limit)
	}
}

// TestSizeLimitStopsTheParse: a file bigger than the limit is not parsed as
// the palette opens.
func TestSizeLimitStopsTheParse(t *testing.T) {
	text := "package p\n" + strings.Repeat("// a comment line\n", SizeLimit/17+1) + "func Open() {}\n"
	if len(text) <= SizeLimit {
		t.Fatalf("the text is %d bytes, which does not pass the limit", len(text))
	}
	if got := Of("Go", text); got != nil {
		t.Errorf("a text past the limit listed %v, want nothing", names(got))
	}
}
