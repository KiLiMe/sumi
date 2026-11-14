package app

import (
	"github.com/egoist/mygo"

	"wtedit/internal/action"
	"wtedit/internal/i18n"
)

// menu is the menu bar, built from the action catalog: the id, the group
// and the default key of an action live there, and this package only says
// what choosing one does.
func (a *App) menu() *mygo.Menu {
	run := func(id string) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { a.do(id) }
	}
	item := func(id string) *mygo.MenuItem {
		act, _ := action.ByID(id)
		it := &mygo.MenuItem{ID: id, Label: i18n.T(id), Accelerator: act.Key, Click: run(id)}
		if id == "toggleWrap" {
			it.Type = mygo.MenuItemCheckbox
			it.Checked = a.settings.Wrap
		}
		return it
	}
	group := func(g action.Group, title string) *mygo.MenuItem {
		items := []*mygo.MenuItem{}
		for _, act := range action.In(g) {
			items = append(items, item(act.ID))
		}
		return &mygo.MenuItem{Label: title, Submenu: items}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			{Type: mygo.MenuItemSeparator},
			{Role: mygo.RoleHide},
			{Role: mygo.RoleQuit, Label: i18n.T("quit")},
		}},
		group(action.GroupFile, i18n.T("fileMenu")),
		group(action.GroupEdit, i18n.T("editMenu")),
		{Role: mygo.RoleEditMenu, Label: i18n.T("editMenu")},
		group(action.GroupView, i18n.T("viewMenu")),
		group(action.GroupTab, i18n.T("tabMenu")),
		{Role: mygo.RoleWindowMenu, Label: i18n.T("viewMenu")},
	})
}

// do runs the action of id, from the menu.
func (a *App) do(id string) {
	switch id {
	case "newFile":
		a.NewFile()
	case "openFile":
		a.OpenFile()
	case "saveFile":
		a.SaveFile()
	case "saveFileAs":
		a.SaveFileAs()
	case "closeTab":
		a.CloseTab(a.active)
	case "nextTab":
		a.NextTab()
	case "previousTab":
		a.PreviousTab()
	case "toggleWrap":
		a.ToggleWrap()
	}
}
