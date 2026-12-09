package ui

import "github.com/egoist/mygo/ui"

var fluentLight = newFluentLightTheme()
var fluentDark = newFluentDarkTheme()

func newFluentLightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = ui.Hex("#ffffff")
	t.Surface = ui.Hex("#f5f5f5")
	t.SurfaceHover = ui.Hex("#ebebeb")
	t.SurfacePressed = ui.Hex("#e0e0e0")
	t.Border = ui.Hex("#d1d1d1")
	t.Text = ui.Hex("#242424")
	t.TextMuted = ui.Hex("#616161")
	t.Accent = ui.Hex("#0f6cbd")
	t.AccentHover = ui.Hex("#115ea3")
	t.AccentPressed = ui.Hex("#0f548c")
	t.AccentText = ui.Hex("#ffffff")
	t.Selection = ui.Hex("#b4d6fa")
	t.Focus = t.Accent
	t.Radius = 4
	return t
}

func newFluentDarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = ui.Hex("#1f1f1f")
	t.Surface = ui.Hex("#292929")
	t.SurfaceHover = ui.Hex("#383838")
	t.SurfacePressed = ui.Hex("#424242")
	t.Border = ui.Hex("#525252")
	t.Text = ui.Hex("#f5f5f5")
	t.TextMuted = ui.Hex("#c7c7c7")
	t.Accent = ui.Hex("#479ef5")
	t.AccentHover = ui.Hex("#62abf5")
	t.AccentPressed = ui.Hex("#77b7f7")
	t.AccentText = ui.Hex("#0a0a0a")
	t.Selection = ui.Hex("#004377")
	t.Focus = t.Accent
	t.Radius = 4
	return t
}

func fluentTheme(mode string, systemDark bool) *ui.Theme {
	switch mode {
	case "light":
		return fluentLight
	case "dark":
		return fluentDark
	default:
		if systemDark {
			return fluentDark
		}
		return fluentLight
	}
}

func fluentButtonFace(b ui.Element, t *ui.Theme, rest ui.Color) ui.Color {
	switch {
	case b.Pressed():
		return t.SurfacePressed
	case b.Hovered():
		return t.SurfaceHover
	default:
		return rest
	}
}
