package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func searchTestViews(panel *SearchPanel, tab Tab, replacing bool) (*ui.Tester, *ui.Tester) {
	panel.Bind(tab.Editor)
	main := ui.NewTester(View(modelOf(tab), &recorder{}), 520, 320)
	panel.Open(tab.Editor, replacing)
	main.Frame()
	tool := ui.NewTester(panel.View(panel.Close, panel.SetMode), 690, 282)
	return main, tool
}

func TestSearchWindowReplacesOnlyOriginalSelection(t *testing.T) {
	tab := tabOf("file.txt", "one one\none one\none one\n")
	tab.Editor.Select(8, 16)
	panel := NewSearchPanel()
	_, tool := searchTestViews(panel, tab, true)
	tool.Type("one")
	panel.replacement.Set("two")
	tool.Frame()
	if err := tool.Click("Replace in Selection"); err != nil {
		t.Fatalf("%v: texts %q", err, tool.Texts())
	}
	if got := tab.Editor.Buffer.String(); got != "one one\ntwo two\none one\n" {
		t.Fatalf("after scoped replace: %q", got)
	}
	queries := panel.queries.Peek()
	replacements := panel.replacements.Peek()
	if len(queries) != 1 || queries[0] != "one" || len(replacements) != 1 || replacements[0] != "two" {
		t.Fatalf("unexpected histories: %q, %q", queries, replacements)
	}
	if panel.inSelection.Peek() != true {
		t.Error("the panel did not search within the selection")
	}
}

func TestSearchWindowFindAllAndSelectAll(t *testing.T) {
	tab := tabOf("file.txt", "one two one")
	panel := NewSearchPanel()
	main, tool := searchTestViews(panel, tab, false)
	tool.Type("one")
	if main.HasText("Find All") {
		t.Fatal("the editor view contains the detached search controls")
	}
	if err := tool.Click("Find All"); err != nil {
		t.Fatal(err)
	}
	if !tool.HasText("Matches: 2") {
		t.Fatalf("missing match count in %q", tool.Texts())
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

func TestSearchWindowFollowsActiveTab(t *testing.T) {
	first := tabOf("first.txt", "one one")
	second := tabOf("second.txt", "two one")
	panel := NewSearchPanel()
	for _, tab := range []Tab{first, second} {
		panel.Bind(tab.Editor)
	}
	m := modelOf(first, second)
	main := ui.NewTester(View(m, &recorder{}), 720, 480)
	panel.Open(first.Editor, false)
	main.Frame()
	if panel.bar == nil {
		t.Fatal("no find bar behind the panel")
	}
	panel.query.Set("one")
	panel.push()
	ui.Flush()
	main.Frame()
	if count, _ := panel.bar.Matches(); count != 2 {
		t.Fatalf("first tab has %d matches, want 2", count)
	}
	m.Active.Set(1)
	main.Frame()
	panel.Follow(second.Editor)
	main.Frame()
	if count, _ := panel.bar.Matches(); count != 1 || panel.query.Peek() != "one" {
		t.Fatalf("second tab has %d matches for %q", count, panel.query.Peek())
	}
	before := first.Editor.Selections()
	panel.submit(searchNext, func() {})
	main.Frame()
	if second.Editor.SelectedText() != "one" {
		t.Fatalf("the second tab has %q selected, want the match", second.Editor.SelectedText())
	}
	if !slices.Equal(before, first.Editor.Selections()) {
		t.Error("navigation moved the selection of the tab it left")
	}
}
