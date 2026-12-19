package app

import (
	vapp "github.com/vivaui/viva/app"

	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

func (a *App) customizeToolbar() {
	if a.customizeDialog != nil {
		a.customizeWindow.raise()
		return
	}
	a.customizeDialog = uiw.NewCustomizeDialog(a.settings.Toolbar)
	c := vapp.Config{Title: toolTitle("toolbarTitle"), Width: 720, Height: 510, MinWidth: 610, MinHeight: 390}
	if !a.openTool(&a.customizeWindow, a.customizeBounds, c, a.customizePage, a.closeCustomize) {
		a.customizeDialog = nil
	}
}

func (a *App) customizePage() {
	if a.customizeDialog == nil {
		return
	}
	if a.dialog.active {
		uiw.ToolWaiting(false)
		return
	}
	a.customizeDialog.Draw(a)
}

func (a *App) closeCustomize() {
	if a.customizeDialog == nil {
		return
	}
	a.customizeDialog = nil
	a.dismiss(&a.customizeWindow, &a.customizeBounds)
	a.restoreEditorFocus()
	a.redraw()
}

func (a *App) applyCustomize() {
	if a.customizeDialog == nil {
		return
	}
	next := a.settings
	next.Toolbar = a.customizeDialog.Toolbar
	if a.commitPreferences(next) {
		a.closeCustomize()
	}
}

func togglePreference(toggle func(*store.Settings)) func(*App) {
	return func(a *App) { next := a.settings; toggle(&next); a.commitPreferences(next) }
}
