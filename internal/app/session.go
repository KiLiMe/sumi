package app

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/session"
	"sumi/internal/sys"
)

// sessionExt is the extension of a session file: a list of files this
// window had open. FeatherPad keeps its sessions in the settings of the
// application; a file is easier to keep beside the notes it names, to copy
// to another machine and to read in a text editor, so sumi writes a file.
const sessionExt = "sumisession"

// sessionFiles is what a session of this window holds: the paths of its
// tabs, in their order, and which of them is in front. A tab that was never
// written has no name to save, so it is not in the list.
func (a *App) sessionFiles() (files []session.File, active int) {
	files = make([]session.File, 0, len(a.tabs))
	for i, t := range a.tabs {
		if t.path == "" {
			continue
		}
		if i == a.active {
			active = len(files)
		}
		files = append(files, session.File{Path: t.path, Caret: t.st.Cursor()})
	}
	return files, active
}

// writeSession writes files as the session at path. The error is the caller's
// to say or to keep quiet about: the session the window keeps for itself is
// written on the way out, where a line in the bar would go unread.
func (a *App) writeSession(path string, files []session.File, active int) error {
	data, err := session.Marshal(session.Session{Files: files, Active: active})
	if err != nil {
		return err
	}
	return sys.WriteWhole(path, data, fault.SaveSession)
}

// SaveSession asks where to write the files the window has open, and writes
// them there. It asks every time: a window can hold several sessions'
// worth of tabs, and which one is being saved is the user's to say.
func (a *App) SaveSession() {
	files, active := a.sessionFiles()
	if len(files) == 0 {
		a.say(i18n.T("sessionNeedsFiles"))
		return
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.win,
		Title:       i18n.T("saveSession"),
		DefaultPath: "session." + sessionExt,
		Filters: []mygo.FileFilter{
			{Name: i18n.T("sessionFile"), Extensions: []string{sessionExt}},
		},
	})
	if err != nil {
		a.say(err.Error())
		return
	}
	if path == "" {
		return
	}
	if err := a.writeSession(path, files, active); err != nil {
		a.say(err.Error())
		return
	}
	a.say(i18n.F("sessionSaved", map[string]any{"count": len(files), "path": path}))
}

// OpenSession asks which session file to open, and opens the files it
// names, in the order it names them. A file of the session that is gone is
// counted rather than silently dropped: the window says what it could not
// open.
func (a *App) OpenSession() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  i18n.T("openSession"),
		Filters: []mygo.FileFilter{
			{Name: i18n.T("sessionFile"), Extensions: []string{sessionExt}},
		},
	})
	if err != nil {
		a.say(err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	for _, path := range paths {
		a.openSession(path)
	}
}

// openSession reads one session file and opens its tabs, and says how it
// went: opening a session the user named is worth a word.
func (a *App) openSession(path string) {
	opened, gone, ok := a.loadSession(path, false)
	if !ok {
		return
	}
	switch {
	case opened == 0:
		a.say(i18n.F("sessionNothingOpened", map[string]any{"count": gone, "path": path}))
	case gone > 0:
		a.say(i18n.F("sessionPartlyOpened", map[string]any{"opened": opened, "gone": gone}))
	default:
		a.say(i18n.F("sessionOpened", map[string]any{"count": opened}))
	}
	a.refresh()
}

// loadSession reads one session file and opens its tabs, and gives how many
// it opened and how many the machine no longer has. ok is false when the
// file could not be read at all, which the user hears of in the status bar,
// or in the log when quiet: the session the window keeps for itself is read
// on the way in, where a line in the bar would be about a file the user did
// not ask for.
func (a *App) loadSession(path string, quiet bool) (opened, gone int, ok bool) {
	say := a.say
	if quiet {
		say = func(line string) { log.Print(line) }
	}
	data, err := sys.ReadWhole(path, fault.OpenSession)
	if err != nil {
		say(err.Error())
		return 0, 0, false
	}
	s, err := session.Parse(data)
	if err != nil {
		say(fault.Line(fault.BadSession, path+": "+err.Error()))
		return 0, 0, false
	}
	files := resolveFiles(s.Files, filepath.Dir(path))
	for i, f := range files {
		if info, err := os.Stat(f.Path); err != nil || info.IsDir() {
			gone++
			continue
		}
		a.open(f.Path)
		// The caret comes back where it was, in a text that may have
		// changed since: SetSelections keeps it inside what is there.
		if t := a.index(f.Path); t >= 0 && f.Caret > 0 {
			a.tabs[t].st.SetSelections(editor.Selection{Anchor: f.Caret, Head: f.Caret})
		}
		if i == s.Active {
			// The tab in front comes back in front; a.open leaves its tab
			// in front, so the index only has to be found again.
			a.active = a.index(f.Path)
		}
		opened++
	}
	return opened, gone, true
}

// resolveFiles turns a session's paths into paths on this machine: a
// relative path is taken from dir, the folder the session file is in, so a
// session saved beside the files it names works when the folder moves.
func resolveFiles(files []session.File, dir string) []session.File {
	out := make([]session.File, len(files))
	for i, f := range files {
		if !filepath.IsAbs(f.Path) {
			f.Path = filepath.Join(dir, f.Path)
		}
		out[i] = f
	}
	return out
}

// index is the tab editing path, -1 when there is none.
func (a *App) index(path string) int {
	for i, t := range a.tabs {
		if t.path == path {
			return i
		}
	}
	return -1
}
