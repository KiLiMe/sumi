package app

import (
	vapp "github.com/vivaui/viva/app"

	uiw "sumi/internal/ui"
)

func (a *App) showSettingsWindow() bool {
	config := vapp.Config{Title: toolTitle("settingsTitle"), Width: 640, Height: 520, MinWidth: 480, MinHeight: 300}
	return a.openTool(&a.settingsWindow, a.settings.SettingsWindow, config, a.settingsPage, a.closeSettings)
}

func (a *App) closeSettings() {
	if !a.settingsOpen {
		return
	}
	a.reconcileSettings()
	a.settingsOpen = false
	a.dismiss(&a.settingsWindow, &a.settings.SettingsWindow)
	a.restoreEditorFocus()
	a.redraw()
}

func (a *App) settingsPage() {
	if !a.settingsOpen {
		return
	}
	if a.dialog.active {
		uiw.ToolWaiting(false)
		return
	}
	a.reconcileSettings()
	a.settingsWindow.setTitle(toolTitle("settingsTitle"))
	uiw.SettingsPage(uiw.SettingsState{
		SettingsRows: a.settingRows(), SettingsQuery: &a.settingsQuery,
		PreviewSize: a.settings.FontSize, SettingsFile: a.settingsFile,
		Group: &a.settingsGroup,
	}, a)
}
