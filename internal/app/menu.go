package app

import (
	"runtime"

	"github.com/egoist/mygo"

	"sumi/internal/action"
	"sumi/internal/fault"
	"sumi/internal/i18n"
)

// projectHomeURL is the repository the Help menu opens.
const projectHomeURL = "https://github.com/KiLiMe/sumi"

// openExternal is mygo.Shell.OpenExternal; tests replace it so choosing the
// project page does not start a browser.
var openExternal = mygo.Shell.OpenExternal

func (a *App) installMenu() {
	a.history = map[string]bool{"undo": a.enabled("undo"), "redo": a.enabled("redo")}
	mygo.App.SetMenu(a.menu())
}

// menu is the menu bar, built from the action catalog: the id, the group
// and the default key of an action live there, and this package only says
// what choosing one does.
func (a *App) menu() *mygo.Menu {
	run := func(id string) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { a.Do(id) }
	}
	item := func(id string) *mygo.MenuItem {
		act, _ := action.ByID(id)
		it := &mygo.MenuItem{ID: id, Label: i18n.T(id), Accelerator: act.Key, Disabled: !a.enabled(id), Click: run(id)}
		if act.Key == "" && act.Shortcut() != "" {
			it.Label += "    " + act.Shortcut()
		}
		if on, ok := checked[id]; ok {
			it.Type = mygo.MenuItemCheckbox
			it.Checked = on(a)
		}
		return it
	}
	// extra is what the catalog cannot say: a submenu of choices, such as
	// the encodings a file can be written with.
	// insert is group with items placed after the action named after, so a
	// menu can hold a choice beside the action it belongs with rather than
	// at the end. "" appends.
	insert := func(g action.Group, after string, extra ...*mygo.MenuItem) *mygo.MenuItem {
		items := []*mygo.MenuItem{}
		for _, act := range action.In(g) {
			if act.Separator {
				items = append(items, mygo.Separator())
			}
			items = append(items, item(act.ID))
			if act.ID == after {
				items = append(items, extra...)
			}
		}
		if after == "" {
			items = append(items, extra...)
		}
		return &mygo.MenuItem{Label: i18n.T(string(g) + "Menu"), Submenu: items}
	}
	group := func(g action.Group, extra ...*mygo.MenuItem) *mygo.MenuItem {
		return insert(g, "", extra...)
	}
	return mygo.NewMenu(menuItems(
		// The roles are the menus macOS puts on every app: the app menu,
		// the edit menu with its standard items, the window list. Other
		// platforms have no such menus, and mygo would draw them as
		// empty titles beside ours.
		darwinOnly(&mygo.MenuItem{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			{Type: mygo.MenuItemSeparator},
			{Role: mygo.RoleHide},
			{Role: mygo.RoleQuit, Label: i18n.T("quit")},
		}}),
		// The recent files are mygo's submenu: its role has the items
		// added by App.AddRecentDocument, so they are the system's list
		// rather than one sumi keeps.
		insert(action.GroupFile, "openFile", &mygo.MenuItem{Role: mygo.RoleOpenRecent}),
		group(action.GroupEdit),
		darwinOnly(&mygo.MenuItem{Role: mygo.RoleEditMenu, Label: i18n.T("editMenu")}),
		group(action.GroupSearch),
		group(action.GroupView),
		group(action.GroupFormat, mygo.Separator(), a.encodingMenu()),
		a.languageMenu(),
		group(action.GroupTab),
		darwinOnly(&mygo.MenuItem{Role: mygo.RoleWindowMenu, Label: i18n.T("viewMenu")}),
		group(action.GroupHelp),
	))
}

// radioItem is one choice of a menu of choices, ticked when it is the one the
// window has: the encodings and the schemes are data rather than actions, and
// this is how both name them.
func radioItem(id, label string, checked bool, do func()) *mygo.MenuItem {
	return &mygo.MenuItem{
		ID:      id,
		Label:   label,
		Type:    mygo.MenuItemRadio,
		Checked: checked,
		Click:   func(*mygo.MenuItem, *mygo.Window) { do() },
	}
}

// checked are the menu items that carry a mark, and where the mark comes
// from: the window, not the catalog, so it is read as the menu is built.
var checked = map[string]func(*App) bool{
	"toggleWrap":        func(a *App) bool { return a.settings.Wrap },
	"toggleSide":        func(a *App) bool { return a.side.shown },
	"toggleLineNumbers": func(a *App) bool { return a.settings.LineNumbers },
	"toggleWhitespace":  func(a *App) bool { return a.settings.ShowWhitespace },
	"toggleFullScreen":  func(a *App) bool { return a.win != nil && a.win.IsFullScreen() },
}

// darwinOnly keeps it on macOS and drops it elsewhere.
func darwinOnly(it *mygo.MenuItem) *mygo.MenuItem {
	if runtime.GOOS == "darwin" {
		return it
	}
	return nil
}

// menuItems is the items that are not nil, in order.
func menuItems(items ...*mygo.MenuItem) []*mygo.MenuItem {
	out := make([]*mygo.MenuItem, 0, len(items))
	for _, it := range items {
		if it != nil {
			out = append(out, it)
		}
	}
	return out
}

// openProjectHome opens the project's page in the browser. The status bar
// says why when the desktop has no program for it.
func (a *App) openProjectHome() {
	if err := openExternal(projectHomeURL); err != nil {
		a.say(fault.Line(fault.OpenURL, err.Error()))
	}
}

func (a *App) showAbout() {
	if a.win == nil {
		return
	}
	opts := mygo.MessageOptions{
		Parent:  a.win,
		Type:    mygo.MessageInfo,
		Title:   i18n.T("aboutApp"),
		Message: i18n.T("mygo.appDescription"),
	}
	if version := mygo.App.Version(); version != "" {
		opts.Detail = i18n.F("aboutVersion", map[string]any{"version": version})
	}
	_, _ = mygo.Dialog.Message(opts)
}
