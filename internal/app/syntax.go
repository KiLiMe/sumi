package app

import (
	vapp "github.com/vivaui/viva/app"

	"sumi/internal/languages"
	uiw "sumi/internal/ui"
)

func (a *App) openSyntax() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	if a.syntaxDialog != nil {
		a.syntaxWindow.raise()
		return
	}
	a.syntaxTarget = t
	a.syntaxDialog = uiw.NewSyntaxDialog(t.lang, languages.Common(a.settings.SyntaxUses), a.settings.AutoSyntax)
	config := vapp.Config{Title: toolTitle("syntaxTitle"), Width: 340, Height: 440, MinWidth: 310, MinHeight: 300}
	if !a.openTool(&a.syntaxWindow, a.settings.SyntaxWindow, config, a.syntaxPage, a.closeSyntax) {
		a.syntaxDialog = nil
		a.syntaxTarget = nil
	}
}

func (a *App) syntaxPage() {
	if a.syntaxDialog == nil {
		return
	}
	if a.dialog.active {
		uiw.ToolWaiting(false)
		return
	}
	a.syntaxWindow.setTitle(toolTitle("syntaxTitle"))
	a.syntaxDialog.Draw(a)
}

func (a *App) closeSyntax() {
	if a.syntaxDialog == nil {
		return
	}
	a.syntaxDialog = nil
	a.syntaxTarget = nil
	a.dismiss(&a.syntaxWindow, &a.settings.SyntaxWindow)
	a.restoreEditorFocus()
	a.redraw()
}

func (a *App) applySyntax() {
	d := a.syntaxDialog
	if d == nil || a.current() != a.syntaxTarget {
		return
	}
	name, ok := d.Choice()
	if !ok {
		return
	}
	next := a.settings
	next.AutoSyntax = d.Auto
	if d.Default {
		next.DefaultSyntax = name
	}
	if (next.AutoSyntax != a.settings.AutoSyntax || next.DefaultSyntax != a.settings.DefaultSyntax) && !a.commitPreferences(next) {
		return
	}
	a.SetLanguage(name)
	if name != "" {
		if a.settings.SyntaxUses == nil {
			a.settings.SyntaxUses = make(map[string]int)
		}
		a.settings.SyntaxUses[name]++
		a.stateDirty = true
	}
	a.closeSyntax()
}

// An empty session field requests detection. Keep an explicit plain-text
// choice distinct so reopening a .go file does not re-enable highlighting.
func (t *tab) savedSyntax() string {
	if t.lang == "" {
		return "plain"
	}
	return t.lang
}
