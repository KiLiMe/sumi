package ui

import (
	"math"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"

	"sumi/internal/i18n"
)

// SettingKind says how a line of the settings page is chosen.
type SettingKind uint8

const (
	// SettingNumber steps through the values of a number, with the − and +
	// buttons on its line.
	SettingNumber SettingKind = iota
	// SettingChoice restricts the field to known options.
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
	Value          string
	Kind           SettingKind
	Group          string
	Options        []string
	Searchable, On bool
	Number         NumberSetting
}

type NumberSetting struct {
	Value, Min, Max, Step float64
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

// settingMessage is what a line of the page sends back to the app: the field
// it changes, and the direction a press took it in — the switches take none,
// since a press on one turns it over whichever way it came.
func settingMessage(name string, dir int) string {
	if dir == 0 {
		return "setting:" + name
	}
	return "setting:" + name + ":" + strconv.Itoa(dir)
}

// settingsPage draws the page over the window, which is dimmed under it:
// what is changed on the page is shown in the window as it changes.
//
// The card is bounded by the window: a window shorter than the settings makes
// the rows scroll, and the button that closes the page stays on it — a card
// that ran past the bottom would hide the one way out.
func settingsPage(c *ui.Context, p SettingsPage, acts Actions) {
	t := c.Theme()
	open := true
	ui.DialogBase(c, &open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(0, 0, 0, 0.35))
		_, height := c.Size()
		panel.Width(480).MaxHeight(height*0.94).Padding(18, 16).Gap(8).Radius(10).Background(t.Surface).Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.35))
		ui.Text(c, p.Title).FontSize(16).Bold().TextColor(t.Text)
		ui.Scroll(c).Grow(1).Shrink(1).FillWidth().Children(func() {
			for _, row := range p.Rows {
				if row.Group != "" {
					ui.Text(c, row.Group).Bold().FontSize(12).TextColor(t.Accent).Padding(0, 10, 0, 4)
				}
				settingLine(c, t, row, acts)
			}
		})
		if p.File != "" {
			ui.Text(c, p.FileLabel+" "+p.File).FontSize(11).SingleLine().TruncateMiddle().Tooltip(p.File).TextColor(t.TextMuted)
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			if p.File != "" {
				for _, id := range []string{"openSettingsFolder", "copySettingsPath"} {
					if ui.Button(c, i18n.T(id)).Clicked() {
						acts.Do(id)
					}
				}
			}
			ui.Box(c).Grow(1)
			if ui.Button(c, p.Done).Clicked() {
				open = false
			}
		})
	})
	if !open {
		acts.Do("preferences")
	}
}

func settingLine(c *ui.Context, t *ui.Theme, row Setting, acts Actions) {
	ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Gap(6).Padding(0, 0, 10, 0).Children(func() {
		label := ui.Text(c, row.Label).FontSize(13).SingleLine().Ellipsis("…").Tooltip(row.Label).TextColor(t.Text).Grow(1)
		switch row.Kind {
		case SettingSwitch:
			toggle := func() { acts.Do(settingMessage(row.Name, 0)) }
			label.OnClick(toggle)
			on := row.On
			ui.Switch(c, &on).Label(row.Label)
			if on != row.On {
				toggle()
			}
		case SettingChoice:
			choice := row.Value
			selectOption := ui.Select
			if row.Searchable {
				selectOption = ui.Combobox
			}
			selectOption(c, &choice, row.Options).Width(194).Label(row.Label)
			from, to := slices.Index(row.Options, row.Value), slices.Index(row.Options, choice)
			if from >= 0 && to >= 0 && from != to {
				acts.Do(settingMessage(row.Name, to-from))
			}
		case SettingNumber:
			n := row.Number
			value := n.Value
			ui.NumberInput(c, &value, n.Min, n.Max, n.Step).Width(128).Label(row.Label)
			if value != n.Value {
				if delta := int(math.Round((value - n.Value) / n.Step)); delta != 0 {
					acts.Do(settingMessage(row.Name, delta))
				}
			}
		}
	})
}
