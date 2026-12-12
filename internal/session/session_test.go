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

// TestSessionKeepsTheEncodingAndTheScheme: what the window was told about how
// to read and write a file goes into the session file and comes back out of
// it, so that a choice the file itself cannot give back survives a restart.
func TestSessionKeepsTheEncodingAndTheScheme(t *testing.T) {
	want := Session{Files: []File{
		{Path: "/notes/a.txt", Caret: 3, Encoding: "GB18030", Language: "Go", Zoom: 150},
		{Path: "/notes/b.txt", Encoding: "UTF-8"},
	}, Active: 1}
	data, err := Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got.Files) != 2 {
		t.Fatalf("the session holds %d files, want 2", len(got.Files))
	}
	first, second := got.Files[0], got.Files[1]
	if first.Caret != 3 || first.Encoding != "GB18030" || first.Language != "Go" || first.Zoom != 150 {
		t.Errorf("the first file reads %+v, want its caret, encoding, scheme and zoom", first)
	}
	if second.Encoding != "UTF-8" || second.Language != "" {
		t.Errorf("the second file reads %+v, want its encoding and no scheme", second)
	}
}

// TestSessionOfVersion3IsReadWithoutZoom: a session from before the window wrote
// the zoom is read with the size of the settings, as if every tab said 100%.
func TestSessionOfVersion3IsReadWithoutZoom(t *testing.T) {
	got, err := Parse([]byte(`{"version": 3, "files": [{"path": "/a", "encoding": "UTF-8"}], "active": 0}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got.Files) != 1 || got.Files[0].Encoding != "UTF-8" {
		t.Fatalf("the session holds %v, want the file with its encoding", got.Files)
	}
	if got.Files[0].Zoom != 0 {
		t.Errorf("a version 3 file gives zoom %d, want none", got.Files[0].Zoom)
	}
	if got.Version != Version {
		t.Errorf("the session reads as version %d, want %d", got.Version, Version)
	}
}

// TestSessionOfVersion2IsReadWithoutEncoding: a session from before the window
// wrote the encoding has neither field, and is read with the file's own choices.
func TestSessionOfVersion2IsReadWithoutEncoding(t *testing.T) {
	got, err := Parse([]byte(`{"version": 2, "files": [{"path": "/a", "caret": 2}], "active": 0}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got.Files) != 1 || got.Files[0].Caret != 2 {
		t.Fatalf("the session holds %v, want the file with its caret", got.Files)
	}
	if got.Files[0].Encoding != "" || got.Files[0].Language != "" {
		t.Errorf("a version 2 file gives %+v, want no encoding and no scheme", got.Files[0])
	}
	if got.Version != Version {
		t.Errorf("the session reads as version %d, want %d", got.Version, Version)
	}
}
