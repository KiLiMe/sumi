package app

import (
	"log"
	"path/filepath"
	"slices"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/session"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// lastSessionName is the session the window keeps by itself: the tabs it had
// open when it last closed, with the caret of each.
const lastSessionName = "last." + sessionExt

// lastSessionFile is where the window keeps its own session, "" when the
// system does not say where the settings live.
func lastSessionFile() string {
	dir, err := sys.ConfigDir()
	if err != nil {
		log.Print(fault.Line(fault.NoSettings, err.Error()))
		return ""
	}
	return filepath.Join(dir, lastSessionName)
}

// saveLastSession writes the tabs the window has open, so that the next start
// has them back.
func (a *App) saveLastSession() {
	if !a.settings.ResumeSession {
		return
	}
	path := lastSessionFile()
	if path == "" {
		return
	}
	files, active := a.sessionFiles()
	workspace := session.Session{Files: files, Active: active}
	if a.side.shown && a.side.root != "" {
		workspace.Folder = a.side.root
		for path, open := range a.side.open {
			if !open || path == a.side.root {
				continue
			}
			if rel, err := filepath.Rel(a.side.root, path); err == nil && filepath.IsLocal(rel) {
				workspace.Expanded = append(workspace.Expanded, rel)
			}
		}
		slices.Sort(workspace.Expanded)
	}
	if len(files) == 0 && workspace.Folder == "" {
		if err := sys.Remove(path); err != nil {
			log.Print(fault.Line(fault.SaveSession, err.Error()))
		}
		return
	}
	if err := writeWorkspace(path, workspace); err != nil {
		log.Print(fault.Line(fault.SaveSession, err.Error()))
	}
}

// restoreLastSession opens the tabs the window had when it last closed, and
// says whether it opened any.
func (a *App) restoreLastSession() bool {
	if !a.settings.ResumeSession {
		return false
	}
	path := lastSessionFile()
	if path == "" {
		return false
	}
	if st, err := sys.Stat(path); err != nil || !st.Known() {
		return false
	}
	opened, gone, ok := a.loadSession(path, true)
	if !ok || opened == 0 {
		return false
	}
	if gone > 0 {
		a.say(i18n.F("sessionPartlyOpened", map[string]any{"opened": opened, "gone": gone}))
	}
	return true
}

// requestClose asks about unsaved tabs before the window closes, once for
// all of them, and calls allow when the window may close.
func (a *App) requestClose(allow func()) {
	// The dialog owns the permission to close. Dismissing it drops the
	// callback, even when Escape bypasses the Cancel button.
	if a.dialog.active {
		return
	}
	finish := func(keep bool) {
		a.finishClose(keep)
		if allow != nil {
			allow()
		} else if a.win != nil {
			a.win.Close()
		}
	}
	var changed []*tab
	canKeep := a.settings.KeepUnsaved
	for _, t := range a.tabs {
		if t.modified() {
			changed = append(changed, t)
			canKeep = canKeep && a.draftWanted(t)
		}
	}
	if len(changed) == 0 {
		finish(false)
		return
	}
	choices := make([]uiw.SaveChoice, len(changed))
	dirty := make(map[*tab]bool, len(changed))
	for i, t := range changed {
		choices[i] = uiw.SaveChoice{Title: t.title, Path: t.path, Save: true}
		dirty[t] = true
	}
	message := i18n.F("closeTabAsk", map[string]any{"name": changed[0].title})
	save, discard := "saveFile", "discard"
	if len(changed) > 1 {
		message = i18n.T("quitChoose")
		save, discard = "saveSelected", "discardAll"
	}
	saveSelected := func() {
		var selected []*tab
		for i, c := range choices {
			if c.Save {
				selected = append(selected, changed[i])
			}
		}
		if len(selected) == 0 {
			return
		}
		a.saveTabs(selected, func() {
			// Tabs already chosen to discard may stay dirty; a tab that was
			// clean when the dialog opened and got edited while a save was
			// writing must not be closed with that edit lost.
			for _, t := range a.tabs {
				if t.modified() && !dirty[t] {
					a.redraw()
					return
				}
			}
			finish(false)
		})
	}
	a.showDialog(i18n.T("quit"), message, []dialogButton{
		{label: i18n.T(discard), run: func() { finish(false) }},
		{label: i18n.T("cancel")},
		{label: i18n.T(save), primary: true, run: saveSelected},
	})
	if len(changed) > 1 {
		a.dialog.choices = choices
	}
	if canKeep {
		a.dialog.keepDrafts = func() {
			if a.keepDraftsForExit(changed) {
				finish(true)
			}
		}
	}
}
