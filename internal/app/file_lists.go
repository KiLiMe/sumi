package app

import (
	"path/filepath"
	"slices"

	"sumi/internal/palette"
	"sumi/internal/store"
)

func (a *App) rememberFile(path string) {
	path, err := filepath.Abs(path)
	if err != nil {
		return
	}
	paths := a.settings.RecentFiles
	if len(paths) > 0 && paths[0] == path {
		return
	}
	paths = slices.DeleteFunc(paths, func(p string) bool { return p == path })
	a.settings.RecentFiles = slices.Insert(paths[:min(len(paths), store.MaxRecentFiles-1)], 0, path)
	a.saveHistory()
}

func (a *App) toggleFavorite() {
	t := a.current()
	path, err := filepath.Abs(t.path)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	paths := a.settings.Favorites
	if at := slices.Index(paths, path); at >= 0 {
		paths = slices.Delete(paths, at, at+1)
	} else {
		paths = slices.Insert(paths, 0, path)
	}
	a.settings.Favorites = paths
	a.saveState()
	a.redraw()
}

func (a *App) filePalette(list string) {
	paths := a.settings.RecentFiles
	if list == "favoriteFiles" {
		paths = a.settings.Favorites
	}
	items := make([]palette.Item, 0, len(paths))
	for _, path := range paths {
		items = append(items, palette.Item{ID: path, Title: filepath.Base(path) + "  —  " + filepath.Dir(path)})
	}
	a.palette = paletteState{open: true, fileList: list, all: items}
	a.filterPalette("")
	a.redraw()
}

func (a *App) removeListedFile() {
	p := &a.palette
	if p.fileList == "" || p.selected < 0 || p.selected >= len(p.kept) {
		return
	}
	path := p.kept[p.selected].ID
	remove := func(s string) bool { return s == path }
	if p.fileList == "favoriteFiles" {
		a.settings.Favorites = slices.DeleteFunc(a.settings.Favorites, remove)
		a.saveState()
	} else {
		a.settings.RecentFiles = slices.DeleteFunc(a.settings.RecentFiles, remove)
		a.saveHistory()
	}
	p.all = slices.DeleteFunc(p.all, func(item palette.Item) bool { return item.ID == path })
	a.filterPalette(p.query)
	p.selected = min(p.selected, max(0, len(p.kept)-1))
	a.redraw()
}

func (a *App) isFavorite() bool {
	t := a.current()
	if t == nil || t.path == "" {
		return false
	}
	path, err := filepath.Abs(t.path)
	return err == nil && slices.Contains(a.settings.Favorites, path)
}
