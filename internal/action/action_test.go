package action

import (
	"slices"
	"testing"
)

// TestIDsAreUniqueAndSaySomething: the id is the locale key, so two actions
// with one id would share a title and a key.
func TestIDsAreUniqueAndSaySomething(t *testing.T) {
	seen := map[string]bool{}
	keys := map[string]string{}
	for _, a := range All {
		if a.ID == "" {
			t.Errorf("action %+v, want an id", a)
			continue
		}
		if seen[a.ID] {
			t.Errorf("id %q twice", a.ID)
		}
		seen[a.ID] = true
		if a.Key == "" {
			continue
		}
		if prev, ok := keys[a.Key]; ok {
			t.Errorf("%s and %s answer to %q", prev, a.ID, a.Key)
		}
		keys[a.Key] = a.ID
	}
}

// TestEveryActionIsInAGroup: a menu would drop an action of no group, and
// nothing would say why.
func TestEveryActionIsInAGroup(t *testing.T) {
	groups := map[Group]bool{}
	for _, g := range Groups {
		groups[g] = true
	}
	for _, a := range All {
		if !groups[a.Group] {
			t.Errorf("%s is in group %q, which no menu shows", a.ID, a.Group)
		}
	}
}

// TestByID: Do and the tests reach an action by its id, and an id the
// catalog does not have must say so rather than return a zero action.
func TestByID(t *testing.T) {
	for _, want := range All {
		got, ok := ByID(want.ID)
		if !ok {
			t.Errorf("ByID(%q), want the action", want.ID)
			continue
		}
		if got != want {
			t.Errorf("ByID(%q) = %+v, want %+v", want.ID, got, want)
		}
	}
	if _, ok := ByID("noSuchAction"); ok {
		t.Error("ByID(\"noSuchAction\") found an action, want none")
	}
}

// TestInKeepsCatalogOrder: a menu is built from In, so the order there is
// the order the user reads, and every action of the group must be in it.
func TestInKeepsCatalogOrder(t *testing.T) {
	for _, g := range Groups {
		want := []string{}
		for _, a := range All {
			if a.Group == g {
				want = append(want, a.ID)
			}
		}
		got := []string{}
		for _, a := range In(g) {
			if a.Group != g {
				t.Errorf("In(%q) has %s of group %q", g, a.ID, a.Group)
			}
			got = append(got, a.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("In(%q) = %v, want %v", g, got, want)
		}
	}
}
