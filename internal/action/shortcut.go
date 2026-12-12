package action

import (
	"runtime"
	"strings"
)

// Shortcut includes editor-owned bindings without registering them twice.
func (a Action) Shortcut() string {
	key := a.Key
	switch a.ID {
	case "moveLineUp":
		key = "Alt+↑"
	case "moveLineDown":
		key = "Alt+↓"
	case "duplicateLine":
		key = "Alt+Shift+↓"
	case "toggleComment":
		key = "CmdOrCtrl+/"
	}
	mod := "Ctrl"
	if runtime.GOOS == "darwin" {
		mod = "Cmd"
	}
	return strings.ReplaceAll(key, "CmdOrCtrl", mod)
}
