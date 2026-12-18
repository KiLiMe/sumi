package app

import vapp "github.com/vivaui/viva/app"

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
