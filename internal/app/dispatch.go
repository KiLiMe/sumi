package app

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/sys"
)

// Do runs the action of id: the menu, the toolbar and the command palette all
// come here. So do the lists the status bar and the settings page open — an
// encoding, a scheme, a size, a line of a page — which are data rather than
// actions and arrive as "name:argument".
func (a *App) Do(id string) {
	prefix, arg, ok := strings.Cut(id, ":")
	if !a.enabled(prefix) {
		return
	}
	if !ok {
		if run, ok := actions[id]; ok {
			run(a)
		}
		return
	}
	switch prefix {
	case "encoding":
		a.SetEncoding(codec.Encoding(arg))
	case "language":
		a.SetLanguage(arg)
	case "sideRow":
		// A line of the file tree: its path, which holds colons of its own on
		// Windows, is everything after the first one.
		a.SideRow(arg)
	case "setting":
		// A line of the settings page: the field, and the direction a press
		// took it in.
		a.changeSetting(arg)
	case "zoom", "paletteMove", "palettePick":
		n, err := strconv.Atoi(arg)
		if err != nil {
			return
		}
		switch prefix {
		case "zoom":
			a.SetZoom(n)
		case "paletteMove":
			a.MovePalette(n)
		default:
			a.PickPalette(n)
		}
	}
}

// actions is what choosing an action does, by the id the catalog gave it: the
// menu, the toolbar and the palette all name an id, and this is the one place
// it turns into a call. It is filled in init rather than written as a
// variable: the methods it names reach back to it through the menu, and a
// literal here would be a cycle of initialization.
var actions map[string]func(*App)

func init() {
	// The table follows the catalog's groups, so that an action and what it
	// does are found in the same order as the menu lists them.
	actions = map[string]func(*App){
		// File
		"newFile":      (*App).NewFile,
		"openFile":     (*App).OpenFile,
		"openFolder":   (*App).OpenFolder,
		"openSession":  (*App).OpenSession,
		"saveSession":  (*App).SaveSession,
		"saveFile":     (*App).SaveFile,
		"saveFileAs":   (*App).SaveFileAs,
		"saveAllFiles": (*App).SaveAllFiles,
		"reloadFile":   (*App).ReloadFile,
		"quit":         (*App).Close,

		// Edit
		"undo":        editorAction(editor.Undo),
		"redo":        editorAction(editor.Redo),
		"cut":         editorAction(editor.Cut),
		"copy":        editorAction(editor.Copy),
		"paste":       editorAction(editor.Paste),
		"selectAll":   editorAction(editor.SelectAll),
		"preferences": (*App).ToggleSettings,

		// Search
		"find":         (*App).Find,
		"replace":      (*App).Replace,
		"findNext":     editorAction(editor.FindNext),
		"findPrevious": editorAction(editor.FindPrevious),
		"goToLine":     editorAction(editor.GoToLine),

		// Tabs
		"closeTab":       func(a *App) { a.CloseTab(a.active) },
		"closeOtherTabs": (*App).CloseOtherTabs,
		"closeTabsLeft":  (*App).CloseTabsLeft,
		"closeTabsRight": (*App).CloseTabsRight,
		"closeAllTabs":   (*App).CloseAllTabs,
		"nextTab":        (*App).NextTab,
		"previousTab":    (*App).PreviousTab,
		"firstTab":       (*App).FirstTab,
		"lastTab":        (*App).LastTab,
		"copyName":       (*App).CopyName,
		"copyPath":       (*App).CopyPath,
		"revealFile":     func(a *App) { mygo.Shell.ShowItemInFolder(a.current().path) },
		"openSettingsFolder": func(a *App) {
			if path, err := sys.SettingsFile(); err == nil {
				if err := mygo.Shell.OpenPath(filepath.Dir(path)); err != nil {
					a.say(err.Error())
				}
			}
		},
		"copySettingsPath": func(a *App) {
			if path, err := sys.SettingsFile(); err == nil {
				mygo.Clipboard.WriteText(path)
			}
		},

		// View
		"toggleWrap":        (*App).ToggleWrap,
		"toggleLineNumbers": (*App).ToggleLineNumbers,
		"toggleWhitespace":  (*App).ToggleWhitespace,
		"toggleSide":        (*App).ToggleSide,
		"refreshSide":       (*App).RefreshSide,
		"toggleFullScreen":  (*App).ToggleFullScreen,
		"commandPalette":    (*App).TogglePalette,
		"zoomIn":            (*App).ZoomIn,
		"zoomOut":           (*App).ZoomOut,
		"zoomReset":         (*App).ResetZoom,
		// The palette's way out: an id the view sends, not an action of the
		// catalog, since no menu has an item for it.
		"paletteClose": (*App).ClosePalette,

		// Format
		"moveLineUp":     editorAction(editor.MoveLinesUp),
		"moveLineDown":   editorAction(editor.MoveLinesDown),
		"duplicateLine":  editorAction(editor.DuplicateLinesDown),
		"toggleComment":  editorAction(editor.ToggleComment),
		"lineEndingCrLf": func(a *App) { a.SetLineEnding("\r\n") },
		"lineEndingLf":   func(a *App) { a.SetLineEnding("\n") },

		// Help
		"projectHome": (*App).openProjectHome,
		"aboutApp":    (*App).showAbout,
	}
}
