package ui

import (
	"net/url"
	"strconv"

	s "github.com/egoist/mygo/style"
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
	// SettingSelect picks one of a list of choices from a drop-down.
	SettingSelect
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
	// Options are the choices of a select, in the order it lists them.
	Options []string
	Kind    SettingKind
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

func selectSetting(name, value string) string {
	return "settingSelect:" + name + ":" + url.QueryEscape(value)
}

// settingsPage draws the page over the window, which is dimmed under it:
// what is changed on the page is shown in the window as it changes.
//
// The card is bounded by the window: a window shorter than the settings makes
// the rows scroll, and the button that closes the page stays on it — a card
// that ran past the bottom would hide the one way out.
func settingsPage(p SettingsPage, acts Actions) {
	ui.Overlay(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGBA(0, 0, 0, 0.35))).Children(func() {
			ui.Column().Style(s.Width(460), s.MaxHeight(s.Percent(94)), s.Padding(20, 18), s.Gap(2), s.Radius(10),
				s.Background(s.Palette.Surface),
				s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.RGBA(0, 0, 0, 0.35)})).Children(func() {
				ui.Text(p.Title).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.Padding(0, 0, 0, 10))
				ui.ScrollView().Style(s.Grow(1), s.Shrink(1), s.Width(420)).Children(func() {
					for _, row := range p.Rows {
						settingLine(row, acts)
					}
				})
				if p.File != "" {
					ui.Text(p.FileLabel+" "+p.File).Style(s.FontSize(11), s.SingleLine(true), s.Ellipsis("…"),
						s.TextColor(s.Palette.TextMuted), s.Padding(0, 10, 0, 0))
				}
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.Padding(0, 12, 0, 0)).Children(func() {
					pageButton(p.Done, func() { acts.Do("preferences") })
				})
			})
		})
	})
}

// settingLine draws one line: its name on the left and what is set now on
// the right, with what changes it beside it. A switch answers a press on the
// whole line, since the line is what it turns over.
func settingLine(row Setting, acts Actions) {
	line := ui.Row().Style(s.Width(s.Fill), s.Height(32), s.Align(s.Center))
	if row.Kind == SettingSwitch {
		line.OnClick(func() { acts.Do(toggleSetting(row.Name)) })
	}
	line.Children(func() {
		ui.Text(row.Label).Style(s.FontSize(13), s.SingleLine(true), s.TextColor(s.Palette.Text), s.Grow(1))
		switch row.Kind {
		case SettingNumber, SettingChoice:
			// The arrows carry the name of what they move, so that a reader
			// of the page hears which line they belong to.
			change := stepSetting
			if row.Kind == SettingChoice {
				change = chooseSetting
			}
			step := func(dir int, glyph string) {
				ui.Box().
					Style(s.Width(24), s.Height(24), s.Radius(4), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
						s.Cursor(s.CursorPointer), s.Background(s.Palette.Surface),
						s.Hover(s.Background(s.Palette.Border))).
					Label(row.Label + " " + glyph).
					OnClick(func() { acts.Do(change(row.Name, dir)) }).
					Children(func() {
						ui.Text(glyph).Style(s.FontSize(12), s.TextColor(s.Palette.Text))
					})
			}
			step(-1, "◂")
			ui.Text(row.Value).Style(s.FontSize(13), s.SingleLine(true), s.Width(96), s.TextAlign(s.Center),
				s.TextColor(s.Palette.Accent))
			step(1, "▸")
		case SettingSwitch:
			// The line itself answers the press; the chip only shows what is
			// set, lit when it is on.
			ui.Box().Style(s.Height(24), s.Padding(8, 4), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.Surface), s.GroupHover(s.Background(s.Palette.Border))).Children(func() {
				ui.Text(row.Value).Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
			})
		case SettingSelect:
			value := ui.NewSignal(row.Value)
			ui.Select(value, row.Options).
				OnChange(func() { acts.Do(selectSetting(row.Name, value.Peek())) }).
				Style(s.Width(220))
		}
	})
}

// pageButton is a pressable label, as the page's one button is.
func pageButton(label string, on func()) {
	ui.Box().Style(s.Height(28), s.Padding(14, 4), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.Border))).
		Label(label).OnClick(on).
		Children(func() {
			ui.Text(label).Style(s.FontSize(13), s.TextColor(s.Palette.Text))
		})
}
