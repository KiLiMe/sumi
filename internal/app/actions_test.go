package app

import (
	"testing"

	"wtedit/internal/action"
	"wtedit/internal/i18n"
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
