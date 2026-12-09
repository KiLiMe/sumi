package ui

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

// SettingKind says how a line of the settings page is chosen.
type SettingKind uint8

const (
	// SettingNumber steps through the values of a number, with the − and +
	// buttons on its line.
	SettingNumber SettingKind = iota
	// SettingChoice picks one of a few named values, with the arrows that
	// step through them.
	SettingChoice
	// SettingSwitch turns something on or off, by a press on what it is.
	SettingSwitch
)

// Setting is one line of the settings page: what it names, what is set now,
// and how to change it.
type Setting struct {
	// Name is the field of the settings the line changes, as settings.json
	// spells it: "fontSize", "theme".
	Name string
	// Label names the line to the user.
	Label string
	// Value is what is set now, as the line shows it.
	Value string
	Kind  SettingKind
}

// SettingsPage is the settings page: a card over the window, a line per
// setting, and the folder settings.json lives in.
type SettingsPage struct {
	// Title is the name of the page.
	Title string
	// Rows are the settings, in the order they are shown.
	Rows []Setting
	// Done is the label of the button that closes the page.
	Done string
	// FileLabel names the folder under the rows, "" for no such line.
	FileLabel string
	// File is the folder settings.json lives in, "" when the system does
	// not say.
	File string
}

// The messages a settings line sends back to the app, one per kind of
// change: an id and its arguments, as the rest of the window says them.
func stepSetting(name string, dir int) string {
	return "settingStep:" + name + ":" + strconv.Itoa(dir)
}

func chooseSetting(name string, dir int) string {
	return "settingChoose:" + name + ":" + strconv.Itoa(dir)
}

func toggleSetting(name string) string { return "settingToggle:" + name }

// settingsPage draws the page over the window, which is dimmed under it:
// what is changed on the page is shown in the window as it changes.
//
// The card is bounded by the window: a window shorter than the settings makes
// the rows scroll, and the button that closes the page stays on it — a card
// that ran past the bottom would hide the one way out.
func settingsPage(c *ui.Context, p SettingsPage, acts Actions) {
	t := c.Theme()
	ui.Overlay(c, func() {
		ui.Box(c).Absolute().Fill().Center().Background(ui.RGBA(0, 0, 0, 0.35)).Children(func() {
			ui.Column(c).Width(460).MaxHeightPercent(94).Padding(20, 18).Gap(2).Radius(10).Background(t.Surface).
				Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.35)).Children(func() {
				ui.Text(c, p.Title).FontSize(15).Bold().TextColor(t.Text).Padding(0, 0, 0, 10)
				ui.Scroll(c).Grow(1).Shrink(1).Width(420).Children(func() {
					for _, row := range p.Rows {
						settingLine(c, t, row, acts)
					}
				})
				if p.File != "" {
					ui.Text(c, p.FileLabel+" "+p.File).FontSize(11).SingleLine().Ellipsis("…").
						TextColor(t.TextMuted).Padding(0, 10, 0, 0)
				}
				ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Padding(0, 12, 0, 0).Children(func() {
					button(c, t, p.Done, func() { acts.Do("preferences") })
				})
			})
		})
	})
}

// settingLine draws one line: its name on the left and what is set now on
// the right, with what changes it beside it. A switch answers a press on the
// whole line, since the line is what it turns over.
func settingLine(c *ui.Context, t *ui.Theme, row Setting, acts Actions) {
	line := ui.Row(c).FillWidth().Height(32).AlignItems(ui.Center)
	if row.Kind == SettingSwitch {
		line.OnClick(func() { acts.Do(toggleSetting(row.Name)) })
	}
	line.Children(func() {
		ui.Text(c, row.Label).FontSize(13).SingleLine().TextColor(t.Text).Grow(1)
		switch row.Kind {
		case SettingNumber, SettingChoice:
			// The arrows carry the name of what they move, so that a reader
			// of the page hears which line they belong to.
			change := stepSetting
			if row.Kind == SettingChoice {
				change = chooseSetting
			}
			step := func(dir int, glyph string) {
				b := ui.Box(c).Size(24, 24).Radius(4).Center().Label(row.Label + " " + glyph).Shrink(0).
					Background(t.Surface).OnClick(func() {
					acts.Do(change(row.Name, dir))
				})
				if b.Hovered() {
					b.Background(t.Border)
				}
				b.Children(func() {
					ui.Text(c, glyph).FontSize(12).TextColor(t.Text)
				})
			}
			step(-1, "◂")
			ui.Text(c, row.Value).FontSize(13).SingleLine().Width(96).TextAlign(ui.Center).
				TextColor(t.Accent)
			step(1, "▸")
		case SettingSwitch:
			// The line itself answers the press; the chip only shows what is
			// set, lit when it is on.
			chip := ui.Box(c).Height(24).Padding(8, 4).Radius(4).Center().
				Background(t.Surface)
			if line.Hovered() {
				chip.Background(t.Border)
			}
			chip.Children(func() {
				ui.Text(c, row.Value).FontSize(13).TextColor(t.Accent)
			})
		}
	})
}

// button is a pressable label, as the page's one button is.
func button(c *ui.Context, t *ui.Theme, label string, on func()) {
	b := ui.Box(c).Height(28).Padding(14, 4).Radius(5).Center().Label(label).
		Background(t.Surface).OnClick(on)
	if b.Hovered() {
		b.Background(t.Border)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(13).TextColor(t.Text)
	})
}
