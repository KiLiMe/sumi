package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fluentLight = newFluentLightTheme()
var fluentDark = newFluentDarkTheme()

func newFluentLightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = s.Hex("#ffffff")
	t.Surface = s.Hex("#f5f5f5")
	t.SurfaceHover = s.Hex("#ebebeb")
	t.SurfacePressed = s.Hex("#e0e0e0")
	t.Border = s.Hex("#d1d1d1")
	t.Text = s.Hex("#242424")
	t.TextMuted = s.Hex("#616161")
	t.Accent = s.Hex("#0f6cbd")
	t.AccentHover = s.Hex("#115ea3")
	t.AccentPressed = s.Hex("#0f548c")
	t.AccentText = s.Hex("#ffffff")
	t.Selection = s.Hex("#b4d6fa")
	t.Focus = t.Accent
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	t.Radius = 4
	return t
}

func newFluentDarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#1f1f1f")
	t.Surface = s.Hex("#292929")
	t.SurfaceHover = s.Hex("#383838")
	t.SurfacePressed = s.Hex("#424242")
	t.Border = s.Hex("#525252")
	t.Text = s.Hex("#f5f5f5")
	t.TextMuted = s.Hex("#c7c7c7")
	t.Accent = s.Hex("#479ef5")
	t.AccentHover = s.Hex("#62abf5")
	t.AccentPressed = s.Hex("#77b7f7")
	t.AccentText = s.Hex("#0a0a0a")
	t.Selection = s.Hex("#004377")
	t.Focus = t.Accent
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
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
