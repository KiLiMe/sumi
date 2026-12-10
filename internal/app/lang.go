package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/i18n"
)

// languageMenu lists the schemes the editor knows, and plain text above
// them: the languages are data of the editor, not actions, so the catalog
// does not carry them and this menu builds its own items.
func (a *App) languageMenu() *mygo.MenuItem {
	current := a.languageName()
	items := []*mygo.MenuItem{a.languageItem(i18n.T("statusNoLanguage"), "", current)}
	items = append(items, &mygo.MenuItem{Type: mygo.MenuItemSeparator})
	for _, l := range editor.Languages() {
		items = append(items, a.languageItem(l.Name, l.Name, current))
	}
	return &mygo.MenuItem{Label: i18n.T("languageMenu"), Submenu: items}
}

// languageItem is one scheme, checked when it is the one the tab in front
// is read with. The name is what is compared; the label is what is shown.
func (a *App) languageItem(label, name, current string) *mygo.MenuItem {
	return radioItem("language:"+name, label, name == current, func() { a.SetLanguage(name) })
}

// languageName is the scheme of the tab in front, as the menus and the bar
// know it: "" for a tab the editor highlights nothing in, which each of them
// names in the language of the window as it shows it.
func (a *App) languageName() string {
	t := a.current()
	if t == nil {
		return ""
	}
	if l := t.buf.Language(); l != nil {
		return l.Name
	}
	return ""
}

// SetLanguage reads the tab in front with the scheme name, "" for plain
// text. The choice is the tab's own: opening another file does not change
// it.
// languageName is the scheme the tab is read with, "" for plain text.
func (t *tab) languageName() string {
	if l := t.buf.Language(); l != nil {
		return l.Name
	}
	return ""
}

func (a *App) SetLanguage(name string) {
	t := a.current()
	if t == nil {
		return
	}
	t.buf.SetLanguage(editor.LanguageNamed(name))
	t.langChosen = true
	// The editor reads the buffer's language as it builds its lines: it
	// shows the new scheme once it is asked to read its state again.
	t.st.Refresh()
	a.refresh()
}
