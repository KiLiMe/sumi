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
	GroupSyntax   Group = "syntax"
	GroupTools    Group = "tools"
	GroupTab      Group = "tab"
	GroupSettings Group = "settings"
	GroupHelp     Group = "help"
)

// Groups is every group, in the order the menu bar shows them. The title
// of a group is its locale key with Menu after it (fileMenu, searchMenu).
var Groups = []Group{GroupFile, GroupEdit, GroupSearch, GroupView, GroupSyntax, GroupTools, GroupTab, GroupSettings, GroupHelp}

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
	{ID: "newWindow", Group: GroupFile, Key: "Alt+N"},
	{ID: "openFile", Group: GroupFile, Key: "CmdOrCtrl+O"},
	{ID: "openFolder", Group: GroupFile, Key: "CmdOrCtrl+Shift+O"},
	{ID: "recentFiles", Group: GroupFile, Key: "CmdOrCtrl+P", Submenu: "fileLists"},
	{ID: "favoriteFiles", Group: GroupFile, Submenu: "fileLists"},
	{ID: "toggleFavorite", Group: GroupFile, Submenu: "fileLists"},
	{ID: "clearRecentFiles", Group: GroupFile, Submenu: "fileLists"},
	{ID: "saveFile", Group: GroupFile, Key: "CmdOrCtrl+S", Separator: true},
	{ID: "saveFileAs", Group: GroupFile, Key: "CmdOrCtrl+Shift+S"},
	{ID: "saveAllFiles", Group: GroupFile},
	{ID: "saveCopy", Group: GroupFile},
	{ID: "reloadFile", Group: GroupFile, Key: "CmdOrCtrl+R", Separator: true},
	{ID: "encoding", Group: GroupFile},
	{ID: "lineEndingCrLf", Group: GroupFile, Submenu: "endingsMenu"},
	{ID: "lineEndingLf", Group: GroupFile, Submenu: "endingsMenu"},
	{ID: "toggleReadOnly", Group: GroupFile},
	{ID: "toggleMonitor", Group: GroupFile, Submenu: "monitorMenu"},
	{ID: "toggleAutoReload", Group: GroupFile, Submenu: "monitorMenu"},
	{ID: "toggleFollow", Group: GroupFile, Submenu: "monitorMenu"},
	{ID: "openSession", Group: GroupFile, Submenu: "sessionMenu"},
	{ID: "saveSession", Group: GroupFile, Submenu: "sessionMenu"},
	{ID: "revealFile", Group: GroupFile, Submenu: "fileInfoMenu"},
	{ID: "fileProperties", Group: GroupFile, Submenu: "fileInfoMenu"},
	{ID: "printFile", Group: GroupFile},
	{ID: "quit", Group: GroupFile, Key: "CmdOrCtrl+Q", Separator: true},
	{ID: "undo", Group: GroupEdit, Key: "CmdOrCtrl+Z"},
	{ID: "redo", Group: GroupEdit, Key: "CmdOrCtrl+Y"},
	{ID: "cut", Group: GroupEdit, Key: "CmdOrCtrl+X"},
	{ID: "copy", Group: GroupEdit, Key: "CmdOrCtrl+C"},
	{ID: "paste", Group: GroupEdit, Key: "CmdOrCtrl+V"},
	{ID: "delete", Group: GroupEdit},
	{ID: "selectAll", Group: GroupEdit, Key: "CmdOrCtrl+A"},
	{ID: "clearDocument", Group: GroupEdit},
	{ID: "copyName", Group: GroupEdit, Submenu: "clipboardMenu"},
	{ID: "copyPath", Group: GroupEdit, Submenu: "clipboardMenu"},
	{ID: "copyDirectory", Group: GroupEdit, Submenu: "clipboardMenu"},
	{ID: "copyAll", Group: GroupEdit, Submenu: "clipboardMenu"},
	{ID: "copyAppend", Group: GroupEdit, Submenu: "clipboardMenu"},
	{ID: "selectWord", Group: GroupEdit, Submenu: "selectionMenu"},
	{ID: "selectLine", Group: GroupEdit, Submenu: "selectionMenu"},
	{ID: "selectBracket", Group: GroupEdit, Key: "CmdOrCtrl+Shift+]", Submenu: "selectionMenu"},
	{ID: "selectNextOccurrence", Group: GroupEdit, Key: "CmdOrCtrl+D", Submenu: "selectionMenu"},
	{ID: "rectangle", Group: GroupEdit, Submenu: "selectionMenu"},
	{ID: "moveLineUp", Group: GroupEdit, Submenu: "lineMenu"},
	{ID: "moveLineDown", Group: GroupEdit, Submenu: "lineMenu"},
	{ID: "duplicateLine", Group: GroupEdit, Submenu: "lineMenu"},
	{ID: "modifyLines", Group: GroupEdit, Submenu: "lineMenu"},
	{ID: "joinLines", Group: GroupEdit, Submenu: "lineMenu"},
	{ID: "splitLines", Group: GroupEdit, Submenu: "lineMenu"},
	{ID: "sortAsc", Group: GroupEdit, Submenu: "sortMenu"},
	{ID: "sortDesc", Group: GroupEdit, Submenu: "sortMenu"},
	{ID: "sortNatural", Group: GroupEdit, Submenu: "sortMenu"},
	{ID: "sortIgnoreCase", Group: GroupEdit, Submenu: "sortMenu"},
	{ID: "sortShuffle", Group: GroupEdit, Submenu: "sortMenu"},
	{ID: "uniqueLines", Group: GroupEdit, Submenu: "sortMenu"},
	{ID: "removeRepeated", Group: GroupEdit, Submenu: "sortMenu"},
	{ID: "removeUnique", Group: GroupEdit, Submenu: "sortMenu"},
	{ID: "removeBlank", Group: GroupEdit, Submenu: "whitespaceMenu"},
	{ID: "mergeBlank", Group: GroupEdit, Submenu: "whitespaceMenu"},
	{ID: "trimLeading", Group: GroupEdit, Submenu: "whitespaceMenu"},
	{ID: "trimTrailing", Group: GroupEdit, Submenu: "whitespaceMenu"},
	{ID: "compressSpaces", Group: GroupEdit, Submenu: "whitespaceMenu"},
	{ID: "tabsToSpaces", Group: GroupEdit, Submenu: "whitespaceMenu"},
	{ID: "spacesToTabs", Group: GroupEdit, Submenu: "whitespaceMenu"},
	{ID: "upperCase", Group: GroupEdit, Submenu: "convertMenu"},
	{ID: "lowerCase", Group: GroupEdit, Submenu: "convertMenu"},
	{ID: "invertCase", Group: GroupEdit, Submenu: "convertMenu"},
	{ID: "titleCase", Group: GroupEdit, Submenu: "convertMenu"},
	{ID: "sentenceCase", Group: GroupEdit, Submenu: "convertMenu"},
	{ID: "encloseSelection", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "insertDate", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "insertDateTime", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "insertUTC", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "insertUnix", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "insertMillis", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "insertMicros", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "insertNanos", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "insertGUID", Group: GroupEdit, Submenu: "insertMenu"},
	{ID: "toggleComment", Group: GroupEdit, Separator: true},
	{ID: "toggleBlockComment", Group: GroupEdit, Key: "Shift+Alt+A"},
	{ID: "completeWord", Group: GroupEdit, Key: "CmdOrCtrl+J"},
	{ID: "find", Group: GroupSearch, Key: "CmdOrCtrl+F"},
	{ID: "replace", Group: GroupSearch, Key: "CmdOrCtrl+H"},
	{ID: "findNext", Group: GroupSearch, Key: "F3"},
	{ID: "findPrevious", Group: GroupSearch, Key: "Shift+F3"},
	{ID: "saveFindText", Group: GroupSearch, Key: "Alt+F3"},
	{ID: "replaceNext", Group: GroupSearch, Key: "F4"},
	{ID: "findNextSelection", Group: GroupSearch, Key: "Ctrl+F3"},
	{ID: "findPreviousSelection", Group: GroupSearch, Key: "Ctrl+Shift+F3"},
	{ID: "goToLine", Group: GroupSearch, Key: "CmdOrCtrl+G", Separator: true},
	{ID: "goToSymbol", Group: GroupSearch},
	{ID: "jumpBracket", Group: GroupSearch, Key: "CmdOrCtrl+]"},
	{ID: "toggleBookmark", Group: GroupSearch, Key: "CmdOrCtrl+F2", Submenu: "bookmarkMenu"},
	{ID: "nextBookmark", Group: GroupSearch, Key: "F2", Submenu: "bookmarkMenu"},
	{ID: "previousBookmark", Group: GroupSearch, Key: "Shift+F2", Submenu: "bookmarkMenu"},
	{ID: "clearBookmarks", Group: GroupSearch, Submenu: "bookmarkMenu"},
	{ID: "commandPalette", Group: GroupSearch, Key: "CmdOrCtrl+Shift+P", Separator: true},
	{ID: "toggleMenu", Group: GroupView, Key: "Alt+F11"},
	{ID: "toggleToolbar", Group: GroupView, Key: "Ctrl+F11"},
	{ID: "toggleStatus", Group: GroupView, Key: "Shift+F11"},
	{ID: "toggleSide", Group: GroupView, Key: "F9"},
	{ID: "refreshSide", Group: GroupView, Key: "F5"},
	{ID: "toggleWrap", Group: GroupView, Key: "Alt+Z", Separator: true},
	{ID: "toggleLineNumbers", Group: GroupView},
	{ID: "toggleWhitespace", Group: GroupView},
	{ID: "toggleOccurrences", Group: GroupView},
	{ID: "toggleIndentGuides", Group: GroupView, Submenu: "guideMenu"},
	{ID: "toggleEOL", Group: GroupView, Submenu: "guideMenu"},
	{ID: "toggleWrapSymbols", Group: GroupView, Submenu: "guideMenu"},
	{ID: "toggleColumnGuide", Group: GroupView, Submenu: "guideMenu"},
	{ID: "toggleChangeHistory", Group: GroupView, Submenu: "guideMenu"},
	{ID: "toggleFold", Group: GroupView, Key: "CmdOrCtrl+Shift+[", Submenu: "foldMenu"},
	{ID: "foldAll", Group: GroupView, Submenu: "foldMenu"},
	{ID: "unfoldAll", Group: GroupView, Submenu: "foldMenu"},
	{ID: "zoomIn", Group: GroupView, Key: "CmdOrCtrl+=", Submenu: "zoomMenu"},
	{ID: "zoomOut", Group: GroupView, Key: "CmdOrCtrl+-", Submenu: "zoomMenu"},
	{ID: "zoomReset", Group: GroupView, Key: "CmdOrCtrl+0", Submenu: "zoomMenu"},
	{ID: "toggleFullScreen", Group: GroupView, Key: "F11"},
	{ID: "customizeToolbar", Group: GroupView, Separator: true},
	{ID: "syntaxAuto", Group: GroupSyntax},
	{ID: "syntaxPlain", Group: GroupSyntax},
	{ID: "language", Group: GroupSyntax},
	{ID: "customizeSyntax", Group: GroupSyntax},
	{ID: "openSelection", Group: GroupTools},
	{ID: "openNewWindow", Group: GroupTools},
	{ID: "launchFile", Group: GroupTools},
	{ID: "runCommand", Group: GroupTools},
	{ID: "calculateExpression", Group: GroupTools, Submenu: "selectionTools"},
	{ID: "searchBrowser", Group: GroupTools, Submenu: "selectionTools"},
	{ID: "openSelectionFolder", Group: GroupTools, Submenu: "selectionTools"},
	{ID: "base64Encode", Group: GroupTools, Submenu: "encodingTools"},
	{ID: "base64Decode", Group: GroupTools, Submenu: "encodingTools"},
	{ID: "urlEncode", Group: GroupTools, Submenu: "encodingTools"},
	{ID: "urlDecode", Group: GroupTools, Submenu: "encodingTools"},
	{ID: "htmlEscape", Group: GroupTools, Submenu: "encodingTools"},
	{ID: "htmlUnescape", Group: GroupTools, Submenu: "encodingTools"},
	{ID: "toBinary", Group: GroupTools, Submenu: "numberTools"},
	{ID: "toOctal", Group: GroupTools, Submenu: "numberTools"},
	{ID: "toDecimal", Group: GroupTools, Submenu: "numberTools"},
	{ID: "toHex", Group: GroupTools, Submenu: "numberTools"},
	{ID: "toFullWidth", Group: GroupTools, Submenu: "textTools"},
	{ID: "toHalfWidth", Group: GroupTools, Submenu: "textTools"},
	{ID: "toSimplified", Group: GroupTools, Submenu: "textTools"},
	{ID: "toTraditional", Group: GroupTools, Submenu: "textTools"},
	{ID: "jsonFormat", Group: GroupTools, Submenu: "jsonTools"},
	{ID: "jsonCompact", Group: GroupTools, Submenu: "jsonTools"},
	{ID: "alwaysOnTop", Group: GroupTab},
	{ID: "closeTab", Group: GroupTab, Key: "CmdOrCtrl+W", Separator: true},
	{ID: "reopenTab", Group: GroupTab, Key: "CmdOrCtrl+Shift+T"},
	{ID: "closeOtherTabs", Group: GroupTab},
	{ID: "closeTabsLeft", Group: GroupTab},
	{ID: "closeTabsRight", Group: GroupTab},
	{ID: "closeAllTabs", Group: GroupTab},
	{ID: "recentTab", Group: GroupTab, Key: "Ctrl+Tab", Separator: true},
	{ID: "nextTab", Group: GroupTab, Key: "Ctrl+PageDown"},
	{ID: "previousTab", Group: GroupTab, Key: "Ctrl+Shift+Tab"},
	{ID: "firstTab", Group: GroupTab},
	{ID: "lastTab", Group: GroupTab},
	{ID: "chooseFont", Group: GroupSettings},
	{ID: "settingHardTabs", Group: GroupSettings, Submenu: "settingsIndent"},
	{ID: "settingDetectIndent", Group: GroupSettings, Submenu: "settingsIndent"},
	{ID: "autoComplete", Group: GroupSettings},
	{ID: "settingDefaultEncoding", Group: GroupSettings, Submenu: "settingsNewFiles"},
	{ID: "defaultEndingSystem", Group: GroupSettings, Submenu: "settingsNewFiles"},
	{ID: "defaultEndingLF", Group: GroupSettings, Submenu: "settingsNewFiles"},
	{ID: "defaultEndingCRLF", Group: GroupSettings, Submenu: "settingsNewFiles"},
	{ID: "settingBackup", Group: GroupSettings, Submenu: "settingsFiles"},
	{ID: "settingTrimTrailing", Group: GroupSettings, Submenu: "settingsFiles"},
	{ID: "settingFinalNewline", Group: GroupSettings, Submenu: "settingsFiles"},
	{ID: "settingResume", Group: GroupSettings, Submenu: "recoveryMenu"},
	{ID: "settingKeepUnsaved", Group: GroupSettings, Submenu: "recoveryMenu"},
	{ID: "preferences", Group: GroupSettings, Key: "CmdOrCtrl+,", Submenu: "settingsConfig"},
	{ID: "reloadConfig", Group: GroupSettings, Submenu: "settingsConfig"},
	{ID: "openConfigDir", Group: GroupSettings, Submenu: "settingsConfig"},
	{ID: "resetConfig", Group: GroupSettings},
	{ID: "userGuide", Group: GroupHelp},
	{ID: "shortcuts", Group: GroupHelp},
	{ID: "projectHome", Group: GroupHelp},
	{ID: "issues", Group: GroupHelp},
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
