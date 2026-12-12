package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func searchTestViews(panel *SearchPanel, tab Tab, replacing bool) (*ui.Tester, *ui.Tester) {
	panel.Bind(tab.Editor, func() {}, panel.Close)
	main := ui.NewTester(View(func() State { return State{Tabs: []Tab{tab}} }, &recorder{}), 520, 320)
	panel.Open(tab.Editor, replacing)
	main.Frame()
	tool := ui.NewTester(func(c *ui.Context) {
		panel.View(c, "", main.Frame, panel.Close, panel.SetMode)
	}, 690, 282)
	return main, tool
}

func TestSearchWindowReplacesOnlyOriginalSelection(t *testing.T) {
	tab := tabOf("file.txt", "one one\none one\none one\n")
	tab.Editor.Select(8, 16)
	panel := &SearchPanel{}
	_, tool := searchTestViews(panel, tab, true)
	tool.Type("one")
	tool.Key(0, ui.KeyTab)
	tool.Type("two")
	if err := tool.Click("Selection only"); err != nil {
		t.Fatal(err)
	}
	if err := tool.Click("Replace All"); err != nil {
		t.Fatal(err)
	}
	if got := tab.Editor.Buffer.String(); got != "one one\ntwo two\none one\n" {
		t.Fatalf("after scoped replace: %q", got)
	}
	if len(panel.queries) != 1 || panel.queries[0] != "one" || len(panel.replacements) != 1 || panel.replacements[0] != "two" {
		t.Fatalf("unexpected histories: %q, %q", panel.queries, panel.replacements)
	}
	if !panel.inSelection || len(panel.selections) != 1 {
		t.Fatal("replacement lost the selected range")
	}
}

func TestSearchWindowLiveCountAndSelectAll(t *testing.T) {
	tab := tabOf("file.txt", "one two one")
	panel := &SearchPanel{}
	main, tool := searchTestViews(panel, tab, false)
	tool.Type("one")
	if main.HasText("Select All Matches") {
		t.Fatal("the editor view contains the detached search controls")
	}
	if panel.result.count != 2 || panel.result.status == "" {
		t.Fatalf("missing live count: %+v", panel.result)
	}
	if err := tool.Click("Select All Matches"); err != nil {
		t.Fatal(err)
	}
	if got := len(tab.Editor.Selections()); got != 2 {
		t.Fatalf("selected %d matches, want 2", got)
	}
	if panel.open {
		t.Fatal("select all left the tool window open")
	}
}

// TestEachTabKeepsItsOwnQuery: the panel follows the tab in front, and what it
// shows is that tab's own word — searching one file for something does not
// change what the next one is searched for (ADR-025).
func TestEachTabKeepsItsOwnQuery(t *testing.T) {
	first := tabOf("first.txt", "one one")
	second := tabOf("second.txt", "two one")
	panel := &SearchPanel{}
	for _, tab := range []Tab{first, second} {
		panel.Bind(tab.Editor, func() {}, panel.Close)
	}
	state := State{Tabs: []Tab{first, second}}
	main := ui.NewTester(View(func() State {
		panel.Follow(state.Tabs[state.Active].Editor)
		return state
	}, &recorder{}), 720, 480)
	panel.Open(first.Editor, false)
	panel.query.Text = "one"
	main.Frame()
	if panel.result.count != 2 {
		t.Fatalf("first tab has %d matches, want 2", panel.result.count)
	}

	// The second tab was never searched for anything: the field is its own.
	state.Active = 1
	main.Frame()
	if panel.query.Text != "" {
		t.Fatalf("the second tab shows %q, want the nothing it was searched for", panel.query.Text)
	}
	panel.query.Text = "two"
	main.Frame()
	if panel.result.count != 1 {
		t.Fatalf("second tab has %d matches for %q", panel.result.count, panel.query.Text)
	}

	// Back to the first: its word is the one it had, not the second's.
	state.Active = 0
	main.Frame()
	if panel.query.Text != "one" {
		t.Fatalf("the first tab came back showing %q, want its own word", panel.query.Text)
	}
	if panel.result.count != 2 {
		t.Fatalf("first tab has %d matches for %q, want 2", panel.result.count, panel.query.Text)
	}

	panel.pending = searchNext
	main.Frame()
	if first.Editor.SelectedText() != "one" {
		t.Fatalf("navigation selected %q in the first tab, want its own match", first.Editor.SelectedText())
	}
}

// TestTheHistoriesStayOneForTheWindow: what has been looked for is worth keeping
// across files, even though the word being looked for is each file's own.
func TestTheHistoriesStayOneForTheWindow(t *testing.T) {
	first := tabOf("first.txt", "one one")
	second := tabOf("second.txt", "two two")
	panel := &SearchPanel{}
	for _, tab := range []Tab{first, second} {
		panel.Bind(tab.Editor, func() {}, panel.Close)
	}
	state := State{Tabs: []Tab{first, second}}
	main := ui.NewTester(View(func() State {
		panel.Follow(state.Tabs[state.Active].Editor)
		return state
	}, &recorder{}), 720, 480)

	panel.Open(first.Editor, false)
	panel.query.Text = "one"
	panel.pending = searchNext
	main.Frame()
	if len(panel.queries) != 1 || panel.queries[0] != "one" {
		t.Fatalf("histories %q after the first search, want [one]", panel.queries)
	}

	state.Active = 1
	main.Frame()
	panel.query.Text = "two"
	panel.pending = searchNext
	main.Frame()
	if len(panel.queries) != 2 || panel.queries[0] != "two" || panel.queries[1] != "one" {
		t.Fatalf("histories %q, want both words, newest first", panel.queries)
	}
}

func TestScopedReplacementTracksByteLength(t *testing.T) {
	tab := tabOf("x", "one one one one")
	tab.Editor.Select(4, 11)
	panel := &SearchPanel{}
	main, tool := searchTestViews(panel, tab, true)
	tool.Type("one")
	tool.Key(0, ui.KeyTab)
	tool.Type("中文")
	for _, button := range []string{"Selection only", "Find Next", "Replace Once", "Replace All"} {
		if err := tool.Click(button); err != nil {
			t.Fatal(err, tool.Texts())
		}
		main.Frame()
	}
	if got := tab.Editor.Buffer.String(); got != "one 中文 中文 one" {
		t.Fatalf("scoped replacement %q", got)
	}
	if !panel.inSelection || len(panel.selections) != 1 || panel.selections[0].End() != 17 {
		t.Fatalf("scope %+v", panel.selections)
	}
	tab.Editor.Select(0, 0)
	main.Frame()
	panel.pending = searchReplaceAll
	main.Frame()
	if !panel.result.invalid || tab.Editor.Buffer.String() != "one 中文 中文 one" {
		t.Fatal("empty range expanded to the document")
	}
}

func TestSearchWindowFitsMinimumSize(t *testing.T) {
	for _, tc := range []struct {
		replace bool
		height  int
		button  string
	}{{false, 220, "Switch to Replace"}, {true, 282, "Switch to Find"}} {
		panel := SearchPanel{replacing: tc.replace}
		tt := ui.NewTester(func(c *ui.Context) { panel.View(c, "", func() {}, func() {}, panel.SetMode) }, 620, tc.height)
		r, ok := tt.Find(tc.button)
		if !ok || r.Y+r.H > float32(tc.height) {
			t.Errorf("%s outside window: %+v %v", tc.button, r, tt.Texts())
		}
	}
}
