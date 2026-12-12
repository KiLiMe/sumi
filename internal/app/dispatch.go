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
		a.SideRow(arg)
	case "setting":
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

var actions map[string]func(*App)

// Menu construction refers back to actions, so a literal would create an initialization cycle.
func init() {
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
		"preferences": (*App).OpenSettings,

		// Search
		"find":         (*App).Find,
		"replace":      (*App).Replace,
		"findNext":     editorAction(editor.FindNext),
		"findPrevious": editorAction(editor.FindPrevious),
		"goToLine":     editorAction(editor.GoToLine),

		// Tabs
		"closeTab":       func(a *App) { a.CloseTab(a.active) },
		"reopenTab":      (*App).reopenTab,
		"recentTab":      (*App).recentTab,
		"closeOtherTabs": (*App).CloseOtherTabs,
		"closeTabsLeft":  (*App).CloseTabsLeft,
		"closeTabsRight": (*App).CloseTabsRight,
		"closeAllTabs":   (*App).CloseAllTabs,
		"nextTab":        (*App).NextTab,
		"previousTab":    (*App).PreviousTab,
		"firstTab":       (*App).FirstTab,
		"lastTab":        (*App).LastTab,
		"copyName":       func(a *App) { mygo.Clipboard.WriteText(filepath.Base(a.current().path)) },
		"copyPath":       func(a *App) { mygo.Clipboard.WriteText(a.current().path) },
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

func editorAction(cmd editor.Command) func(*App) {
	return func(a *App) {
		if a.current().st.Run(cmd) {
			a.redraw()
		}
	}
}
