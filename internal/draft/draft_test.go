package draft

import (
	"testing"
)

// TestMarshalParsesBack: what the window writes is what it reads, entries and
// all.
func TestMarshalParsesBack(t *testing.T) {
	want := Index{Entries: []Entry{
		{ID: "p-1", Path: "/notes/a.txt", Encoding: "GB18030", Ending: "\r\n", Language: "Go",
			Size: 12, Written: 34, SavedAt: 56},
		{ID: "u-2"},
	}}
	data, err := Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.Version != Version {
		t.Errorf("the index says version %d, want %d", got.Version, Version)
	}
	if len(got.Entries) != 2 {
		t.Fatalf("the index holds %d entries, want 2", len(got.Entries))
	}
	first := got.Entries[0]
	if first != want.Entries[0] {
		t.Errorf("the first entry reads %+v, want %+v", first, want.Entries[0])
	}
	if second := got.Entries[1]; second.ID != "u-2" || second.Path != "" {
		t.Errorf("the second entry reads %+v, want an untitled copy", second)
	}
}

// TestParseOfAnotherVersionIsAnError: an index of a version this package does
// not know is not read as this one, since its fields may mean something else.
func TestParseOfAnotherVersionIsAnError(t *testing.T) {
	if _, err := Parse([]byte(`{"version": 99, "entries": []}`)); err == nil {
		t.Fatal("an index of version 99 is read without complaint")
	}
	if _, err := Parse([]byte("not json")); err == nil {
		t.Fatal("a file that is not JSON is read without complaint")
	}
}

// TestCleanDropsWhatAnIndexCannotHold: an entry with no id names no file, and a
// repeated id is one copy, the later entry being the one on disk.
func TestCleanDropsWhatAnIndexCannotHold(t *testing.T) {
	ix := Index{Entries: []Entry{
		{ID: "", Path: "/a"},
		{ID: "x", Path: "/a"},
		{ID: "y", Path: "/b"},
		{ID: "x", Path: "/c"},
	}}.Clean()

	if len(ix.Entries) != 2 {
		t.Fatalf("the index holds %v, want the two copies", ix.Entries)
	}
	if ix.Entries[0].ID != "x" || ix.Entries[0].Path != "/c" {
		t.Errorf("the repeated copy reads %+v, want the later one", ix.Entries[0])
	}
	if ix.Entries[1].ID != "y" {
		t.Errorf("the second copy reads %+v, want y", ix.Entries[1])
	}
}

// TestPutAndRemove: a copy written again takes the place of its entry rather
// than making a second one, and removing it says whether it was there.
func TestPutAndRemove(t *testing.T) {
	var ix Index
	ix.Put(Entry{ID: "x", Path: "/a"})
	ix.Put(Entry{ID: "y", Path: "/b"})
	ix.Put(Entry{ID: "x", Path: "/c"})

	if len(ix.Entries) != 2 {
		t.Fatalf("the index holds %v, want two entries", ix.Entries)
	}
	if e, ok := ix.Find("x"); !ok || e.Path != "/c" {
		t.Errorf("the entry of x reads %+v, want the one written last", e)
	}
	if e, ok := ix.ByPath("/b"); !ok || e.ID != "y" {
		t.Errorf("the copy of /b reads %+v, want y", e)
	}
	if _, ok := ix.ByPath(""); ok {
		t.Error("a tab that never had a file has a copy found by its path")
	}
	if !ix.Remove("x") {
		t.Error("removing a copy that is there says it was not")
	}
	if ix.Remove("x") {
		t.Error("removing a copy that is gone says it was there")
	}
	if len(ix.Entries) != 1 || ix.Entries[0].ID != "y" {
		t.Errorf("the index holds %v, want y alone", ix.Entries)
	}
}

// TestIDForIsTheSameForOneFileAndDifferentForTwo: the name of a copy outlives
// the window, so it has to be made of the path alone.
func TestIDForIsTheSameForOneFileAndDifferentForTwo(t *testing.T) {
	a := IDFor("/notes/a.txt")
	if a != IDFor("/notes/a.txt") {
		t.Error("the same file has two ids")
	}
	if a == IDFor("/notes/b.txt") {
		t.Error("two files share one id")
	}
	if a == IDFor("/drafts/a.txt") {
		t.Error("two files of the same name in different folders share one id")
	}
	if NewID() == NewID() {
		t.Error("two untitled copies are named alike")
	}
}
