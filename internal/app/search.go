package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"sumi/internal/i18n"
)

func (a *App) Find()    { a.openSearch(false) }
func (a *App) Replace() { a.openSearch(true) }

func (a *App) openSearch(replace bool) {
	t := a.current()
	if t == nil || t.loading || a.win == nil {
		return
	}
	a.search.Open(t.st, replace)
	a.redraw()
	if a.searchWindow != nil {
		a.setSearchMode(replace)
		a.searchWindow.Focus()
		return
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: searchTitle(replace), Width: 690, Height: searchHeight(replace),
		UseContentSize: true, MinWidth: 620, MinHeight: searchHeight(replace),
		Parent: a.win, SkipTaskbar: true, AutoHideMenuBar: true,
		DisableMinimize: true, DisableMaximize: true,
		Content: ui.View(func(c *ui.Context) {
			a.search.View(c, a.settings.Theme, a.redraw, a.closeSearch, a.setSearchMode)
		}),
	})
	a.searchWindow = w
	w.OnClosed(func() {
		if a.searchWindow == w {
			a.searchWindow = nil
			a.search.Close()
			a.redraw()
		}
	})
}

func searchTitle(replace bool) string {
	if replace {
		return i18n.T("searchReplaceTitle")
	}
	return i18n.T("searchFindTitle")
}

func searchHeight(replace bool) int {
	if replace {
		return 282
	}
	return 220
}

func (a *App) setSearchMode(replace bool) {
	a.search.SetMode(replace)
	if w := a.searchWindow; w != nil {
		w.SetTitle(searchTitle(replace))
		w.SetMinimumSize(620, searchHeight(replace))
		width, height := w.ContentSize()
		if width > 0 && height != searchHeight(replace) {
			w.SetContentSize(width, searchHeight(replace))
		}
		w.Invalidate()
	}
}

func (a *App) closeSearch() {
	if w := a.searchWindow; w != nil {
		w.Close()
	}
}

func (a *App) redrawSearch() {
	if w := a.searchWindow; w != nil {
		w.Invalidate()
	}
}
