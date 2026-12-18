package app

import (
	"encoding/hex"
	"path/filepath"

	"sumi/internal/codec"
	"sumi/internal/i18n"
)

// Never pass arbitrary bytes to the text layout engine. Hex dumps are
// bounded, cannot be written back, and are not part of a saved workspace.
func (a *App) offerBinaryPreview(path string, data []byte) {
	preview := hex.Dump(data[:min(len(data), codec.SniffBytes)])
	a.ask("binaryFileTitle", "binaryFileAsk", "binaryPreview", false, map[string]any{"name": filepath.Base(path)}, func() {
		if i := a.tabIndex(path); i >= 0 {
			a.activate(i)
			return
		}
		t := a.place(path, codec.Decoded{Text: preview})
		t.preview, t.readOnly = true, true
		a.setTabLanguage(t, nil)
		a.message = ""
	})
}

func (a *App) binaryError(path string) {
	a.sayError(i18n.F("binarySkipped", map[string]any{"name": filepath.Base(path)}))
}
