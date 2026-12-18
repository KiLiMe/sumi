package app

import (
	"log"
	"path/filepath"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/sys"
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
	if len(files) == 0 {
		if err := sys.Remove(path); err != nil {
			log.Print(fault.Line(fault.SaveSession, err.Error()))
		}
		return
	}
	if err := a.writeSession(path, files, active); err != nil {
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
	if a.closing {
		return
	}
	a.allowClose = allow
	changed := 0
	for _, t := range a.tabs {
		if t.modified() {
			changed++
		}
	}
	if changed == 0 {
		a.finishClose()
		a.allowNow()
		return
	}
	a.closing = true
	a.showDialog(i18n.T("quit"), i18n.F("quitAsk", map[string]any{"count": changed}), []dialogButton{
		{label: i18n.T("discard"), danger: true, run: func() {
			a.finishClose()
			a.allowNow()
		}},
		{label: i18n.T("cancel"), run: func() {
			a.closing = false
			a.allowClose = nil
		}},
		{label: i18n.T("saveAllFiles"), primary: true, run: func() {
			a.closing = false
			a.saveAll(func() {
				a.closing = true
				a.finishClose()
				a.allowNow()
			})
		}},
	})
}

// allowNow lets the window close.
func (a *App) allowNow() {
	a.closing = false
	allow := a.allowClose
	a.allowClose = nil
	if allow != nil {
		allow()
		return
	}
	if a.win != nil {
		a.win.Close()
	}
}
