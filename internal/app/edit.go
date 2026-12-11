package app

import "github.com/egoist/mygo/ui/editor"

// editorAction is the action of one of the editor's own commands, as the menu
// and the toolbar offer them: the catalog says what the command is called, and
// the editor knows how to do it.
func editorAction(cmd editor.Command) func(*App) {
	return func(a *App) {
		t := a.current()
		if t == nil || !t.st.Run(cmd) {
			return
		}
		a.redraw()
	}
}
