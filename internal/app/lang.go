package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/i18n"
	"sumi/internal/languages"
)

// languageMenu lists the schemes the editor knows, and plain text above
// them: the languages are data of the editor, not actions, so the catalog
// does not carry them and this menu builds its own items.
func (a *App) languageMenu() *mygo.MenuItem {
	current := a.languageName()
	items := []*mygo.MenuItem{a.languageItem(i18n.T("statusNoLanguage"), "", current)}
	items = append(items, &mygo.MenuItem{Type: mygo.MenuItemSeparator})
	for _, l := range languages.All() {
		items = append(items, a.languageItem(l.Name, l.Name, current))
	}
	return &mygo.MenuItem{Label: i18n.T("languageMenu"), Disabled: !a.enabled("language"), Submenu: items}
}

// languageItem is one scheme, checked when it is the one the tab in front
// is read with. The name is what is compared; the label is what is shown.
func (a *App) languageItem(label, name, current string) *mygo.MenuItem {
	return radioItem("language:"+name, label, name == current, func() { a.SetLanguage(name) })
}

// languageName is the scheme of the tab in front, as the menus and the bar
// know it: "" for a tab the editor highlights nothing in. A text too long a
// line for colors still names the scheme it would be read with.
func (a *App) languageName() string {
	if t := a.current(); t != nil {
		return t.lang
	}
	return ""
}

// SetLanguage reads the tab in front with the scheme name, "" for plain
// text. The choice is the tab's own: opening another file does not change
// it.
func (a *App) SetLanguage(name string) {
	t := a.current()
	if t == nil {
		return
	}
	t.setLanguage(languages.Named(name))
	t.langChosen = true
	a.refresh()
}

// setLanguage reads the tab with l: the buffer highlights it, unless the text
// is one whose line is too long for that, in which case the scheme is only what
// the bar and the menus name and the text stays plain (see longLine). The
// choice is kept either way, so that a save under another name keeps it too,
// and picking a scheme on such a text does not make the editor walk its line
// on every frame.
func (t *tab) setLanguage(l *editor.Language) {
	t.lang = ""
	if l != nil {
		t.lang = l.Name
	}
	if t.unlit {
		l = nil
	}
	t.buf.SetLanguage(l)
}
