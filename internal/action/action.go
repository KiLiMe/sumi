// Package action is the catalog of what the editor does: the id, the group
// it sits in, and the key it answers to by default. The menus and the tests
// take their ids from here, and the locale key of an action is its id, so
// no title is spelled twice.
package action

// Group is where an action sits in the menu bar.
type Group string

// The groups, in the order the menus show them.
const (
	GroupFile Group = "file"
	GroupEdit Group = "edit"
	GroupView Group = "view"
	GroupTab  Group = "tab"
)

// Action is one thing the editor does.
type Action struct {
	ID    string
	Group Group
	// Key is the default accelerator, in mygo's notation (CmdOrCtrl+S);
	// "" for an action the menu does not carry.
	Key string
}

// All is the catalog, in the order the menus show the actions in.
var All = []Action{
	{ID: "newFile", Group: GroupFile, Key: "CmdOrCtrl+N"},
	{ID: "openFile", Group: GroupFile, Key: "CmdOrCtrl+O"},
	{ID: "saveFile", Group: GroupFile, Key: "CmdOrCtrl+S"},
	{ID: "saveFileAs", Group: GroupFile, Key: "CmdOrCtrl+Shift+S"},
	{ID: "closeTab", Group: GroupTab, Key: "CmdOrCtrl+W"},
	{ID: "nextTab", Group: GroupTab, Key: "Ctrl+Tab"},
	{ID: "previousTab", Group: GroupTab, Key: "Ctrl+Shift+Tab"},
	{ID: "toggleWrap", Group: GroupView, Key: "Alt+Z"},
}

// ByID is the action of id, if the catalog has it.
func ByID(id string) (Action, bool) {
	for _, a := range All {
		if a.ID == id {
			return a, true
		}
	}
	return Action{}, false
}

// In is the actions of one group, in catalog order.
func In(g Group) []Action {
	var out []Action
	for _, a := range All {
		if a.Group == g {
			out = append(out, a)
		}
	}
	return out
}
