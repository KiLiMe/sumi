package app

import "github.com/egoist/mygo/ui/editor"

// Undo runs the editor's undo on the tab in front; Redo, Cut, Copy, Paste
// and SelectAll run their own command the same way. The menu and the
// toolbar say what the command is, and the editor knows how to do it.
func (a *App) Undo()      { a.runEditor(editor.Undo) }
func (a *App) Redo()      { a.runEditor(editor.Redo) }
func (a *App) Cut()       { a.runEditor(editor.Cut) }
func (a *App) Copy()      { a.runEditor(editor.Copy) }
func (a *App) Paste()     { a.runEditor(editor.Paste) }
func (a *App) SelectAll() { a.runEditor(editor.SelectAll) }

// runEditor runs cmd on the tab in front, if it does something.
func (a *App) runEditor(cmd editor.Command) {
	t := a.current()
	if t == nil || !t.st.Run(cmd) {
		return
	}
	a.redraw()
}
