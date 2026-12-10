package app

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"sumi/internal/i18n"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// sidePane is the file tree beside the editor: the folder it shows, which
// of its folders are opened, and the listing of each folder that has been
// read. A folder is read when it is opened rather than when the window is
// built, so a large tree costs what it shows, not what it holds.
type sidePane struct {
	shown bool   // the pane is in the window
	root  string // the folder at the top, "" for none
	dirs  map[string][]sys.DirEntry
	// active is the file the tab in front edits, which the tree marks.
	active string
	// view is the pane as the window follows it: the rows at the top, the
	// folders open and the width the divider keeps.
	view *uiw.Side
}

// sideWidth is the width a pane opens at: wide enough for two levels of a
// tree and the names in them, narrow enough to leave the text most of the
// window.
const sideWidth float32 = 220

// rows is what the pane shows directly inside dir, as the tree asks for
// the children of a folder.
func (s *sidePane) rows(dir string) []uiw.TreeRow {
	entries, read := s.dirs[dir]
	if !read {
		// Not read yet: an empty slice says a folder whose listing is still
		// coming, which has the arrow that opens it.
		return []uiw.TreeRow{}
	}
	rows := make([]uiw.TreeRow, 0, len(entries))
	for _, e := range entries {
		path := filepath.Join(dir, e.Name)
		rows = append(rows, uiw.TreeRow{
			Path:   path,
			Name:   e.Name,
			Dir:    e.IsDir,
			Active: !e.IsDir && path == s.active,
		})
	}
	return rows
}

// roots are the rows at the top of the tree.
func (s *sidePane) roots() []uiw.TreeRow {
	if s.root == "" {
		return nil
	}
	return s.rows(s.root)
}

// children are the rows of a folder in the tree, nil for a file: the tree
// asks as it shows them.
func (s *sidePane) children(row uiw.TreeRow) []uiw.TreeRow {
	if !row.Dir {
		return nil
	}
	return s.rows(row.Path)
}

// title is the folder the pane shows, "" for none.
func (s *sidePane) title() string {
	if s.root == "" {
		return ""
	}
	return filepath.Base(s.root)
}

// publish gives the view the rows of the tree as the file in front and the
// folders open make them.
func (s *sidePane) publish() {
	s.view.Title.Set(s.title())
	s.view.Roots.Set(s.roots())
}

// reveal puts the pane in the window, at the width it opens with the first
// time.
func (s *sidePane) reveal() {
	s.shown = true
	if s.view.Width.Peek() == 0 {
		s.view.Width.Set(sideWidth)
	}
}

// opened tells whether the tree shows the folder open.
func (s *sidePane) opened(path string) bool {
	return s.view.Expanded.PeekHas(path)
}

// setOpen opens or closes a folder in the tree.
func (s *sidePane) setOpen(path string, open bool) {
	s.view.Expanded.Set(path, open)
}

// read lists dir into the pane, or says why it cannot.
func (a *App) read(dir string) bool {
	entries, err := sys.ListDir(dir)
	if err != nil {
		delete(a.side.dirs, dir)
		a.side.setOpen(dir, false)
		a.say(err.Error())
		return false
	}
	a.side.dirs[dir] = entries
	a.side.publish()
	return true
}

// show sets the folder the pane shows, reading it and opening it.
func (a *App) show(dir string) {
	a.side.root = dir
	a.side.dirs = map[string][]sys.DirEntry{}
	for _, path := range a.side.view.Expanded.PeekKeys() {
		a.side.setOpen(path, false)
	}
	a.side.setOpen(dir, true)
	a.read(dir)
	a.redraw()
}

// ToggleSide shows or hides the file tree beside the editor.
func (a *App) ToggleSide() {
	if a.side.shown {
		a.side.shown = false
		a.redraw()
		return
	}
	a.side.reveal()
	// The pane is about the file in front until the user opens another
	// folder: a window that shows a file should show where it is.
	if a.side.root == "" {
		if t := a.current(); t != nil && t.path != "" {
			a.show(filepath.Dir(t.path))
		}
	}
	a.redraw()
}

// OpenFolder asks which folder the file tree shows, and shows it.
func (a *App) OpenFolder() {
	dir, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  i18n.T("openFolder"),
	})
	if err != nil {
		a.say(err.Error())
		return
	}
	if len(dir) == 0 {
		return
	}
	a.side.reveal()
	a.show(dir[0])
}

// SideRow is a line of the file tree pressed: a folder opens or closes, a
// file comes to the front as a tab.
func (a *App) SideRow(path string) {
	if path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		a.say(err.Error())
		return
	}
	if !info.IsDir() {
		a.open(path)
		return
	}
	if a.side.opened(path) {
		a.side.setOpen(path, false)
		a.redraw()
		return
	}
	a.side.setOpen(path, true)
	a.read(path)
	a.redraw()
}

// followSide points the tree at the folder of the tab in front when it has
// shown nothing yet, so that a window opened on a file has its folder
// beside it without a second command.
func (a *App) followSide(t *tab) {
	if !a.side.shown || a.side.root != "" || t == nil || t.path == "" {
		return
	}
	a.show(filepath.Dir(t.path))
}

// sideState is the pane as the view draws it, nil when it is hidden.
func (a *App) sideState() *uiw.Side {
	if !a.side.shown {
		return nil
	}
	a.side.active = ""
	if t := a.current(); t != nil {
		a.side.active = t.path
	}
	return a.side.view
}
