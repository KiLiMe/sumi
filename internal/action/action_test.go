package action

import "testing"

// TestIDsAreUniqueAndSaySomething: the id is the locale key, so two actions
// with one id would share a title and a key.
func TestIDsAreUniqueAndSaySomething(t *testing.T) {
	seen := map[string]bool{}
	keys := map[string]string{}
	for _, a := range All {
		if a.ID == "" || a.Key == "" {
			t.Errorf("action %+v, want an id and a default key", a)
			continue
		}
		if seen[a.ID] {
			t.Errorf("id %q twice", a.ID)
		}
		seen[a.ID] = true
		if prev, ok := keys[a.Key]; ok {
			t.Errorf("%s and %s answer to %q", prev, a.ID, a.Key)
		}
		keys[a.Key] = a.ID
	}
}

// TestEveryActionIsInAGroup: a menu would drop an action of no group, and
// nothing would say why.
func TestEveryActionIsInAGroup(t *testing.T) {
	groups := map[Group]bool{GroupFile: true, GroupEdit: true, GroupView: true, GroupTab: true}
	for _, a := range All {
		if !groups[a.Group] {
			t.Errorf("%s is in group %q, which no menu shows", a.ID, a.Group)
		}
	}
}
