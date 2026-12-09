package ui

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"sumi/internal/palette"
)

// PaletteItem is one thing the palette offers, as the app built it: a
// command of the menu, or a symbol of the tab in front.
type PaletteItem struct {
	// ID is what running it sends back to the app.
	ID string
	// Title is what is shown, and what the query was matched against.
	Title string
	// Detail is the small text on the right: the default key of a command,
	// the kind of a symbol.
	Detail string
}

// CommandPalette is the palette over the window: a field to type in, and
// what the query kept of the commands and symbols under it.
type CommandPalette struct {
	// Title names the palette.
	Title string
	// Query is the text typed. The field writes it as the keys come, and the
	// app matches it again as the next frame is built: what the query keeps
	// is Items here.
	Query *string
	// Placeholder says what to type, while nothing is.
	Placeholder string
	// Items are what the query kept, in the order they are shown.
	Items []PaletteItem
	// Selected is the item Enter runs, and the one the window scrolls to.
	Selected int
	// Empty is said when the query keeps nothing.
	Empty string
	// Hint is the line under the list: which keys work there.
	Hint string
}

// paletteRows is how many items the card shows at once; the rest of a long
// list is reached by typing, or by walking the ends of the window with the
// arrows.
const paletteRows = 9

// commandPalette draws the palette over everything, as the settings page is:
// the window stays under it, which is where the command it runs will show.
func commandPalette(c *ui.Context, p CommandPalette, acts Actions) {
	t := c.Theme()
	ui.Overlay(c, func() {
		ui.Box(c).Absolute().Fill().Center().Background(ui.RGBA(0, 0, 0, 0.35)).Children(func() {
			ui.Column(c).Width(520).Padding(14, 12).Gap(4).Radius(10).Background(t.Surface).
				Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.35)).Children(func() {
				ui.Text(c, p.Title).FontSize(12).Bold().TextColor(t.TextMuted).Padding(0, 0, 0, 6)
				ui.TextInput(c, p.Query).Width(492).Placeholder(p.Placeholder).Label(p.Title).AutoFocus().
					OnTextKey(func(k ui.TextKey) bool { return paletteKey(k, p.Selected, acts) })
				if len(p.Items) == 0 {
					ui.Text(c, p.Empty).FontSize(13).TextColor(t.TextMuted).Padding(6, 4)
				}
				top, last := palette.Window(len(p.Items), p.Selected, paletteRows)
				for i := top; i < last; i++ {
					paletteLine(c, t, p.Items[i], i == p.Selected, i, acts)
				}
				ui.Text(c, p.Hint).FontSize(11).TextColor(t.TextMuted).Padding(6, 4, 0, 0)
			})
		})
	})
}

// paletteLine draws one item: its title, what it is on the right, and a
// background on the one Enter would run.
func paletteLine(c *ui.Context, t *ui.Theme, it PaletteItem, selected bool, index int, acts Actions) {
	row := ui.Row(c).FillWidth().Height(28).AlignItems(ui.Center).Padding(6, 2).Radius(4)
	switch {
	case selected:
		row.Background(t.Accent)
	case row.Hovered():
		row.Background(t.Border)
	}
	row.OnClick(func() { acts.Do("palettePick:" + strconv.Itoa(index)) })
	row.Children(func() {
		color := t.Text
		if selected {
			color = t.Background
		}
		ui.Text(c, it.Title).FontSize(13).SingleLine().Ellipsis("…").TextColor(color).Grow(1)
		if it.Detail != "" {
			ui.Text(c, it.Detail).FontSize(11).SingleLine().TextColor(color)
		}
	})
}

// paletteKey takes the keys that move through the list and run what is on it,
// before the field types them: the arrows, Enter, Escape and the two keys a
// page turns by.
func paletteKey(k ui.TextKey, selected int, acts Actions) bool {
	switch k.Key {
	case ui.KeyUp:
		acts.Do("paletteMove:-1")
	case ui.KeyDown:
		acts.Do("paletteMove:1")
	case ui.KeyPageUp:
		acts.Do("paletteMove:-" + strconv.Itoa(paletteRows))
	case ui.KeyPageDown:
		acts.Do("paletteMove:" + strconv.Itoa(paletteRows))
	case ui.KeyEnter:
		acts.Do("palettePick:" + strconv.Itoa(selected))
	case ui.KeyEscape:
		acts.Do("paletteClose")
	default:
		return false
	}
	return true
}
