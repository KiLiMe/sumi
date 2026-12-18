package app

import (
	"github.com/vivaui/viva/gfx"

	"sumi/internal/i18n"
	"sumi/internal/sys"
)

// The desktop asks whether a drop is welcome before sending any paths.
func (a *App) fileDrop(event gfx.FileDropEvent) gfx.EventResult {
	if a.closing || a.dialog.active {
		return gfx.EventResult{}
	}
	switch event.Phase {
	case gfx.FileDropOver:
		return gfx.EventResult{Handled: true}
	case gfx.FileDropDrop:
		if len(event.Paths) == 0 {
			return gfx.EventResult{}
		}
		a.clearPalette()
		a.dropPaths = append(a.dropPaths, event.Paths...)
		a.continueDrop()
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	return gfx.EventResult{}
}

// A binary-file prompt owns the dialog until it is answered. Resume the
// remaining paths afterwards, including when the user skipped that file.
func (a *App) continueDrop() {
	for len(a.dropPaths) > 0 && !a.dialog.active && !a.closing {
		path := a.dropPaths[0]
		a.dropPaths = a.dropPaths[1:]
		if path == "" {
			continue
		}
		info, err := sys.Inspect(path)
		if err == nil && info.IsDir() {
			a.revealSide()
			a.showSide(path)
			continue
		}
		if err == nil && !info.Mode().IsRegular() {
			a.sayError(i18n.F("openFailed", map[string]any{"path": path}))
			continue
		}
		a.openInspected(path, info, err, "")
	}
	if len(a.dropPaths) == 0 {
		a.dropPaths = nil
	}
}
