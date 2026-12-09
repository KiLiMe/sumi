package session

import (
	"strings"
	"testing"
)

// TestSavedSessionComesBack: a session written and read again holds the same
// files in the same order, so opening it opens what was saved.
func TestSavedSessionComesBack(t *testing.T) {
	want := Session{
		Files: []File{
			{Path: "/notes/todo.txt", Caret: 3},
			{Path: "/notes/drafts/one.txt"},
		},
		Active: 1,
	}
	data, err := Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !strings.HasSuffix(string(data), "\n") {
		t.Error("the file ends without a newline")
	}
	got, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.Version != Version {
		t.Errorf("the file says version %d, want %d", got.Version, Version)
	}
	if len(got.Files) != len(want.Files) || got.Files[0] != want.Files[0] || got.Files[1] != want.Files[1] {
		t.Errorf("the session holds %v, want %v", got.Files, want.Files)
	}
	if got.Active != 1 {
		t.Errorf("the tab in front is %d, want 1", got.Active)
	}
}

// TestSessionDropsRepeatsAndEmptyPaths: a session names each file once, in
// the order it first named it, and skips the empty path a hand-edited file
// can hold.
func TestSessionDropsRepeatsAndEmptyPaths(t *testing.T) {
	s := Session{Files: []File{{Path: "/a"}, {}, {Path: "/b"}, {Path: "/a"}}, Active: 3}.Clean()
	if len(s.Files) != 2 || s.Files[0].Path != "/a" || s.Files[1].Path != "/b" {
		t.Errorf("the cleaned session holds %v, want [/a /b]", s.Files)
	}
	if s.Active != 0 {
		t.Errorf("an index past the list is kept as %d, want 0", s.Active)
	}
}

// TestSessionOfVersion1IsReadWithoutCarets: the sessions the window wrote
// before it kept carets name their files as bare paths, and are still
// sessions the user can open.
func TestSessionOfVersion1IsReadWithoutCarets(t *testing.T) {
	got, err := Parse([]byte(`{"version": 1, "files": ["/a", "/b"], "active": 1}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got.Files) != 2 || got.Files[0].Path != "/a" || got.Files[1].Path != "/b" {
		t.Errorf("the session holds %v, want the two files", got.Files)
	}
	if got.Files[0].Caret != 0 {
		t.Errorf("a version 1 file gives a caret at %d, want 0", got.Files[0].Caret)
	}
	if got.Version != Version {
		t.Errorf("the session reads as version %d, want %d", got.Version, Version)
	}
}

// TestSessionOfAnotherVersionIsAnError: a file from a future version is not
// read as this one, since its fields may mean something else.
func TestSessionOfAnotherVersionIsAnError(t *testing.T) {
	if _, err := Parse([]byte(`{"version": 99, "files": ["/a"]}`)); err == nil {
		t.Fatal("a session of version 99 is read without complaint")
	}
	if _, err := Parse([]byte("not json")); err == nil {
		t.Fatal("a file that is not JSON is read without complaint")
	}
}
