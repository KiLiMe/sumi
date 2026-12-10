package app

import (
	"testing"

	"github.com/egoist/mygo"

	"sumi/internal/i18n"
)

// TestFileMenuOffersTheRecentFilesBesideOpen: the recent files are mygo's
// submenu, and it sits right after the action that opens a file rather than
// at the end of the menu, where a menu of one kind of action reads as two.
func TestFileMenuOffersTheRecentFilesBesideOpen(t *testing.T) {
	a := newApp()
	var file *mygo.MenuItem
	for _, it := range a.menu().Items() {
		if it.Label == i18n.T("fileMenu") {
			file = it
			break
		}
	}
	if file == nil {
		t.Fatal("the menu bar has no file menu")
	}
	items := file.Submenu
	open := -1
	for i, it := range items {
		if it.ID == "openFile" {
			open = i
		}
		if it.Role == mygo.RoleOpenRecent {
			if i != open+1 {
				t.Errorf("the recent files sit at %d, want them right after openFile at %d", i, open)
			}
			return
		}
	}
	if open < 0 {
		t.Fatal("the file menu has no open action")
	}
	t.Error("the file menu has no recent files")
}
