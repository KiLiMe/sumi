package app

import (
	"path/filepath"
	"slices"
	"testing"

	"sumi/internal/i18n"
	"sumi/internal/store"
)

func TestFileListsHeadless(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	first, second := filepath.Join(dir, "first.txt"), filepath.Join(dir, "second.txt")
	putConfig(t, first, "one")
	putConfig(t, second, "two")
	a.open(first)
	a.open(second)
	a.Do("toggleFavorite")
	a.open(first)
	a.open(filepath.Join(dir, "missing.txt"))
	if !slices.Equal(a.settings.RecentFiles, []string{first, second}) || !slices.Equal(a.settings.Favorites, []string{second}) || a.checked("toggleFavorite") {
		t.Fatal(a.settings.RecentFiles, a.settings.Favorites)
	}
	b := newApp()
	b.settingsFile = a.settingsFile
	if err := b.readPreferences(); err != nil {
		t.Fatal(err)
	}
	b.NewFile()
	s := openResizeSession(t, b, 1)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(s.Keys("Ctrl+P"))
	check(s.Frame())
	check(s.Type("sec"))
	check(s.Frame())
	check(s.Keys("Enter"))
	check(s.Frame())
	if b.current().path != second || !b.checked("toggleFavorite") || b.settings.RecentFiles[0] != second {
		t.Fatalf("selected %q favorites %v recent %v query %q", b.current().path, b.settings.Favorites, b.settings.RecentFiles, b.palette.query)
	}
	b.Do("favoriteFiles")
	check(s.Frame())
	found := false
	for _, hit := range s.Snapshot().Hits {
		if hit.Label == i18n.T("removeListedFile") {
			found = true
			b := hit.Bounds
			check(s.Click(b.X+b.Width/2, b.Y+b.Height/2))
			break
		}
	}
	if !found {
		t.Fatal("missing remove button")
	}
	check(s.Frame())
	if len(b.settings.Favorites) != 0 || configBytes(t, second) != "two" {
		t.Fatal("delete should only remove favorite", b.settings.Favorites)
	}
	check(s.Keys("Escape"))
	check(s.Frame())
	b.Do("clearRecentFiles")
	if b.enabled("clearRecentFiles") {
		t.Fatal("clear failed")
	}
	c := newApp()
	c.settingsFile = a.settingsFile
	if err := c.readPreferences(); err != nil || len(c.settings.RecentFiles) != 0 || len(c.settings.Favorites) != 0 {
		t.Fatal(err, c.settings.Favorites, c.settings.RecentFiles)
	}
}

func TestRecentLimit(t *testing.T) {
	a := testApp(t)
	a.settings.RecentFiles = make([]string, store.MaxRecentFiles)
	a.rememberFile("foo")
	if len(a.settings.RecentFiles) != store.MaxRecentFiles {
		t.Fatal("unbounded history")
	}
}
