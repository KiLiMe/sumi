package app

import (
	"strconv"
	"strings"

	"github.com/vivaui/viva/text"

	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/palette"
	"sumi/internal/symbols"
	uiw "sumi/internal/ui"
)

// paletteState is the command palette over the window: whether it is open,
// what was typed into it, and the items the query kept.
type paletteState struct {
	title     string
	fileList  string
	open      bool
	wasOpen   bool
	query     string
	lastQuery string
	selected  int
	all       []palette.Item
	kept      []palette.Item
}

// TogglePalette opens the command palette, or closes it where it is open.
func (a *App) TogglePalette() {
	if a.palette.open {
		a.ClosePalette()
		return
	}
	a.palette.open = true
	a.palette.all = a.paletteItems()
	a.palette.query = ""
	a.palette.lastQuery = ""
	a.palette.selected = 0
	a.filterPalette("")
	a.redraw()
}

// clearPalette drops what the open palette holds.
func (a *App) clearPalette() {
	a.palette.title = ""
	a.palette.fileList = ""
	a.palette.open = false
	a.palette.kept = nil
	a.palette.all = nil
	a.palette.wasOpen = false
}

// ClosePalette closes the palette, leaving what it ran behind it.
func (a *App) ClosePalette() {
	if !a.palette.open {
		return
	}
	a.clearPalette()
	a.restoreEditorFocus()
	a.redraw()
}

// reconcilePalette looks at what was typed and filters the palette again.
func (a *App) reconcilePalette() {
	p := &a.palette
	if !p.open {
		return
	}
	if p.query != p.lastQuery {
		p.lastQuery = p.query
		a.filterPalette(p.query)
		p.selected = 0
	}
	if n := len(p.kept); p.selected >= n {
		p.selected = max(n-1, 0)
	}
}

// paletteItems is everything the palette offers: the actions of the catalog,
// named as the menus name them, and the symbols of the tab in front.
func (a *App) paletteItems() []palette.Item {
	items := make([]palette.Item, 0, len(action.All)+16)
	for _, act := range action.All {
		if !a.enabled(act.ID) {
			continue
		}
		items = append(items, palette.Item{ID: act.ID, Title: i18n.T(act.ID), Detail: act.Shortcut()})
	}
	return append(items, a.symbolItems()...)
}
func (a *App) symbolItems() []palette.Item {
	var items []palette.Item
	t := a.current()
	if t == nil || t.loading {
		return items
	}
	room := palette.Limit
	for _, s := range symbols.Of(t.lang, t.doc.String()) {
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

// filterPalette rebuilds the item list the query keeps.
func (a *App) filterPalette(query string) {
	a.palette.kept = palette.Match(a.palette.all, query)
}

// MovePalette moves the highlight by step, wrapping at the ends.
func (a *App) MovePalette(step int) {
	a.palette.selected = palette.Move(a.palette.selected, len(a.palette.kept), step)
	a.redraw()
}

// PickPalette runs the item at index of what the query keeps.
func (a *App) PickPalette(index int) {
	if index < 0 || index >= len(a.palette.kept) {
		return
	}
	item := a.palette.kept[index]
	if a.palette.fileList == "" && !strings.HasPrefix(item.ID, "symbol:") && !a.enabled(item.ID) {
		return
	}
	list := a.palette.fileList
	a.clearPalette()
	if list != "" {
		a.open(item.ID)
	} else {
		a.runPaletteItem(item)
	}
	a.restoreEditorFocus()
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
		value := t.doc.String()
		lines := strings.Count(value, "\n") + 1
		if n >= lines {
			n = lines - 1
		}
		offset := text.OffsetAt(value, text.Position{Line: n})
		t.doc.MoveTo(t.doc.RuneIndex(offset), false)
		t.view.Code.Reveal(offset)
		a.takeFocus()
		return
	}
	a.Do(item.ID)
}

// palettePage is the palette as the view draws it.
func (a *App) palettePage() (items []uiw.PaletteItem, selected int, empty, hint string) {
	kept := a.palette.kept
	if len(kept) == 0 {
		return nil, 0, i18n.T("paletteEmpty"), i18n.T("paletteHint")
	}
	items = make([]uiw.PaletteItem, len(kept))
	for i, it := range kept {
		items[i] = uiw.PaletteItem{
			Title:    it.Title,
			Detail:   it.Detail,
			Disabled: a.palette.fileList == "" && !strings.HasPrefix(it.ID, "symbol:") && !a.enabled(it.ID),
		}
	}
	return items, min(max(a.palette.selected, 0), len(items)-1), "", i18n.T("paletteHint")
}
