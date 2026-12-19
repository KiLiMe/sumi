package app

import (
	vapp "github.com/vivaui/viva/app"

	"sumi/internal/languages"
	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

func (a *App) openSyntax() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	if a.syntaxDialog != nil && a.syntaxDialog.Styles != nil {
		a.closeSyntax()
	}
	if a.syntaxDialog != nil {
		a.syntaxWindow.raise()
		return
	}
	a.syntaxTarget = t
	common, recent := a.SyntaxGroups()
	a.syntaxDialog = uiw.NewSyntaxDialog(t.lang, common, a.settings.AutoSyntax, recent...)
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
	title := "syntaxTitle"
	if a.syntaxDialog.Styles != nil {
		title = "customizeSyntax"
	}
	a.syntaxWindow.setTitle(toolTitle(title))
	a.syntaxDialog.Draw(a)
}

func (a *App) closeSyntax() {
	if a.syntaxDialog == nil {
		return
	}
	bounds := &a.settings.SyntaxWindow
	if a.syntaxDialog.Styles != nil {
		bounds = &store.WindowBounds{}
	}
	a.syntaxDialog = nil
	a.syntaxTarget = nil
	a.dismiss(&a.syntaxWindow, bounds)
	a.restoreEditorFocus()
	a.redraw()
}

func (a *App) applySyntax() {
	d := a.syntaxDialog
	if d == nil {
		return
	}
	if style := d.Styles; style != nil {
		next := *a.syntaxPreferences()
		*next.styles(style.Dark) = style.Styles
		next.Common, next.Recent = style.Common, style.Recent
		if a.saveSyntax(next) {
			a.closeSyntax()
		}
		return
	}
	if a.current() != a.syntaxTarget {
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
	a.SelectSyntax(name)
	a.closeSyntax()
}

func (a *App) SyntaxGroups() ([]string, []string) {
	p := a.syntaxPreferences()
	var common, recent []string
	if p.Common {
		common = languages.Common(a.settings.SyntaxUses)
	}
	if p.Recent {
		recent = p.History
	}
	return common, recent
}

func (a *App) SelectSyntax(name string) {
	if t := a.current(); t == nil || t.loading {
		return
	}
	a.SetLanguage(name)
	if name != "" {
		nextPrefs := *a.syntaxPreferences()
		nextPrefs.remember(name)
		a.saveSyntax(nextPrefs)
		if a.settings.SyntaxUses == nil {
			a.settings.SyntaxUses = make(map[string]int)
		}
		a.settings.SyntaxUses[name]++
		a.stateDirty = true
	}
}

// An empty session field requests detection. Keep an explicit plain-text
// choice distinct so reopening a .go file does not re-enable highlighting.
func (t *tab) savedSyntax() string {
	if t.lang == "" {
		return "plain"
	}
	return t.lang
}
