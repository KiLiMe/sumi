package ui

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// toolbarIcons are the toolbar's icons, by the id of the action each stands
// for: an action without an icon stays in the menu. The toolbar shows them
// in the catalog's order, so the catalog stays the one place that says
// where an action sits.
//
// They are drawn on a 16 point grid with a hairline stroke, the way the
// system's own toolbars draw theirs: at the size the toolbar shows them a
// thicker line on a larger grid fills the small curves in — the old 24
// point undo read as a ring rather than an arrow.
var toolbarIcons = map[string]string{
	"newFile":    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 1.5H9.5L12.5 4.5V14.5H3.5V1.5Z"/><path d="M9.5 1.5V4.5H12.5"/><path d="M8 7.5V11.5"/><path d="M6 9.5H10"/></svg>`,
	"openFile":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><path d="M2 3.5H6.2L7.7 5H14V13H2V3.5Z"/></svg>`,
	"saveFile":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 2H11.5L13.5 4V13.5H2.5V2Z"/><rect x="5" y="2" width="5" height="3.5"/><rect x="4.5" y="8.5" width="7" height="5"/></svg>`,
	"reloadFile": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><path d="M13 8A5 5 0 1 1 11 3.9"/><path d="M13.5 2.5V6.5H9.5"/></svg>`,
	"undo":       `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><path d="M5.5 3.5L2.5 6.5L5.5 9.5"/><path d="M2.5 6.5H9.5C11.7 6.5 13.5 8.3 13.5 10.5C13.5 12.2 12.3 13.5 10.5 13.5H8"/></svg>`,
	"redo":       `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><path d="M10.5 3.5L13.5 6.5L10.5 9.5"/><path d="M13.5 6.5H6.5C4.3 6.5 2.5 8.3 2.5 10.5C2.5 12.2 3.7 13.5 5.5 13.5H8"/></svg>`,
	"cut":        `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><circle cx="4.5" cy="11.5" r="2"/><circle cx="11.5" cy="11.5" r="2"/><path d="M6 10L12 3"/><path d="M10 10L4 3"/></svg>`,
	"copy":       `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><rect x="5.5" y="5.5" width="8" height="8" rx="1"/><path d="M10.5 5.5V3.5C10.5 2.95 10.05 2.5 9.5 2.5H3.5C2.95 2.5 2.5 2.95 2.5 3.5V9.5C2.5 10.05 2.95 10.5 3.5 10.5H5.5"/></svg>`,
	"paste":      `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"><rect x="3.5" y="3" width="9" height="11" rx="1"/><path d="M6 3V2C6 1.72 6.22 1.5 6.5 1.5H9.5C9.78 1.5 10 1.72 10 2V3H6Z"/></svg>`,
}

// newTabIcon is the cross of the button that opens a tab: it runs an action
// the toolbar already has (newFile), so it stands outside toolbarIcons,
// which is keyed by action.
var newTabIcon = sync.OnceValue(func() *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"><path d="M6 1.5V10.5"/><path d="M1.5 6H10.5"/></svg>`))
})

// icons is toolbarIcons parsed, made once: the toolbar draws them every frame,
// and a path is parsed once per run.
var icons = sync.OnceValue(func() map[string]*ui.SVG {
	out := make(map[string]*ui.SVG, len(toolbarIcons))
	for id, src := range toolbarIcons {
		out[id] = ui.MustParseSVG([]byte(src))
	}
	return out
})

// iconOf returns the icon of the action id, if the toolbar shows it.
func iconOf(id string) (*ui.SVG, bool) {
	i, ok := icons()[id]
	return i, ok
}
