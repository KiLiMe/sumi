package app

import (
	"path/filepath"

	vapp "github.com/vivaui/viva/app"

	"sumi/internal/i18n"
	"sumi/internal/sys"
)

var (
	showPrintPreview = sys.PrintPreview
	openDiskFile     = vapp.OpenPath
	setWindowTopmost = (*vapp.Window).SetAlwaysOnTop
)

func (a *App) printFile() {
	t := a.current()
	if t == nil || t.doc == nil || t.loading || t.reloading || t.preview {
		return
	}
	if err := showPrintPreview(suggestedName(t), t.doc.String()); err != nil {
		a.sayError(i18n.T("printFailed") + " · " + err.Error())
	}
}

func (a *App) toggleAlwaysOnTop() {
	next := !a.alwaysOnTop
	if err := setWindowTopmost(a.win, next); err != nil {
		a.sayError(i18n.T("topmostFailed") + " · " + err.Error())
		return
	}
	a.alwaysOnTop = next
	a.redraw()
}

func (a *App) newWindow() {
	if err := startWindowProcess(independentFlag); err != nil {
		a.sayError(err.Error())
	}
}

func (a *App) launchFile() {
	t := a.current()
	if t == nil || t.loading || t.preview || t.path == "" {
		return
	}
	path, err := filepath.Abs(t.path)
	if err == nil {
		err = openDiskFile(path)
	}
	if err != nil {
		a.sayError(i18n.F("openFailed", map[string]any{"path": t.path}) + " · " + err.Error())
	}
}
