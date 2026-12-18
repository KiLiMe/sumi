// Package action is the catalog of what the editor does: the id, the group
// it sits in, and the key it answers to by default. The menus and the tests
// take their ids from here, and the locale key of an action is its id, so
// no title is spelled twice.
package action

// Group is where an action sits in the menu bar.
type Group string

// The groups, in the order the menus show them.
const (
	GroupFile     Group = "file"
	GroupEdit     Group = "edit"
	GroupSearch   Group = "search"
	GroupView     Group = "view"
	GroupFormat   Group = "format"
	GroupTab      Group = "tab"
	GroupSettings Group = "settings"
	GroupHelp     Group = "help"
)

// Groups is every group, in the order the menu bar shows them. The title
// of a group is its locale key with Menu after it (fileMenu, searchMenu).
var Groups = []Group{GroupFile, GroupEdit, GroupSearch, GroupView, GroupFormat, GroupTab, GroupSettings, GroupHelp}

// Action is one thing the editor does.
type Action struct {
	ID    string
	Group Group
	// Key is the default accelerator, in the catalog's notation (CmdOrCtrl+S);
	// "" for an action that has none.
	Key string
	// Separator puts a line above the action in its menu, so a menu of
	// two kinds of action reads as two lists.
	Separator bool
	Submenu   string
}

// All is the catalog, in the order the menus show the actions in.
var All = []Action{
	{ID: "newFile", Group: GroupFile, Key: "CmdOrCtrl+N"},
	{ID: "openFile", Group: GroupFile, Key: "CmdOrCtrl+O"},
	{ID: "openFolder", Group: GroupFile, Key: "CmdOrCtrl+Shift+O"},
	// Sessions are FeatherPad's: a named list of files, saved by hand and
	// opened by hand, rather than a window that reopens as it was left.
	{ID: "openSession", Group: GroupFile},
	{ID: "saveSession", Group: GroupFile},
	{ID: "saveFile", Group: GroupFile, Key: "CmdOrCtrl+S"},
	{ID: "saveFileAs", Group: GroupFile, Key: "CmdOrCtrl+Shift+S"},
	{ID: "saveAllFiles", Group: GroupFile},
	// Reading the file again is what the question about another program's
	// change does, asked by hand: the key is the one editors put on it.
	{ID: "reloadFile", Group: GroupFile, Key: "CmdOrCtrl+R"},
	{ID: "quit", Group: GroupFile, Key: "CmdOrCtrl+Q"},
	{ID: "undo", Group: GroupEdit, Key: "CmdOrCtrl+Z"},
	{ID: "redo", Group: GroupEdit, Key: "CmdOrCtrl+Y"},
	{ID: "cut", Group: GroupEdit, Key: "CmdOrCtrl+X"},
	{ID: "copy", Group: GroupEdit, Key: "CmdOrCtrl+C"},
	{ID: "paste", Group: GroupEdit, Key: "CmdOrCtrl+V"},
	{ID: "selectAll", Group: GroupEdit, Key: "CmdOrCtrl+A"},
	{ID: "find", Group: GroupSearch, Key: "CmdOrCtrl+F"},
	{ID: "replace", Group: GroupSearch, Key: "CmdOrCtrl+H"},
	{ID: "findNext", Group: GroupSearch, Key: "F3"},
	{ID: "findPrevious", Group: GroupSearch, Key: "Shift+F3"},
	{ID: "saveFindText", Group: GroupSearch, Key: "Alt+F3"},
	{ID: "replaceNext", Group: GroupSearch, Key: "F4"},
	{ID: "findNextSelection", Group: GroupSearch, Key: "Ctrl+F3"},
	{ID: "findPreviousSelection", Group: GroupSearch, Key: "Ctrl+Shift+F3"},
	{ID: "goToLine", Group: GroupSearch, Key: "CmdOrCtrl+G", Separator: true},
	{ID: "closeTab", Group: GroupTab, Key: "CmdOrCtrl+W"},
	{ID: "reopenTab", Group: GroupTab, Key: "CmdOrCtrl+Shift+T"},
	{ID: "closeOtherTabs", Group: GroupTab},
	{ID: "closeTabsLeft", Group: GroupTab},
	{ID: "closeTabsRight", Group: GroupTab},
	{ID: "closeAllTabs", Group: GroupTab},
	{ID: "recentTab", Group: GroupTab, Key: "Ctrl+Tab", Separator: true},
	{ID: "nextTab", Group: GroupTab, Key: "Ctrl+PageDown"},
	{ID: "previousTab", Group: GroupTab, Key: "Ctrl+Shift+Tab"},
	// Alt+Up and Alt+Down are the editor's own: they move the line the
	// caret is on, so the ends of the row are menu items without a key.
	{ID: "firstTab", Group: GroupTab},
	{ID: "lastTab", Group: GroupTab},
	{ID: "copyName", Group: GroupTab, Separator: true},
	{ID: "copyPath", Group: GroupTab},
	{ID: "revealFile", Group: GroupTab},
	{ID: "toggleWrap", Group: GroupView, Key: "Alt+Z"},
	// The gutter and the dots of the whitespace are the two things a text
	// is read with, and FeatherPad keeps both in its View menu.
	{ID: "toggleLineNumbers", Group: GroupView},
	{ID: "toggleWhitespace", Group: GroupView},
	// FeatherPad opens its side pane with F9.
	{ID: "toggleSide", Group: GroupView, Key: "F9"},
	// F5 reads the folders again, the key a file manager puts on the same
	// thing: the tree lists a folder when it is opened, so a file added by
	// another program otherwise waits for the folder to be folded and opened.
	{ID: "refreshSide", Group: GroupView, Key: "F5"},
	// F11 is the key every window manager and editor gives to full screen.
	{ID: "toggleFullScreen", Group: GroupView, Key: "F11"},
	// The command palette lists every action of the catalog and the symbols
	// of the text in front; its key is the one the editors of today use.
	{ID: "commandPalette", Group: GroupView, Key: "CmdOrCtrl+Shift+P", Separator: true},
	// The lines of a text, as the editor's own keys do them: the menu is for
	// a hand on the mouse, and takes no key from the editor.
	{ID: "moveLineUp", Group: GroupFormat},
	{ID: "moveLineDown", Group: GroupFormat},
	{ID: "duplicateLine", Group: GroupFormat},
	{ID: "toggleComment", Group: GroupFormat, Separator: true},
	{ID: "lineEndingCrLf", Group: GroupFormat},
	{ID: "lineEndingLf", Group: GroupFormat},
	{ID: "encoding", Group: GroupFormat, Separator: true},
	// The two zoom keys are spelled as the characters they type, so the
	// catalog and the window agree on them.
	{ID: "zoomIn", Group: GroupView, Key: "CmdOrCtrl+="},
	{ID: "zoomOut", Group: GroupView, Key: "CmdOrCtrl+-"},
	{ID: "zoomReset", Group: GroupView, Key: "CmdOrCtrl+0"},
	{ID: "language", Group: GroupView, Separator: true},
	{ID: "chooseFont", Group: GroupSettings},
	{ID: "settingResume", Group: GroupSettings, Submenu: "settingsFiles", Separator: true},
	{ID: "settingKeepUnsaved", Group: GroupSettings, Submenu: "settingsFiles"},
	{ID: "settingBackup", Group: GroupSettings, Submenu: "settingsFiles"},
	{ID: "preferences", Group: GroupSettings, Key: "CmdOrCtrl+,", Separator: true},
	{ID: "reloadConfig", Group: GroupSettings},
	{ID: "openConfigDir", Group: GroupSettings},
	{ID: "resetConfig", Group: GroupSettings, Separator: true},
	{ID: "projectHome", Group: GroupHelp},
	{ID: "aboutApp", Group: GroupHelp, Separator: true},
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
