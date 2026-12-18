package app

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	vapp "github.com/vivaui/viva/app"

	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/session"
	"sumi/internal/sys"
)

// sessionExt is the extension of a session file.
const sessionExt = "sumisession"

// sessionFiles is what a session of this window holds: the paths of its
// tabs, in their order, and which of them is in front.
func (a *App) sessionFiles() (files []session.File, active int) {
	files = make([]session.File, 0, len(a.tabs))
	for i, t := range a.tabs {
		if t.path == "" {
			continue
		}
		if i == a.active {
			active = len(files)
		}
		f := session.File{Path: t.path, Caret: t.doc.Caret(), Encoding: string(t.enc)}
		if t.langChosen {
			f.Language = t.lang
		}
		if zoom := t.zoomOf(); zoom != 100 {
			f.Zoom = zoom
		}
		files = append(files, f)
	}
	return files, active
}

// writeSession writes files as the session at path.
func (a *App) writeSession(path string, files []session.File, active int) error {
	data, err := session.Marshal(session.Session{Files: files, Active: active})
	if err != nil {
		return err
	}
	return sys.WriteWhole(path, data, fault.SaveSession)
}

// SaveSession asks where to write the files the window has open.
func (a *App) SaveSession() {
	files, active := a.sessionFiles()
	if len(files) == 0 {
		a.say(i18n.T("sessionNeedsFiles"))
		return
	}
	path, err := saveFileDialog(vapp.SaveFileOptions{
		Title:            i18n.T("saveSession"),
		SuggestedName:    "session." + sessionExt,
		DefaultExtension: sessionExt,
		Filters: []vapp.FileFilter{
			{Name: i18n.T("sessionFile"), Pattern: "*." + sessionExt},
		},
	})
	if err != nil {
		if !isCanceled(err) {
			a.say(err.Error())
		}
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

// OpenSession asks which session file to open, and opens the files it names.
func (a *App) OpenSession() {
	paths, err := openFileDialog(vapp.OpenFileOptions{
		Title: i18n.T("openSession"),
		Filters: []vapp.FileFilter{
			{Name: i18n.T("sessionFile"), Pattern: "*." + sessionExt},
		},
	})
	if err != nil {
		if !isCanceled(err) {
			a.say(err.Error())
		}
		return
	}
	for _, path := range paths {
		a.openSession(path)
	}
}

// openSession reads one session file and opens its tabs.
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
// it opened and how many the machine no longer has.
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
	selected := -1
	for i, f := range s.Files {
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
				selected = at
			}
		}
		opened++
	}
	if selected >= 0 {
		a.activate(selected)
	}
	return opened, gone, true
}

// restoreTab gives a tab of a session what the file itself does not say:
// where the caret was, the encoding the window was told to write, and a
// scheme the user picked.
func (a *App) restoreTab(t *tab, f session.File) {
	if f.Encoding != "" {
		if enc, ok := encodingNamed(f.Encoding); ok && enc != t.enc {
			t.enc = enc
			t.encDirty = true
		}
	}
	if f.Language != "" {
		a.setTabLanguage(t, languages.Named(f.Language))
		t.langChosen = true
	}
	if f.Zoom > 0 && f.Zoom != t.zoomOf() {
		t.zoom = f.Zoom
	}
	if f.Caret > 0 {
		caret := min(f.Caret, t.doc.RuneCount())
		t.doc.MoveTo(caret, false)
	}
}

// tabIndex is where the tab editing path sits, -1 when the window has none.
func (a *App) tabIndex(path string) int {
	for i, t := range a.tabs {
		if samePath(t.path, path) {
			return i
		}
	}
	return -1
}

func isCanceled(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "canceled") || strings.Contains(err.Error(), "cancelled"))
}
