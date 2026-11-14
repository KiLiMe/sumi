package app

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"wtedit/internal/i18n"
	"wtedit/internal/sys"
)

// tab is one file the window shows: where it is, what it is called, the
// text, and the editor's state over it.
type tab struct {
	path  string
	title string
	buf   *editor.Buffer
	st    *editor.State
}

// NewFile opens an empty tab.
func (a *App) NewFile() {
	a.tabs = append(a.tabs, a.newTab("", i18n.T("untitled"), ""))
	a.active = len(a.tabs) - 1
	a.message = ""
	a.redraw()
}

// OpenFile asks which file to open.
func (a *App) OpenFile() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  i18n.T("openFile"),
		Filters: []mygo.FileFilter{
			{Name: i18n.T("appName"), Extensions: []string{"*"}},
		},
	})
	if err != nil {
		a.say(err.Error())
		return
	}
	for _, path := range paths {
		a.open(path)
	}
}

// open reads path into a tab: the tab it already has, or a new one in
// place of an empty untitled tab, so that opening a file from a fresh
// window leaves one tab rather than two.
func (a *App) open(path string) {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		a.say(i18n.F("droppedFolder", map[string]any{"path": path}))
		return
	}
	for i, t := range a.tabs {
		if t.path != "" && samePath(t.path, path) {
			a.active = i
			a.redraw()
			return
		}
	}
	data, err := sys.ReadFile(path)
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": path}))
		return
	}
	title := filepath.Base(path)
	if len(a.tabs) == 1 && a.tabs[0].path == "" && !a.tabs[0].buf.Modified() {
		a.tabs[0] = a.newTab(path, title, string(data))
		a.active = 0
	} else {
		a.tabs = append(a.tabs, a.newTab(path, title, string(data)))
		a.active = len(a.tabs) - 1
	}
	a.message = ""
	a.redraw()
}

// SaveFile writes the tab in front to its file, asking where when it has
// none yet.
func (a *App) SaveFile() {
	t := a.current()
	if t == nil {
		return
	}
	if t.path == "" {
		a.SaveFileAs()
		return
	}
	a.save(t, t.path)
}

// SaveFileAs asks where to write the tab in front, and writes it there.
func (a *App) SaveFileAs() {
	t := a.current()
	if t == nil {
		return
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.win,
		Title:       i18n.T("saveFileAs"),
		DefaultPath: t.path,
	})
	if err != nil {
		a.say(err.Error())
		return
	}
	if path == "" {
		return
	}
	if a.save(t, path) {
		t.path = path
		t.title = filepath.Base(path)
		t.buf.SetLanguage(editor.LanguageForText(path, t.buf.String()))
	}
}

// save writes the text of t to path, and says what went wrong when it
// could not.
func (a *App) save(t *tab, path string) bool {
	if err := sys.WriteFile(path, []byte(t.buf.String())); err != nil {
		a.say(i18n.F("saveFailed", map[string]any{"path": path}))
		return false
	}
	t.buf.MarkSaved()
	a.message = ""
	a.redraw()
	return true
}

// CloseTab closes the tab at index. A tab with changes asks first: the text
// is the user's, and the window does not throw it away on one key.
func (a *App) CloseTab(index int) {
	if index < 0 || index >= len(a.tabs) {
		return
	}
	t := a.tabs[index]
	if t.buf.Modified() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:        a.win,
			Type:          mygo.MessageWarning,
			Title:         i18n.T("closeTab"),
			Message:       i18n.F("closeTabAsk", map[string]any{"name": t.title}),
			Buttons:       []string{i18n.T("discard"), i18n.T("cancel")},
			DefaultButton: 1,
			CancelButton:  1,
		})
		if err != nil || res.Button != 0 {
			return
		}
	}
	a.tabs = append(a.tabs[:index], a.tabs[index+1:]...)
	if a.active >= len(a.tabs) {
		a.active = len(a.tabs) - 1
	}
	if a.active < 0 {
		a.active = 0
	}
	a.redraw()
}

// SelectTab brings the tab at index to the front.
func (a *App) SelectTab(index int) {
	if index >= 0 && index < len(a.tabs) {
		a.active = index
		a.redraw()
	}
}

// NextTab and PreviousTab walk the tabs, wrapping around.
func (a *App) NextTab()     { a.stepTab(1) }
func (a *App) PreviousTab() { a.stepTab(-1) }

func (a *App) stepTab(delta int) {
	if len(a.tabs) == 0 {
		return
	}
	a.active = (a.active + delta + len(a.tabs)) % len(a.tabs)
	a.redraw()
}

// current is the tab in front, nil when there is none.
func (a *App) current() *tab {
	if a.active < 0 || a.active >= len(a.tabs) {
		return nil
	}
	return a.tabs[a.active]
}

// samePath tells whether two paths name the same file, as a file opened
// twice through different spellings of its directory still is one tab.
func samePath(a, b string) bool {
	pa, errA := filepath.Abs(a)
	pb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return a == b
	}
	return filepath.Clean(pa) == filepath.Clean(pb)
}
