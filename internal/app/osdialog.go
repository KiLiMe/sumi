package app

import (
	"path/filepath"

	vapp "github.com/vivaui/viva/app"
)

// The system pickers are variables so that tests can answer them without a
// desktop dialog.
var (
	openFileDialog  = vapp.OpenFiles
	saveFileDialog  = vapp.SaveFile
	openDirPicker   = vapp.OpenDirectory
	clipboardRead   = vapp.ClipboardText
	clipboardWrite  = vapp.SetClipboardText
	openExternalURL = vapp.OpenURL
	openPathInShell = vapp.OpenPath
)

// A native file manager may take time to answer. The windowless driver
// records requests synchronously without contacting the desktop.
func (a *App) revealFile(path string) {
	reveal := func() {
		absolute, err := filepath.Abs(path)
		if err == nil {
			err = vapp.RevealPath(absolute)
		}
		if err != nil {
			a.post(func() { a.sayError(err.Error()) })
		}
	}
	if a.delivery == nil {
		reveal()
		return
	}
	go reveal()
}
