package app

import (
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/palette"
	"sumi/internal/symbols"
	uiw "sumi/internal/ui"
)

// paletteState is what the command palette holds while it is open: the items
// it was built from, the query typed into it, and which of the kept items
// Enter would run.
type paletteState struct {
	open     bool
	query    string
	selected int
	// all is everything the palette can run: the commands of the menu in the
	// order it lists them, then the symbols of the tab in front as the text
	// reads. The query cuts it down, and it is built as the palette opens so
	// that the symbols are of the text as it is now.
	all []palette.Item
}

// TogglePalette opens the command palette, or closes it where it is open:
// the same action does both, as the settings page's does.
func (a *App) TogglePalette() {
	if a.palette.open {
		a.ClosePalette()
		return
	}
	a.palette = paletteState{open: true, all: a.paletteItems()}
	a.redraw()
}

// ClosePalette closes the palette, leaving what it ran behind it.
func (a *App) ClosePalette() {
	if !a.palette.open {
		return
	}
	a.palette = paletteState{}
	a.redraw()
}

// paletteItems is everything the palette offers: the actions of the catalog,
// named as the menus name them, and the symbols of the tab in front.
func (a *App) paletteItems() []palette.Item {
	items := make([]palette.Item, 0, len(action.All)+16)
	for _, act := range action.All {
		items = append(items, palette.Item{ID: act.ID, Title: i18n.T(act.ID), Detail: keyLabel(act.Key)})
	}
	t := a.current()
	if t == nil {
		return items
	}
	// The commands are few and always in the list; the symbols fill what is
	// left of it, so a long text cannot push a command out.
	room := palette.Limit - len(action.All)
	for _, s := range symbols.Of(a.languageName(), t.buf.String()) {
		if room <= 0 {
			break
		}
		room--
		items = append(items, palette.Item{
			ID:     "symbol:" + strconv.Itoa(s.Line),
			Title:  s.Name,
			Detail: symbolKindLabel(s.Kind),
		})
	}
	return items
}

// symbolKindLabel names what a symbol defines, as the palette says it beside
// the name.
func symbolKindLabel(k symbols.Kind) string {
	switch k {
	case symbols.Func:
		return i18n.T("symbolFunc")
	case symbols.Type:
		return i18n.T("symbolType")
	case symbols.Value:
		return i18n.T("symbolValue")
	case symbols.Heading:
		return i18n.T("symbolHeading")
	}
	return ""
}

// kept is what the query keeps, in the order the palette shows it.
func (a *App) kept() []palette.Item {
	return palette.Match(a.palette.all, a.palette.query)
}

// MovePalette moves the highlighted item by step, and drops the highlight at
// the other end of the list when it runs past it.
func (a *App) MovePalette(step int) {
	n := len(a.kept())
	a.palette.selected = palette.Move(a.palette.selected, n, step)
	a.redraw()
}

// PickPalette runs the item at index of what the query keeps, and closes the
// palette: what it ran shows in the window under it.
func (a *App) PickPalette(index int) {
	items := a.kept()
	if index < 0 || index >= len(items) {
		return
	}
	item := items[index]
	a.ClosePalette()
	a.runPaletteItem(item)
	a.redraw()
}

// runPaletteItem runs a command, or goes to a symbol, whichever the item is.
func (a *App) runPaletteItem(item palette.Item) {
	if line, ok := strings.CutPrefix(item.ID, "symbol:"); ok {
		n, err := strconv.Atoi(line)
		t := a.current()
		if err != nil || t == nil || n < 0 {
			return
		}
		t.st.GoTo(editor.Pos{Line: n})
		return
	}
	a.Do(item.ID)
}

// palettePage is the palette as the view draws it, nil while it is closed.
func (a *App) palettePage() *uiw.CommandPalette {
	if !a.palette.open {
		return nil
	}
	items := a.kept()
	// The query may have cut the list since the highlight moved: the mark
	// stays inside what is shown.
	selected := min(max(a.palette.selected, 0), max(len(items)-1, 0))
	rows := make([]uiw.PaletteItem, len(items))
	for i, it := range items {
		rows[i] = uiw.PaletteItem{ID: it.ID, Title: it.Title, Detail: it.Detail}
	}
	return &uiw.CommandPalette{
		Title:       i18n.T("paletteTitle"),
		Query:       &a.palette.query,
		Placeholder: i18n.T("palettePlaceholder"),
		Items:       rows,
		Selected:    selected,
		Empty:       i18n.T("paletteEmpty"),
		Hint:        i18n.T("paletteHint"),
	}
}

// keyLabel is an accelerator as the menus show it: the Ctrl of the desktops
// on macOS is Cmd, and an action with no default key shows nothing.
func keyLabel(key string) string {
	if key == "" {
		return ""
	}
	if runtime.GOOS == "darwin" {
		return strings.ReplaceAll(key, "CmdOrCtrl", "Cmd")
	}
	return strings.ReplaceAll(key, "CmdOrCtrl", "Ctrl")
}
