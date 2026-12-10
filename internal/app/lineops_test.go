package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
)

// caret is the app of one Go file, with the caret on the line (0-based) it
// says.
func caret(t *testing.T, text string, line int) *App {
	t.Helper()
	a := newApp()
	a.tabs = []*tab{a.newTab("/notes/list.go", "list.go", codec.Decoded{Text: text})}
	a.active = 0
	a.tabs[0].st.GoTo(editor.Pos{Line: line})
	return a
}

// TestMoveLineTakesTheLineWithIt: the line the caret is on goes up or down,
// and the text of the others stays where it was.
func TestMoveLineTakesTheLineWithIt(t *testing.T) {
	a := caret(t, "alpha\nbeta\ngamma\n", 1)
	a.Do("moveLineUp")
	if got := a.tabs[0].buf.String(); got != "beta\nalpha\ngamma\n" {
		t.Errorf("after moving up the text is %q, want %q", got, "beta\nalpha\ngamma\n")
	}
	a.Do("moveLineDown")
	a.Do("moveLineDown")
	if got := a.tabs[0].buf.String(); got != "alpha\ngamma\nbeta\n" {
		t.Errorf("after moving down the text is %q, want %q", got, "alpha\ngamma\nbeta\n")
	}
}

// TestDuplicateLineCopiesTheLineBelow: the copy goes under the line, and the
// caret stays on the text it was on.
func TestDuplicateLineCopiesTheLineBelow(t *testing.T) {
	a := caret(t, "alpha\nbeta\n", 0)
	a.Do("duplicateLine")
	if got := a.tabs[0].buf.String(); got != "alpha\nalpha\nbeta\n" {
		t.Errorf("the text is %q, want the line copied under itself", got)
	}
}

// TestToggleCommentCommentsTheLine: the Go file's lines comment with the
// scheme's own marker, and a second press takes it off.
func TestToggleCommentCommentsTheLine(t *testing.T) {
	a := caret(t, "alpha\n", 0)
	a.Do("toggleComment")
	once := a.tabs[0].buf.String()
	if !strings.Contains(once, "//") {
		t.Fatalf("the text is %q, want a comment", once)
	}
	a.Do("toggleComment")
	if got := a.tabs[0].buf.String(); got != "alpha\n" {
		t.Errorf("the text is %q after the second press, want the line back", got)
	}
}

// TestLineActionsDoNothingWithoutATab: the menu items of the format menu are
// there with no tab open, and pressing one changes nothing rather than
// failing.
func TestLineActionsDoNothingWithoutATab(t *testing.T) {
	a := newApp()
	for _, id := range []string{"moveLineUp", "moveLineDown", "duplicateLine", "toggleComment"} {
		a.Do(id)
	}
	if tabs := a.view.Tabs.Peek(); len(tabs) != 0 {
		t.Errorf("the actions opened %d tabs, want none", len(tabs))
	}
}
