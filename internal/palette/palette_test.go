package palette

import "testing"

// items is a small catalog, as the app hands one to the palette: commands of
// the menu first, then the symbols of the text in front.
func items() []Item {
	return []Item{
		{ID: "saveFile", Title: "Save File", Detail: "Ctrl+S"},
		{ID: "saveFileAs", Title: "Save File As…"},
		{ID: "saveAllFiles", Title: "Save All Files"},
		{ID: "find", Title: "Find…", Detail: "Ctrl+F"},
		{ID: "findPrevious", Title: "Find Previous", Detail: "Shift+F3"},
		{ID: "copyPath", Title: "Copy the Path"},
		{ID: "symbol:12", Title: "Open", Detail: "func"},
	}
}

// TestMatchKeepsWhatTheWordsName: every word of the query has to start a word
// of a title, and a query of no words keeps everything in the order given.
func TestMatchKeepsWhatTheWordsName(t *testing.T) {
	cases := []struct {
		query string
		want  []string
	}{
		{"", []string{"saveFile", "saveFileAs", "saveAllFiles", "find", "findPrevious", "copyPath", "symbol:12"}},
		{"find", []string{"find", "findPrevious"}},
		{"sa al", []string{"saveAllFiles"}},
		{"path", []string{"copyPath"}},
		{"savefile", []string{"saveFile", "saveFileAs"}},
		{"open", []string{"symbol:12"}},
		{"nothing", nil},
	}
	for _, c := range cases {
		got := Match(items(), c.query)
		if len(got) != len(c.want) {
			t.Fatalf("query %q kept %v, want %v", c.query, ids(got), c.want)
		}
		for i := range c.want {
			if got[i].ID != c.want[i] {
				t.Fatalf("query %q kept %v, want %v", c.query, ids(got), c.want)
			}
		}
	}
}

// TestMatchLeadsWithTheShortestAndEarliest: "find" leads with Find rather
// than Find Previous, and a word at the start of a title comes before the
// same word further in.
func TestMatchLeadsWithTheShortestAndEarliest(t *testing.T) {
	got := Match([]Item{
		{ID: "findPrevious", Title: "Find Previous"},
		{ID: "copyPath", Title: "Copy the Path"},
		{ID: "pathSeparator", Title: "Path Separator"},
	}, "path")
	if len(got) != 2 || got[0].ID != "pathSeparator" || got[1].ID != "copyPath" {
		t.Errorf("query %q kept %v, want the title that starts with the word first", "path", ids(got))
	}
}

// TestMatchFindsWordsOfACamelTitle: a title spelled without spaces has its
// words at its humps, so that "file" finds SaveFileAs.
func TestMatchFindsWordsOfACamelTitle(t *testing.T) {
	got := Match([]Item{{ID: "saveFileAs", Title: "SaveFileAs"}}, "file")
	if len(got) != 1 {
		t.Errorf("query %q kept %v, want the title of the camel words", "file", ids(got))
	}
}

// TestMatchLimitsWhatItKeeps: a query that names everything is still a list
// to read, so it keeps the first Limit of the items.
func TestMatchLimitsWhatItKeeps(t *testing.T) {
	many := make([]Item, Limit+10)
	for i := range many {
		many[i] = Item{ID: "item", Title: "Item"}
	}
	if got := Match(many, ""); len(got) != Limit {
		t.Errorf("an empty query kept %d items, want %d", len(got), Limit)
	}
	if got := Match(many, "item"); len(got) != Limit {
		t.Errorf("a query kept %d items, want %d", len(got), Limit)
	}
}

// TestMoveWrapsAtTheEnds: a step past either end of the list comes back on
// the other.
func TestMoveWrapsAtTheEnds(t *testing.T) {
	cases := []struct{ sel, n, step, want int }{
		{0, 3, 1, 1},
		{2, 3, 1, 0},
		{0, 3, -1, 2},
		{1, 1, 1, 0},
		{0, 0, 1, 0},
	}
	for _, c := range cases {
		if got := Move(c.sel, c.n, c.step); got != c.want {
			t.Errorf("Move(%d, %d, %d) = %d, want %d", c.sel, c.n, c.step, got, c.want)
		}
	}
}

// TestWindowSlidesOverTheList: the window holds rows at a time, ends at the
// list's ends, and keeps the selected item in view.
func TestWindowSlidesOverTheList(t *testing.T) {
	cases := []struct{ n, sel, rows, top, last int }{
		{5, 0, 9, 0, 5},
		{20, 0, 9, 0, 9},
		{20, 8, 9, 0, 9},
		{20, 9, 9, 1, 10},
		{20, 19, 9, 11, 20},
		{0, 0, 9, 0, 0},
	}
	for _, c := range cases {
		top, last := Window(c.n, c.sel, c.rows)
		if top != c.top || last != c.last {
			t.Errorf("Window(%d, %d, %d) = %d..%d, want %d..%d", c.n, c.sel, c.rows, top, last, c.top, c.last)
		}
	}
}

// ids is the ids of the items, for a message.
func ids(items []Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.ID
	}
	return out
}
