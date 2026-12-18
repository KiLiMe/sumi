package app

import (
	"errors"
	"math"
	"path/filepath"
	"slices"

	vapp "github.com/vivaui/viva/app"

	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// sidePane is the file tree beside the editor: the folder it shows, which of
// its folders are opened, and the listing of each folder that has been read.
type sidePane struct {
	shown        bool
	root         string
	dirs         map[string][]sys.DirEntry
	open         map[string]bool
	width        float32
	cachedRows   []uiw.TreeRow
	cachedActive string
}

// rows is what the pane shows, parents before their children.
func (s *sidePane) rows(active string) []uiw.TreeRow {
	if s.cachedRows != nil && active == s.cachedActive {
		return s.cachedRows
	}
	rows := make([]uiw.TreeRow, 0, len(s.dirs[s.root]))
	if s.root == "" {
		return rows
	}
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		for _, e := range s.dirs[dir] {
			path := filepath.Join(dir, e.Name)
			opened := e.IsDir && s.open[path]
			rows = append(rows, uiw.TreeRow{
				Path: path, Name: e.Name, Depth: depth,
				Dir: e.IsDir, Open: opened, Active: !e.IsDir && path == active,
			})
			if opened {
				walk(path, depth+1)
			}
		}
	}
	walk(s.root, 0)
	s.cachedRows, s.cachedActive = rows, active
	return rows
}

// title is the folder the pane shows, "" for none.
func (s *sidePane) title() string {
	if s.root == "" {
		return ""
	}
	return filepath.Base(s.root)
}

// reveal puts the pane in the window at the width of the settings.
func (s *sidePane) reveal(width float32) {
	s.shown = true
	if s.width <= 0 {
		s.width = width
	}
}

// showSide sets the folder the pane shows, reading it and opening it.
func (a *App) showSide(dir string) {
	a.side.root = dir
	a.side.dirs = map[string][]sys.DirEntry{}
	a.side.open = map[string]bool{dir: true}
	a.readSide(dir)
	a.redraw()
}

// revealSide shows the pane at the width of the settings and gives the
// divider that width.
func (a *App) revealSide() {
	a.side.reveal(a.settings.SideWidth)
	if a.side.width > 0 {
		a.sideSplit.Pos = a.side.width
	}
}

// readSide lists dir into the pane, or says why it cannot.
func (a *App) readSide(dir string) {
	a.side.cachedRows = nil
	entries, err := sys.ListDir(dir)
	if err != nil {
		delete(a.side.dirs, dir)
		a.side.open[dir] = false
		a.say(err.Error())
		return
	}
	a.side.dirs[dir] = entries
}

// ToggleSide shows or hides the file tree beside the editor.
func (a *App) ToggleSide() {
	if a.side.shown {
		a.side.shown = false
		a.redraw()
		return
	}
	a.revealSide()
	a.followSide(a.current())
	a.redraw()
}

// OpenFolder asks which folder the file tree shows, and shows it.
func (a *App) OpenFolder() {
	dir, err := openDirPicker(vapp.OpenDirectoryOptions{Title: i18n.T("openFolder")})
	if err != nil {
		if !errors.Is(err, vapp.ErrCanceled) {
			a.say(err.Error())
		}
		return
	}
	if dir == "" {
		return
	}
	a.revealSide()
	a.showSide(dir)
}

// SideRow is a line of the file tree pressed: a folder opens or closes, a
// file comes to the front as a tab.
func (a *App) SideRow(path string) {
	if path == "" {
		return
	}
	info, err := sys.Inspect(path)
	if err != nil {
		a.say(err.Error())
		return
	}
	if info.IsDir() {
		a.side.cachedRows = nil
		if a.side.open[path] {
			a.side.open[path] = false
		} else {
			a.side.open[path] = true
			if _, read := a.side.dirs[path]; !read {
				a.readSide(path)
			}
		}
		a.redraw()
		return
	}
	a.open(path)
	a.redraw()
}

func (a *App) collapseSide() {
	a.side.cachedRows = nil
	for dir := range a.side.open {
		if dir != a.side.root {
			delete(a.side.open, dir)
		}
	}
	a.redraw()
}

// A tree command targets the row under the pointer, even when another
// document is active. In particular it must not open a tab to copy a path.
func (a *App) sideAction(id, path string) {
	if path == "" || a.side.root == "" {
		return
	}
	switch id {
	case "sideCopyName":
		a.copyPathText(filepath.Base(path))
	case "sideCopyPath":
		a.copyPathText(path)
	case "sideCopyRelative":
		relative, err := filepath.Rel(a.side.root, path)
		if err != nil {
			a.say(err.Error())
			return
		}
		a.copyPathText(relative)
	case "sideReveal", "sideShowFolder":
		if id == "sideReveal" {
			path = filepath.Dir(path)
		}
		if err := openPathInShell(path); err != nil {
			a.say(err.Error())
		}
	}
}

// RefreshSide reads the folders of the tree again.
func (a *App) RefreshSide() {
	if a.side.root == "" {
		a.say(i18n.T("sideNoFolder"))
		return
	}
	var open []string
	for dir, isOpen := range a.side.open {
		if isOpen && dir != a.side.root {
			open = append(open, dir)
		}
	}
	slices.Sort(open)
	a.readSide(a.side.root)
	for _, dir := range open {
		if a.side.open[dir] {
			a.readSide(dir)
		}
	}
	a.redraw()
}

// followSide points the tree at the folder of the tab in front when it has
// shown nothing yet.
func (a *App) followSide(t *tab) {
	if !a.side.shown || a.side.root != "" || t == nil || t.path == "" {
		return
	}
	a.showSide(filepath.Dir(t.path))
}

// trackSideWidth keeps the width the divider gives the pane in the settings;
// it is written to the file once, when the window closes.
func (a *App) trackSideWidth() {
	if !a.side.shown || a.sideSplit.Pos <= 0 {
		return
	}
	width := min(max(float32(math.Round(float64(a.sideSplit.Pos))), store.MinSideWidth), store.MaxSideWidth)
	a.side.width = width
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
		Split: &a.sideSplit,
	}
}

// Only the local automatic session restores the folder. A shared session
// cannot make the tree enumerate arbitrary directories.
func (a *App) restoreSide(root string, expanded []string) {
	if info, err := sys.Inspect(root); err != nil || !info.IsDir() {
		return
	}
	a.revealSide()
	a.showSide(root)
	for _, rel := range expanded {
		if !filepath.IsLocal(rel) {
			continue
		}
		path := filepath.Join(root, rel)
		if path == root || !a.side.open[filepath.Dir(path)] {
			continue
		}
		a.side.open[path] = true
		a.readSide(path)
	}
}
