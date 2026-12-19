package store

import "sumi/internal/action"

type Toolbar struct {
	Visible  bool     `json:"visible" toml:"visible"`
	IconSize int      `json:"iconSize" toml:"icon_size" comment:"16 to 32 logical pixels"`
	ShowText bool     `json:"showText" toml:"show_text"`
	Buttons  []string `json:"buttons" toml:"buttons" comment:"Action IDs in display order. Use | for a separator."`
}

func DefaultToolbar() Toolbar {
	return Toolbar{Visible: true, IconSize: 16, Buttons: action.ToolbarStandard()}
}
