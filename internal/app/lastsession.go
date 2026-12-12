package app

import (
	"log"
	"path/filepath"

	"github.com/egoist/mygo"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/sys"
)

// lastSessionName is the session the window keeps by itself: the tabs it had
// open when it last closed, with the caret of each. It is a session file like
// the ones the user saves — openable, copyable, editable by hand — kept
// beside settings.json, and the window only writes it on its way out.
const lastSessionName = "last." + sessionExt

// lastSessionFile is where the window keeps its own session, "" when the
// system does not say where the settings live: a session is worth nothing if
// the folder it goes in cannot be found.
func lastSessionFile() string {
	dir, err := sys.ConfigDir()
	if err != nil {
		log.Print(fault.Line(fault.NoSettings, err.Error()))
		return ""
	}
	return filepath.Join(dir, lastSessionName)
}

// saveLastSession writes the tabs the window has open, so that the next start
// has them back. It says nothing to the user: the window is on its way out,
// and the session it keeps for itself is not worth a dialog.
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
		// No tab named a file: there is nothing to come back to, and a
		// session kept from before would open the tabs the user closed.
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
// says whether it opened any: a start with nothing to come back to makes an
// empty tab. A tab whose file is gone, and a session file that cannot be
// read, are the user's business only when there was something to open, so the
// word about them is said rather than shown as a dialog.
func (a *App) restoreLastSession() bool {
	if !a.settings.ResumeSession {
		return false
	}
	path := lastSessionFile()
	if path == "" {
		return false
	}
	// A first start has no session to come back to, which is not a fault and
	// is not said: only a file that is there and cannot be read is.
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

// confirmQuit asks about the tabs that have changes before the window closes,
// once for all of them: the question is about losing work, and the user
// answers it more readily when it names how much.
func (a *App) confirmQuit() bool {
	changed := 0
	for _, t := range a.tabs {
		if t.modified() {
			changed++
		}
	}
	if changed == 0 {
		return true
	}
	return a.confirmChanges("quit", "quitAsk", "saveAllFiles", map[string]any{"count": changed}, a.saveAll)
}

// onClose keeps the session and asks about unsaved work when the window is
// about to close. The session is written after the question: a user who
// changes their mind keeps the tabs they had.
func (a *App) onClose(e *mygo.CloseEvent) {
	if !a.confirmQuit() {
		e.PreventDefault()
		return
	}
	a.closeSettings()
	a.saveLastSession()
	// Every copy belongs to a tab whose text the question above was about: a
	// window that closes with the text discarded leaves no copies behind. A
	// window that is killed never gets here, and its copies stay for the next
	// start.
	a.clearDrafts()
	// The divider drags the width of the pane, which is one of the settings: it
	// is written here, with the window on its way out, so that a drag is not a
	// write of settings.json per pixel.
	if a.sideWidthDirty {
		a.saveSettings()
	}
}
