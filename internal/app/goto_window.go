package app

import (
	vapp "github.com/vivaui/viva/app"

	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

const gotoWindowHeight = 150

func (a *App) showGotoWindow(t *tab) {
	config := vapp.Config{
		Title:     toolTitle("goToLine"),
		Width:     430,
		Height:    gotoWindowHeight,
		MinWidth:  360,
		MinHeight: gotoWindowHeight,
	}
	if a.gotoWindow.win != nil {
		a.gotoWindow.raise()
		return
	}
	if !a.openTool(&a.gotoWindow, zeroWindowBounds, config, a.gotoPage, a.closeGotoDialog) {
		t.find.GotoOpen = false
	}
}

func (a *App) gotoPage() {
	t := a.current()
	if t == nil || !t.find.GotoOpen {
		return
	}
	uiw.GotoPage(&t.find, a)
}

func (a *App) closeGotoDialog() {
	if t := a.current(); t != nil {
		t.find.GotoOpen = false
		t.find.GotoInvalid = false
		t.find.GotoInline = false
	}
	a.dismiss(&a.gotoWindow, &zeroWindowBounds)
	a.takeFocus()
	a.redraw()
}

var zeroWindowBounds store.WindowBounds
