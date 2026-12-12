package app

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/languages"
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
		f := session.File{Path: t.path, Caret: t.st.Cursor(), Encoding: string(t.enc)}
		// The scheme is the file's own unless the user picked it, and a picked
		// one is the only thing reading the file again cannot give back.
		if t.langChosen {
			f.Language = t.lang
		}
		// The zoom is the tab's, and 100% is what the settings say: only a tab
		// drawn at another size has anything to record.
		if zoom := t.zoomOf(); zoom != 100 {
			f.Zoom = zoom
		}
		files = append(files, f)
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
	dir := filepath.Dir(path)
	for i, f := range s.Files {
		// A relative path is taken from the folder the session file is in, so
		// a session saved beside the files it names works when the folder
		// moves.
		file := f.Path
		if !filepath.IsAbs(file) {
			file = filepath.Join(dir, file)
		}
		if info, err := os.Stat(file); err != nil || info.IsDir() {
			gone++
			continue
		}
		a.open(file)
		if at := a.tabIndex(file); at >= 0 {
			a.restoreTab(a.tabs[at], f)
			if i == s.Active {
				// The tab in front comes back in front; a.open leaves its tab
				// in front, so the index only has to be found again.
				a.active = at
			}
		}
		opened++
	}
	return opened, gone, true
}

// restoreTab gives a tab of a session what the file itself does not say: where
// the caret was, the encoding the window was told to write, and a scheme the
// user picked. The caret comes back in a text that may have changed since, and
// SetSelections keeps it inside what is there.
func (a *App) restoreTab(t *tab, f session.File) {
	if f.Encoding != "" {
		if enc, ok := encodingNamed(f.Encoding); ok && enc != t.enc {
			// The file is read in the encoding it names; the window was told
			// to write another, which is a change waiting for a save.
			t.enc = enc
			t.encDirty = true
		}
	}
	if f.Language != "" {
		t.setLanguage(languages.Named(f.Language))
		t.langChosen = true
	}
	if f.Zoom > 0 && f.Zoom != t.zoomOf() {
		t.zoom = f.Zoom
		a.apply(t)
	}
	if f.Caret > 0 {
		t.st.SetSelections(editor.Selection{Anchor: f.Caret, Head: f.Caret})
	}
}

// tabIndex is where the tab editing path sits, -1 when the window has none.
func (a *App) tabIndex(path string) int {
	for i, t := range a.tabs {
		if t.path == path {
			return i
		}
	}
	return -1
}
