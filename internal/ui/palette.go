package ui

import (
	"strconv"

	s "github.com/egoist/mygo/style"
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
	// Query is the text typed. The field writes it as the keys come, and
	// the app matches it again as it changes: what the query keeps is Items
	// here.
	Query *ui.Signal[string]
	// Placeholder says what to type, while nothing is.
	Placeholder string
	// Items are what the query kept, in the order they are shown.
	Items *ui.Signal[[]PaletteItem]
	// Selected is the item Enter runs, and the one the window scrolls to.
	Selected *ui.Signal[int]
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
func commandPalette(p CommandPalette, acts Actions) {
	ui.Overlay(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGBA(0, 0, 0, 0.35))).Children(func() {
			ui.Column().Style(s.Width(520), s.Padding(14, 12), s.Gap(4), s.Radius(10), s.Background(s.Palette.Surface),
				s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.RGBA(0, 0, 0, 0.35)})).Children(func() {
				ui.Text(p.Title).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.Padding(0, 0, 0, 6))
				ui.TextInput(p.Query).
					Placeholder(p.Placeholder).
					OnTextKey(func(k ui.TextKey) bool { return paletteKey(k, p.Selected, acts) }).
					OnChange(func() { acts.Do("paletteQuery") }).
					Label(p.Title).AutoFocus().
					Style(s.Width(492))
				ui.Show(func() bool { return len(p.Items.Get()) == 0 }, func() {
					ui.Text(p.Empty).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Padding(6, 4))
				})
				ui.Dynamic(func() {
					items := p.Items.Get()
					top, last := palette.Window(len(items), p.Selected.Get(), paletteRows)
					for i := top; i < last; i++ {
						paletteLine(items[i], i, p.Selected.Get() == i, acts)
					}
				})
				ui.Text(p.Hint).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(6, 4, 0, 0))
			})
		})
	})
}

// paletteLine draws one item: its title, what it is on the right, and a
// background on the one Enter would run.
func paletteLine(it PaletteItem, index int, selected bool, acts Actions) {
	face := s.Attr{}
	if selected {
		face = s.Background(s.Palette.Accent)
	}
	row := ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center), s.Padding(6, 2), s.Radius(4),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.Border)), face)
	row.OnClick(func() { acts.Do("palettePick:" + strconv.Itoa(index)) })
	row.Children(func() {
		color := s.Palette.Text
		if selected {
			color = s.Palette.Background
		}
		ui.Text(it.Title).Style(s.FontSize(13), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(color), s.Grow(1))
		if it.Detail != "" {
			ui.Text(it.Detail).Style(s.FontSize(11), s.SingleLine(true), s.TextColor(color))
		}
	})
}

// paletteKey takes the keys that move through the list and run what is on it,
// before the field types them: the arrows, Enter, Escape and the two keys a
// page turns by.
func paletteKey(k ui.TextKey, selected *ui.Signal[int], acts Actions) bool {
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
		acts.Do("palettePick:" + strconv.Itoa(selected.Peek()))
	case ui.KeyEscape:
		acts.Do("paletteClose")
	default:
		return false
	}
	return true
}
