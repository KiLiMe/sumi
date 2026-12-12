package app

import (
	"slices"
	"testing"

	"sumi/internal/action"
	"sumi/internal/codec"
	"sumi/internal/i18n"
)

// TestEveryActionHasATitle: the catalogs are the only place a title is
// written, and a missing one would show the id in the menu.
func TestEveryActionHasATitle(t *testing.T) {
	for _, a := range action.All {
		if !i18n.Has(a.ID) {
			t.Errorf("no title for %s in the catalogs", a.ID)
		}
	}
}

// TestDoRunsTheChoicesTheBarOffers: the status bar's lists reach the app by
// the ids the menus give them, so pressing one means what the menu means.
func TestDoRunsTheChoicesTheBarOffers(t *testing.T) {
	keep := writeSettings
	writeSettings = func([]byte) error { return nil }
	t.Cleanup(func() { writeSettings = keep })

	a := newApp()
	a.tabs = []*tab{a.newTab("notes.txt", "notes.txt", codec.Decoded{Text: "alpha\n"})}
	a.active = 0

	a.Do("language:Go")
	if got := a.languageName(); got != "Go" {
		t.Errorf("scheme %q after language:Go, want Go", got)
	}
	a.Do("encoding:" + string(codec.UTF16LE))
	if got := a.currentEncoding(); got != codec.UTF16LE {
		t.Errorf("encoding %q after encoding:%s, want %s", got, codec.UTF16LE, codec.UTF16LE)
	}
	a.Do("zoom:125")
	if got := a.tabs[0].zoomOf(); got != 125 {
		t.Errorf("zoom %d after zoom:125, want 125", got)
	}
}

// TestSamePathSeesThroughSpellings: one file opened twice, through a
// relative path and an absolute one, stays one tab.
func TestSamePathSeesThroughSpellings(t *testing.T) {
	if !samePath("a.go", "./a.go") {
		t.Error("a.go and ./a.go are one file")
	}
	if samePath("a.go", "b.go") {
		t.Error("a.go and b.go are two files")
	}
}

// TestMenuBarShowsTheGroupsInOrder: the bar is the catalog's order, with the
// schemes after Format, so an action added to a group reaches the menu
// without anyone editing the bar.
func TestMenuBarShowsTheGroupsInOrder(t *testing.T) {
	var want []string
	for _, g := range action.Groups {
		want = append(want, i18n.T(string(g)+"Menu"))
		if g == action.GroupFormat {
			want = append(want, i18n.T("languageMenu"))
		}
	}
	a := &App{}
	var got []string
	for _, it := range a.menu().Items() {
		if it.Role != "" {
			continue
		}
		got = append(got, it.Label)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the bar is %q, want %q", got, want)
	}
}

// TestEveryActionHasAHandler: every action of the catalog has what choosing it
// does, so an action added to one side and not the other shows up here rather
// than as a menu item that does nothing.
func TestEveryActionHasAHandler(t *testing.T) {
	for _, act := range action.All {
		if _, ok := actions[act.ID]; !ok {
			t.Errorf("no handler for %s", act.ID)
		}
	}
}

// TestEveryHandlerIsAnActionOrAMessage: the dispatch table holds the actions
// and the few ids the window itself sends — the palette's way out — and
// nothing else, so a handler cannot be reached by no one.
func TestEveryHandlerIsAnActionOrAMessage(t *testing.T) {
	// The ids the view sends back that are not actions of the catalog.
	messages := map[string]bool{"paletteClose": true, "openSettingsFolder": true, "copySettingsPath": true}
	named := make(map[string]bool, len(action.All))
	for _, act := range action.All {
		named[act.ID] = true
	}
	for id := range actions {
		if !named[id] && !messages[id] {
			t.Errorf("%s has a handler, but neither the catalog nor a view sends it", id)
		}
	}
}
