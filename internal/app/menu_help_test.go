package app

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"sumi/internal/i18n"
)

// TestHelpMenuOffersTheProjectPageThenAbout: the Help menu is the catalog's
// Help group, so the page and the About dialog sit together, with the line
// that says where the app's own actions end.
func TestHelpMenuOffersTheProjectPageThenAbout(t *testing.T) {
	a := newApp()
	var help *mygo.MenuItem
	for _, it := range a.menu().Items() {
		if it.Label == i18n.T("helpMenu") {
			help = it
			break
		}
	}
	if help == nil {
		t.Fatal("the menu bar has no Help menu")
	}
	var got []string
	for _, it := range help.Submenu {
		if it.Type == mygo.MenuItemSeparator {
			got = append(got, "-")
			continue
		}
		got = append(got, it.ID)
	}
	if want := []string{"projectHome", "-", "aboutApp"}; !slices.Equal(got, want) {
		t.Errorf("the Help menu is %v, want %v", got, want)
	}
}

// TestProjectHomeOpensTheProjectPage: choosing the page hands its URL to the
// desktop, which opens the browser.
func TestProjectHomeOpensTheProjectPage(t *testing.T) {
	keep := openExternal
	t.Cleanup(func() { openExternal = keep })
	var got string
	openExternal = func(url string) error {
		got = url
		return nil
	}
	a := newApp()
	a.Do("projectHome")
	if got != projectHomeURL {
		t.Errorf("opened %q, want %q", got, projectHomeURL)
	}
}

// TestProjectHomeSaysWhenItCannotOpen: a desktop with no browser leaves a
// coded line in the status bar rather than failing quietly.
func TestProjectHomeSaysWhenItCannotOpen(t *testing.T) {
	keep := openExternal
	t.Cleanup(func() { openExternal = keep })
	openExternal = func(string) error { return errors.New("no browser") }
	a := newApp()
	a.Do("projectHome")
	if !strings.Contains(a.message, "E307") {
		t.Errorf("the window says %q, want it to name E307", a.message)
	}
}
