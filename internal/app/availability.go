package app

import "github.com/egoist/mygo"

// Only history changes independently of the tab and menu refresh cycle.
func (a *App) syncHistory() {
	if a.win == nil || a.history == nil {
		return
	}
	for _, id := range []string{"undo", "redo"} {
		enabled := a.enabled(id)
		if a.history[id] == enabled {
			continue
		}
		if menu := mygo.App.Menu(); menu != nil {
			if item := menu.ItemByID(id); item != nil {
				item.SetEnabled(enabled)
			}
		}
		a.history[id] = enabled
	}
}

// Native accelerators can bypass the UI focus trap. Restrict them to the
// visible dialog while its controls own the keyboard.
func (a *App) enabled(id string) bool {
	if a.palette.open {
		switch id {
		case "commandPalette", "palettePick", "paletteMove", "paletteClose", "quit":
			return true
		}
		return false
	}
	if a.settingsOpen {
		switch id {
		case "preferences", "setting", "openSettingsFolder", "copySettingsPath", "quit":
			return true
		}
		return false
	}
	return a.documentEnabled(id)
}

func (a *App) documentEnabled(id string) bool {
	t := a.current()
	ready := t != nil && !t.loading
	editable := ready && !t.st.ReadOnly
	switch id {
	case "undo":
		return editable && t.buf.CanUndo()
	case "redo":
		return editable && t.buf.CanRedo()
	case "cut", "paste", "replace", "moveLineUp", "moveLineDown", "duplicateLine", "toggleComment", "lineEndingCrLf", "lineEndingLf", "encoding":
		return editable
	case "saveFile", "saveFileAs", "copy", "selectAll", "find", "findNext", "findPrevious", "goToLine", "zoomIn", "zoomOut", "zoomReset", "language":
		return ready
	case "reloadFile":
		return ready && t.path != ""
	case "copyName", "copyPath", "revealFile":
		return t != nil && t.path != ""
	case "saveAllFiles", "closeAllTabs", "closeTab":
		return t != nil
	case "closeOtherTabs", "nextTab", "previousTab":
		return len(a.tabs) > 1
	case "closeTabsLeft", "firstTab":
		return t != nil && a.active > 0
	case "closeTabsRight", "lastTab":
		return t != nil && a.active < len(a.tabs)-1
	}
	return true
}
