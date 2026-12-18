package search

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/text"
)

// sessionFixture is a session searching an editor whose text is value.
func sessionFixture(value, query string, options Options) (*Session, *text.Editor) {
	session := &Session{Options: options}
	session.Query.Insert(query)
	editor := text.NewEditor(value)
	editor.SetSelection(text.Range{})
	session.Update(editor.String())
	return session, editor
}

func selected(editor *text.Editor) string {
	selection := editor.Selection()
	return editor.String()[editor.ByteOffset(selection.Start):editor.ByteOffset(selection.End)]
}

func TestSessionUpdateSearchesOnlyWhenSomethingChanged(t *testing.T) {
	session, editor := sessionFixture("a b a", "a", Options{CaseSensitive: true})
	if got := len(session.Matches()); got != 2 {
		t.Fatalf("%d matches", got)
	}
	if session.Update(editor.String()) {
		t.Fatal("Update searched again for nothing")
	}
	session.Options.WholeWord = true
	if !session.Update(editor.String()) {
		t.Fatal("a changed option did not search again")
	}
	session.Query.Insert("x")
	if !session.Update(editor.String()) || len(session.Matches()) != 0 {
		t.Fatalf("a changed query kept %d matches", len(session.Matches()))
	}
	editor.Insert("ax ")
	session.Query.SetSelection(text.Range{Start: 0, End: 2})
	session.Query.Insert("ax")
	if !session.Update(editor.String()) || len(session.Matches()) != 1 {
		t.Fatalf("changed text gave %d matches", len(session.Matches()))
	}
	var allocated = testing.AllocsPerRun(100, func() { session.Update(editor.String()) })
	if allocated != 0 {
		t.Fatalf("an unchanged Update allocated %v times", allocated)
	}
}

func TestSessionUpdateRespectsScope(t *testing.T) {
	session, editor := sessionFixture("a b a b a", "a", Options{CaseSensitive: true})
	if got := len(session.Matches()); got != 3 {
		t.Fatalf("%d matches", got)
	}
	session.Scoped, session.Scope = true, Match{Start: 4, End: 9}
	session.Update(editor.String())
	if got := len(session.Matches()); got != 2 {
		t.Fatalf("scoped matches %d, want 2", got)
	}
	// A match crossing the scope boundary is not wholly inside it.
	session.Query.SetSelection(text.Range{Start: 0, End: session.Query.RuneCount()})
	session.Query.Insert("b a")
	session.Update(editor.String())
	if got := len(session.Matches()); got != 1 {
		t.Fatalf("boundary match kept %d matches", got)
	}
	// Many matches before the scope do not use up the match limit.
	long := strings.Repeat("a ", 6000) + "a"
	far, farEditor := sessionFixture(long, "a", Options{CaseSensitive: true})
	far.Scoped, far.Scope = true, Match{Start: len(long) - 1, End: len(long)}
	far.Update(farEditor.String())
	if got := len(far.Matches()); got != 1 || far.Truncated() {
		t.Fatalf("scoped matches at the end %d truncated %v", got, far.Truncated())
	}
}

func TestSessionStepWrapsAndCounts(t *testing.T) {
	session, editor := sessionFixture("one two one two one", "one", Options{CaseSensitive: true})
	if !session.Seek(editor, true) || editor.Selection() != (text.Range{Start: 0, End: 3}) {
		t.Fatalf("Seek selected %+v", editor.Selection())
	}
	if current, total := session.Position(editor); current != 1 || total != 3 {
		t.Fatalf("position %d of %d", current, total)
	}
	for _, want := range []struct {
		start   int
		wrapped bool
	}{{8, false}, {16, false}, {0, true}, {8, false}} {
		moved, wrapped := session.Step(editor, true, true)
		if !moved || editor.Selection().Start != want.start || wrapped != want.wrapped {
			t.Fatalf("forward went to %d wrapped %v, want %d %v", editor.Selection().Start, wrapped, want.start, want.wrapped)
		}
	}
	for _, want := range []struct {
		start   int
		wrapped bool
	}{{0, false}, {16, true}, {8, false}} {
		moved, wrapped := session.Step(editor, false, true)
		if !moved || editor.Selection().Start != want.start || wrapped != want.wrapped {
			t.Fatalf("backward went to %d wrapped %v, want %d %v", editor.Selection().Start, wrapped, want.start, want.wrapped)
		}
	}
	// Without wrap, the search stops at the ends.
	editor.SetSelection(text.Range{Start: 16, End: 19})
	if moved, _ := session.Step(editor, true, false); moved {
		t.Fatal("forward stepped past the end with wrap off")
	}
	editor.SetSelection(text.Range{Start: 0, End: 3})
	if moved, _ := session.Step(editor, false, false); moved {
		t.Fatal("backward stepped past the start with wrap off")
	}
	editor.SetSelection(text.Range{Start: 5, End: 5})
	if current, _ := session.Position(editor); current != 0 {
		t.Fatalf("a caret between matches is on match %d", current)
	}
	session.Step(editor, true, true)
	if editor.Selection().Start != 8 {
		t.Fatalf("Step from between went to %d", editor.Selection().Start)
	}
	empty, editor2 := sessionFixture("abc", "zzz", Options{})
	if moved, _ := empty.Step(editor2, true, true); moved || empty.Seek(editor2, true) {
		t.Fatal("stepped to a match that is not there")
	}
	// Positions are runes in the editor, not bytes.
	wide, editor3 := sessionFixture("中文 文字 文", "文", Options{})
	wide.Step(editor3, true, true)
	if editor3.Selection() != (text.Range{Start: 1, End: 2}) {
		t.Fatalf("selection %+v is not rune indexed", editor3.Selection())
	}
}

func TestSessionStepZeroLengthMatches(t *testing.T) {
	session, editor := sessionFixture("a\nb\nc", "^", Options{CaseSensitive: true, Regexp: true})
	if len(session.Matches()) != 3 {
		t.Fatalf("%d matches", len(session.Matches()))
	}
	if !session.Seek(editor, true) || editor.Selection() != (text.Range{Start: 0, End: 0}) {
		t.Fatalf("Seek zero-length: selection %+v", editor.Selection())
	}
	moved, wrapped := session.Step(editor, true, true)
	if !moved || wrapped || editor.Selection() != (text.Range{Start: 2, End: 2}) {
		t.Fatalf("second zero-length match: moved %v wrapped %v selection %+v", moved, wrapped, editor.Selection())
	}
	// The next step must leave the match it is on, not stay on it.
	moved, _ = session.Step(editor, true, true)
	if !moved || editor.Selection() != (text.Range{Start: 4, End: 4}) {
		t.Fatalf("third zero-length match: selection %+v", editor.Selection())
	}
}

func TestSessionSeekWithoutWrap(t *testing.T) {
	session, editor := sessionFixture("a b a", "a", Options{CaseSensitive: true})
	editor.SetSelection(text.Range{Start: 5, End: 5})
	if session.Seek(editor, false) {
		t.Fatal("Seek wrapped with wrap off")
	}
	if !session.Seek(editor, true) || editor.Selection() != (text.Range{Start: 0, End: 1}) {
		t.Fatalf("Seek with wrap gave %+v", editor.Selection())
	}
	editor.SetSelection(text.Range{Start: 2, End: 2})
	if !session.Seek(editor, true) || editor.Selection() != (text.Range{Start: 4, End: 5}) {
		t.Fatalf("Seek from between gave %+v", editor.Selection())
	}
}

func TestSessionReplaceCurrentGoesOnToTheNext(t *testing.T) {
	session, editor := sessionFixture("cat sat cat", "cat", Options{CaseSensitive: true})
	session.Replacement.Insert("dog")
	session.Seek(editor, true)
	if replaced, _, _ := session.ReplaceCurrent(editor, true); !replaced {
		t.Fatal("did not replace")
	}
	if got := editor.String(); got != "dog sat cat" || selected(editor) != "cat" || editor.Selection().Start != 8 {
		t.Fatalf("after one replacement: %q with %q selected at %d", got, selected(editor), editor.Selection().Start)
	}
	if replaced, _, _ := session.ReplaceCurrent(editor, true); !replaced || editor.String() != "dog sat dog" {
		t.Fatalf("second replacement gave %q", editor.String())
	}
	// With no match left, the button replaces nothing.
	if replaced, _, _ := session.ReplaceCurrent(editor, true); replaced || editor.String() != "dog sat dog" {
		t.Fatalf("replaced with no match: %q", editor.String())
	}
	for range 2 {
		if !editor.Undo() {
			t.Fatal("each replacement is an undo unit")
		}
	}
	if editor.String() != "cat sat cat" {
		t.Fatalf("two undos gave %q", editor.String())
	}
}

func TestSessionReplaceCurrentOutsideAMatchOnlyMoves(t *testing.T) {
	session, editor := sessionFixture("a b a", "a", Options{CaseSensitive: true})
	session.Replacement.Insert("x")
	editor.SetSelection(text.Range{Start: 2, End: 3})
	if replaced, _, _ := session.ReplaceCurrent(editor, true); replaced {
		t.Fatal("replaced text that is not a match")
	}
	if editor.String() != "a b a" || editor.Selection() != (text.Range{Start: 4, End: 5}) {
		t.Fatalf("%q with selection %+v", editor.String(), editor.Selection())
	}
}

func TestSessionReplaceWithGroupsAndOverlappingGrowth(t *testing.T) {
	session, editor := sessionFixture("k1=v1 k2=v2", `(\w+)=(\w+)`, Options{CaseSensitive: true, Regexp: true})
	session.Replacement.Insert("$2:$1")
	session.Seek(editor, true)
	session.ReplaceCurrent(editor, true)
	if editor.String() != "v1:k1 k2=v2" {
		t.Fatalf("groups gave %q", editor.String())
	}
	if count, _ := session.ReplaceAll(editor); count != 1 || editor.String() != "v1:k1 v2:k2" {
		t.Fatalf("ReplaceAll gave %d, %q", count, editor.String())
	}
}

func TestSessionReplaceAllIsOneUndoUnit(t *testing.T) {
	original := "x one\nx two\nx three\nand x\n"
	session, editor := sessionFixture(original, "x", Options{CaseSensitive: true, WholeWord: true})
	session.Replacement.Insert("yy")
	editor.SetSelection(text.Range{Start: 3, End: 3})
	if count, _ := session.ReplaceAll(editor); count != 4 {
		t.Fatalf("replaced %d", count)
	}
	if got := editor.String(); got != "yy one\nyy two\nyy three\nand yy\n" {
		t.Fatalf("ReplaceAll gave %q", got)
	}
	if len(session.Matches()) != 0 {
		t.Fatalf("%d matches remain after replacing them", len(session.Matches()))
	}
	if !editor.Undo() || editor.String() != original {
		t.Fatalf("one undo gave %q", editor.String())
	}
	if !editor.Redo() || !strings.HasPrefix(editor.String(), "yy one") {
		t.Fatal("redo did not reapply")
	}
	none, other := sessionFixture("abc", "q", Options{})
	if count, _ := none.ReplaceAll(other); count != 0 || other.CanUndo() {
		t.Fatal("a replace of nothing touched the text")
	}
}

func TestSessionReplaceAllInSelectionAndScope(t *testing.T) {
	session, editor := sessionFixture("a a a a", "a", Options{CaseSensitive: true})
	session.Replacement.Insert("bb")
	count, edit := session.ReplaceAllInRange(editor, Match{Start: 2, End: 5})
	if count != 2 || editor.String() != "a bb bb a" || edit.Start != 2 || edit.End != 5 {
		t.Fatalf("In Selection replaced %d, %q, edit %+v", count, editor.String(), edit)
	}
	// Selection only restricts Replace All in the same way.
	scoped, scopedEditor := sessionFixture("a a a a", "a", Options{CaseSensitive: true})
	scoped.Replacement.Insert("bb")
	scoped.Scoped, scoped.Scope = true, Match{Start: 2, End: 5}
	scoped.Update(scopedEditor.String())
	if got := len(scoped.Matches()); got != 2 {
		t.Fatalf("scoped matches %d", got)
	}
	if count, _ := scoped.ReplaceAll(scopedEditor); count != 2 || scopedEditor.String() != "a bb bb a" {
		t.Fatalf("scoped Replace All gave %d, %q", count, scopedEditor.String())
	}
	if want := (Match{Start: 2, End: 7}); scoped.Scope != want {
		t.Fatalf("scope after replace %+v, want %+v", scoped.Scope, want)
	}
}

func TestSessionInvalidExpressionReportsAndFindsNothing(t *testing.T) {
	session, editor := sessionFixture("a(b", "(", Options{Regexp: true})
	if session.Err() == nil || len(session.Matches()) != 0 {
		t.Fatalf("err %v, %d matches", session.Err(), len(session.Matches()))
	}
	if moved, _ := session.Step(editor, true, true); moved {
		t.Fatal("stepped on a query that does not compile")
	}
	if count, _ := session.ReplaceAll(editor); count != 0 {
		t.Fatal("replaced on a query that does not compile")
	}
	session.Options.Regexp = false
	session.Update(editor.String())
	if session.Err() != nil || len(session.Matches()) != 1 {
		t.Fatalf("the same text as plain text: err %v, %d matches", session.Err(), len(session.Matches()))
	}
}

func TestSessionReportsTruncation(t *testing.T) {
	session, _ := sessionFixture(strings.Repeat("a", DefaultLimit+5), "a", Options{CaseSensitive: true})
	if !session.Truncated() || len(session.Matches()) != DefaultLimit {
		t.Fatalf("truncated %v with %d matches", session.Truncated(), len(session.Matches()))
	}
}

func TestReplaceAllEditSpansFirstToLastMatch(t *testing.T) {
	query := mustCompile(t, "a", Options{CaseSensitive: true})
	edit, count := query.ReplaceAllEdit("..a..a..", "bb")
	if count != 2 || edit != (Edit{Start: 2, End: 6, Text: "bb..bb"}) {
		t.Fatalf("edit %+v, %d", edit, count)
	}
	if edit, count = query.ReplaceAllEdit("none", "x"); count != 0 || edit != (Edit{}) {
		t.Fatalf("no matches gave %+v, %d", edit, count)
	}
	// Applying the edit gives what ReplaceAll gives.
	value := "a-b-a-c-a"
	edit, _ = query.ReplaceAllEdit(value, "")
	all, _ := query.ReplaceAll(value, "")
	if applied := value[:edit.Start] + edit.Text + value[edit.End:]; applied != all {
		t.Fatalf("edit gives %q, ReplaceAll %q", applied, all)
	}
}
