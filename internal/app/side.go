package app

import (
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"

	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// sidePane is the file tree beside the editor: the folder it shows, which
// of its folders are opened, and the listing of each folder that has been
// read. A folder is read when it is opened rather than every frame, so a
// large tree costs what it shows, not what it holds.
type sidePane struct {
	shown bool   // the pane is in the window
	root  string // the folder at the top, "" for none
	dirs  map[string][]sys.DirEntry
	open  map[string]bool
	// width is the pane's width, which the divider keeps as it is dragged.
	width float32
}

// rows is what the pane shows, parents before their children: the folders
// that are opened, each followed by what is in it, as deep as the user has
// opened. It reads nothing but what has already been listed.
func (s *sidePane) rows(active string) []uiw.TreeRow {
	rows := make([]uiw.TreeRow, 0, 16)
	if s.root == "" {
		return rows
	}
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		for _, e := range s.dirs[dir] {
			path := filepath.Join(dir, e.Name)
			opened := e.IsDir && s.open[path]
			rows = append(rows, uiw.TreeRow{
				Path:   path,
				Name:   e.Name,
				Depth:  depth,
				Dir:    e.IsDir,
				Open:   opened,
				Active: !e.IsDir && path == active,
			})
			if opened {
				walk(path, depth+1)
			}
		}
	}
	walk(s.root, 0)
	return rows
}

// title is the folder the pane shows, "" for none.
func (s *sidePane) title() string {
	if s.root == "" {
		return ""
	}
	return filepath.Base(s.root)
}

// reveal puts the pane in the window, at the width of the settings: the one the
// divider was left at, or the default of a window that never dragged it.
func (s *sidePane) reveal(width float32) {
	s.shown = true
	if s.width == 0 {
		s.width = width
	}
}

// read lists dir into the pane, or says why it cannot and closes it: a folder
// that cannot be read is one to stop promising to show.
func (a *App) read(dir string) {
	entries, err := sys.ListDir(dir)
	if err != nil {
		delete(a.side.dirs, dir)
		a.side.open[dir] = false
		a.say(err.Error())
		return
	}
	a.side.dirs[dir] = entries
}

// show sets the folder the pane shows, reading it and opening it.
func (a *App) show(dir string) {
	a.side.root = dir
	a.side.dirs = map[string][]sys.DirEntry{}
	a.side.open = map[string]bool{dir: true}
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
	a.side.reveal(a.settings.SideWidth)
	// The pane is about the file in front until the user opens another
	// folder: a window that shows a file should show where it is.
	a.followSide(a.current())
	a.redraw()
}

// OpenFolder asks which folder the file tree shows, and shows it.
func (a *App) OpenFolder() {
	dir, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    a.win,
		Title:     i18n.T("openFolder"),
		Directory: true,
	})
	if err != nil {
		a.say(err.Error())
		return
	}
	if len(dir) == 0 {
		return
	}
	a.side.reveal(a.settings.SideWidth)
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
	if a.side.open[path] {
		a.side.open[path] = false
		a.redraw()
		return
	}
	a.side.open[path] = true
	if _, read := a.side.dirs[path]; !read {
		a.read(path)
	}
	a.redraw()
}

// RefreshSide reads the folders of the tree again: a file another program added
// or removed shows up without folding the folder and opening it, which is the
// only thing the listings of the pane otherwise wait for.
func (a *App) RefreshSide() {
	if a.side.root == "" {
		a.say(i18n.T("sideNoFolder"))
		return
	}
	// The folders that are open keep their shape: each is read again, and one
	// that is gone closes as it does when it is opened. Parents come first, so
	// that what a folder holds is known before it is walked into.
	open := make([]string, 0, len(a.side.open))
	for dir, isOpen := range a.side.open {
		if isOpen && dir != a.side.root {
			open = append(open, dir)
		}
	}
	slices.Sort(open)
	a.read(a.side.root)
	for _, dir := range open {
		if a.side.open[dir] {
			a.read(dir)
		}
	}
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

// trackSideWidth keeps the width the divider gives the pane in the settings: the
// view writes it as the divider is dragged, and it is written to the file once,
// when the window closes. A width past what the settings allow is kept at the
// limit rather than saved as a number Validate would clamp anyway.
func (a *App) trackSideWidth() {
	if a.side.width == 0 {
		return
	}
	width := min(max(float32(math.Round(float64(a.side.width))), store.MinSideWidth), store.MaxSideWidth)
	if width == a.settings.SideWidth {
		return
	}
	a.settings.SideWidth = width
	a.sideWidthDirty = true
}

// sideState is the pane as the view draws it.
func (a *App) sideState() *uiw.Side {
	if !a.side.shown {
		return nil
	}
	active := ""
	if t := a.current(); t != nil {
		active = t.path
	}
	return &uiw.Side{
		Title: a.side.title(),
		Rows:  a.side.rows(active),
		Width: &a.side.width,
	}
}
