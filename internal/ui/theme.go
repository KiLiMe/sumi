package ui

import (
	"time"

	"github.com/vivaui/viva/gfx"

	"sumi/internal/languages"
)

// Theme returns the window's theme for the appearance setting: "", "light"
// or "dark", with dark saying what to follow when the setting is the system's.
func Theme(mode string, dark bool) gfx.Theme {
	switch mode {
	case "light":
		return fluentLight()
	case "dark":
		return fluentDark()
	}
	if dark {
		return fluentDark()
	}
	return fluentLight()
}

func fluentLight() gfx.Theme {
	t := gfx.LightTheme()
	t.Background = gfx.RGB(255, 255, 255)
	t.Foreground = gfx.RGB(36, 36, 36)
	t.Card = gfx.RGB(245, 245, 245)
	t.CardForeground = t.Foreground
	t.Popover = gfx.RGB(255, 255, 255)
	t.PopoverForeground = t.Foreground
	t.Muted = gfx.RGB(245, 245, 245)
	t.MutedForeground = gfx.RGB(97, 97, 97)
	t.Border = gfx.RGB(209, 209, 209)
	t.Hover = gfx.RGB(235, 235, 235)
	t.Input = gfx.RGB(255, 255, 255)
	t.Primary = gfx.RGB(15, 108, 189)
	t.PrimaryForeground = gfx.RGB(255, 255, 255)
	t.Secondary = gfx.RGB(240, 240, 240)
	t.SecondaryForeground = t.Foreground
	t.Accent = gfx.RGB(229, 239, 250)
	t.AccentForeground = gfx.RGB(15, 108, 189)
	t.Selection = gfx.RGB(180, 214, 250)
	t.SelectionForeground = gfx.RGB(36, 36, 36)
	t.Ring = gfx.RGB(15, 108, 189)
	t.Metrics.RadiusControl = 4
	t.TooltipDelay = 400 * time.Millisecond
	return t
}

func fluentDark() gfx.Theme {
	t := gfx.DarkTheme()
	t.Background = gfx.RGB(31, 31, 31)
	t.Foreground = gfx.RGB(245, 245, 245)
	t.Card = gfx.RGB(41, 41, 41)
	t.CardForeground = t.Foreground
	t.Popover = gfx.RGB(41, 41, 41)
	t.PopoverForeground = t.Foreground
	t.Muted = gfx.RGB(41, 41, 41)
	t.MutedForeground = gfx.RGB(199, 199, 199)
	t.Border = gfx.RGB(82, 82, 82)
	t.Hover = gfx.RGB(56, 56, 56)
	t.Input = gfx.RGB(41, 41, 41)
	t.Primary = gfx.RGB(71, 158, 245)
	t.PrimaryForeground = gfx.RGB(10, 10, 10)
	t.Secondary = gfx.RGB(56, 56, 56)
	t.SecondaryForeground = t.Foreground
	t.Accent = gfx.RGB(40, 68, 96)
	t.AccentForeground = gfx.RGB(98, 171, 245)
	t.Selection = gfx.RGB(0, 67, 119)
	t.SelectionForeground = gfx.RGB(245, 245, 245)
	t.Ring = gfx.RGB(71, 158, 245)
	t.Metrics.RadiusControl = 4
	t.TooltipDelay = 400 * time.Millisecond
	return t
}

// codePalette is the color of each kind of token in the editor, in the
// appearance of the window.
type codePalette struct {
	keyword  gfx.Color
	typ      gfx.Color
	constant gfx.Color
	function gfx.Color
	str      gfx.Color
	number   gfx.Color
	comment  gfx.Color
	operator gfx.Color
	property gfx.Color
	heading  gfx.Color
	add      gfx.Color
	remove   gfx.Color
	meta     gfx.Color
}

func paletteFor(dark bool) codePalette {
	if dark {
		return codePalette{
			keyword:  gfx.RGB(197, 134, 192),
			typ:      gfx.RGB(78, 201, 176),
			constant: gfx.RGB(86, 156, 214),
			function: gfx.RGB(220, 220, 170),
			str:      gfx.RGB(206, 145, 120),
			number:   gfx.RGB(181, 206, 168),
			comment:  gfx.RGB(106, 153, 85),
			operator: gfx.RGB(212, 212, 212),
			property: gfx.RGB(156, 220, 254),
			heading:  gfx.RGB(86, 156, 214),
			add:      gfx.RGB(106, 200, 120),
			remove:   gfx.RGB(230, 120, 120),
			meta:     gfx.RGB(197, 134, 192),
		}
	}
	return codePalette{
		keyword:  gfx.RGB(175, 0, 219),
		typ:      gfx.RGB(38, 127, 153),
		constant: gfx.RGB(0, 16, 128),
		function: gfx.RGB(121, 94, 38),
		str:      gfx.RGB(163, 21, 21),
		number:   gfx.RGB(9, 134, 88),
		comment:  gfx.RGB(0, 128, 0),
		operator: gfx.RGB(0, 0, 0),
		property: gfx.RGB(0, 16, 128),
		heading:  gfx.RGB(15, 108, 189),
		add:      gfx.RGB(34, 139, 34),
		remove:   gfx.RGB(190, 30, 30),
		meta:     gfx.RGB(175, 0, 219),
	}
}

func (p codePalette) color(k languages.Kind) gfx.Color {
	switch k {
	case languages.Keyword:
		return p.keyword
	case languages.Type:
		return p.typ
	case languages.Constant:
		return p.constant
	case languages.Function:
		return p.function
	case languages.String:
		return p.str
	case languages.Number:
		return p.number
	case languages.Comment:
		return p.comment
	case languages.Operator:
		return p.operator
	case languages.Property:
		return p.property
	case languages.Heading:
		return p.heading
	case languages.Add:
		return p.add
	case languages.Remove:
		return p.remove
	case languages.Meta:
		return p.meta
	}
	return gfx.Color{}
}
