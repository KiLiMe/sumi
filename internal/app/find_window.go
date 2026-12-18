package app

import (
	vapp "github.com/vivaui/viva/app"

	uiw "sumi/internal/ui"
)

func findTitle(t *tab) string {
	if t.find.Replacing {
		return toolTitle("searchReplaceTitle")
	}
	return toolTitle("searchFindTitle")
}

const (
	findHeight    = 300
	replaceHeight = 360
)

func (a *App) showFindWindow(t *tab) {
	w := &a.findWindow
	height := findHeight
	if t.find.Replacing {
		height = replaceHeight
	}
	// Without global window frames the GTK shell also lacks SetSize. Reserve
	// room for replacement controls before the user switches modes.
	if _, ok := a.win.Frame(); !ok {
		height = replaceHeight
	}
	title := findTitle(t)
	if w.win != nil {
		w.setTitle(title)
		// Keep a manually resized window at the user's chosen height.
		if f, ok := w.win.Frame(); ok && int(f.Height) != height && (f.Height == findHeight || f.Height == replaceHeight) {
			_ = w.win.SetSize(int(f.Width), height)
		}
		w.raise()
		return
	}
	saved := a.settings.FindWindow
	if saved.Height == findHeight || saved.Height == replaceHeight {
		saved.Height = height
	}
	config := vapp.Config{Title: title, Width: 540, Height: height, MinWidth: 440, MinHeight: 260}
	if !a.openTool(w, saved, config, a.findPage, a.FindClose) {
		a.findTarget = nil
		t.find.CloseDialog()
	}
}

// The tool follows the active document. Only the two strings and mode travel
// with it; offsets, highlights and selection scope belong to one document.
func (a *App) followFindTarget() {
	old, t := a.findTarget, a.current()
	if old == nil || old == t {
		return
	}
	if t == nil {
		a.closeFindDialog(old)
		return
	}
	f := &old.find
	replacing := f.Replacing
	a.storeFindOptions(old)
	f.CloseDialog()
	a.beginFind(t, false)
	next := &t.find
	next.QueryField.SetText(f.Session.Query.String())
	next.ReplacementField.SetText(f.Session.Replacement.String())
	next.Replacing = replacing
	next.ReplaceInitialized = next.ReplaceInitialized || replacing
	next.FocusQuery = true
	next.Session.Update(t.doc.String())
	a.findWindow.invalidate()
}

func (a *App) syncFind(t *tab) {
	moved, updated := t.find.Sync(t.doc)
	if moved {
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
	}
	if updated || moved {
		a.redraw()
	}
	a.storeFindOptions(t)
}

func (a *App) findPage() {
	t := a.current()
	if t == nil || !t.find.Open {
		return
	}
	a.findWindow.setTitle(findTitle(t))
	if t.loading || a.dialog.active {
		uiw.ToolWaiting(t.loading)
		return
	}
	a.syncFind(t)
	tab := uiw.Tab{Key: t.key, Find: &t.find, Doc: t.doc, ReadOnly: t.readOnly}
	history := uiw.FindHistory{Queries: a.settings.SearchFindHistory, Replacements: a.settings.SearchReplaceHistory}
	uiw.FindPage(tab, history, a)
}
