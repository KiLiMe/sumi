package app

import (
	vapp "github.com/vivaui/viva/app"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	uiw "sumi/internal/ui"
)

func (a *App) openEncoding() {
	t := a.current()
	if t == nil || t.loading || (t.isReadOnly() && !t.preview) || t.reloading {
		return
	}
	a.showEncodingDialog(t)
}

func (a *App) openDefaultEncoding() { a.showEncodingDialog(nil) }

func (a *App) encodingTitle() string {
	if a.encodingDialog.ForNewFiles {
		return toolTitle("settingDefaultEncoding")
	}
	return toolTitle("encodingTitle")
}

func (a *App) showEncodingDialog(t *tab) {
	if a.encodingDialog != nil {
		if a.encodingTarget == t {
			a.encodingWindow.raise()
			return
		}
		a.closeEncoding()
	}
	a.encodingTarget = t
	if t == nil {
		a.encodingDialog = uiw.NewEncodingDialog(codec.Encoding(a.settings.DefaultEncoding), a.settings.EncodingUses, false)
		a.encodingDialog.ForNewFiles = true
	} else {
		a.encodingDialog = uiw.NewEncodingDialog(t.enc, a.settings.EncodingUses, t.path != "")
		if t.preview {
			a.encodingDialog.ReopenOnly()
		}
	}
	config := vapp.Config{Title: a.encodingTitle(), Width: 340, Height: 440, MinWidth: 310, MinHeight: 300}
	if !a.openTool(&a.encodingWindow, a.settings.EncodingWindow, config, a.encodingPage, a.closeEncoding) {
		a.encodingDialog = nil
		a.encodingTarget = nil
	}
}

func (a *App) encodingPage() {
	if a.encodingDialog == nil {
		return
	}
	if a.dialog.active {
		uiw.ToolWaiting(false)
		return
	}
	a.encodingWindow.setTitle(a.encodingTitle())
	a.encodingDialog.Draw(a)
}

func (a *App) closeEncoding() {
	if a.encodingDialog == nil {
		return
	}
	a.encodingDialog = nil
	a.encodingTarget = nil
	a.dismiss(&a.encodingWindow, &a.settings.EncodingWindow)
	a.restoreEditorFocus()
	a.redraw()
}

func (a *App) applyEncoding() {
	d, t := a.encodingDialog, a.current()
	if d == nil || !d.ForNewFiles && (t == nil || t != a.encodingTarget || t.reloading) {
		return
	}
	name, ok := d.Choice()
	if !ok {
		return
	}
	if d.ForNewFiles {
		next := a.settings
		next.DefaultEncoding = name
		if a.commitPreferences(next) {
			a.closeEncoding()
		}
		return
	}
	enc := codec.Encoding(name)
	a.closeEncoding()
	if !d.Reopen {
		a.SetEncoding(enc)
		return
	}
	if t.path == "" || !a.allowedEncoding(t, enc) {
		return
	}
	read := func() {
		if a.reloadAs(t, enc, true) {
			a.rememberEncoding(enc)
			a.say(i18n.F("reloaded", map[string]any{"path": t.path}))
		}
	}
	if t.modified() {
		a.ask("reloadTitle", "reloadUnsaved", "reload", true, map[string]any{"name": t.title}, read)
		return
	}
	read()
}

func (a *App) allowedEncoding(t *tab, enc codec.Encoding) bool {
	if a.settingsFile != "" && samePath(t.path, a.settingsFile) && enc != codec.UTF8 && enc != codec.UTF8BOM {
		a.sayError(i18n.T("configEncoding"))
		return false
	}
	return true
}

func (a *App) encodingError(enc codec.Encoding) {
	a.sayError(i18n.F("encodingInvalid", map[string]any{"name": enc.Label()}))
}

func (a *App) rememberEncoding(enc codec.Encoding) {
	if a.settings.EncodingUses == nil {
		a.settings.EncodingUses = make(map[string]int)
	}
	a.settings.EncodingUses[string(enc)]++
	a.saveState()
}

// Conversion changes the next save, never the buffer or disk bytes.
func (a *App) SetEncoding(enc codec.Encoding) {
	t := a.current()
	if t == nil || t.loading || t.isReadOnly() || t.reloading || t.enc == enc || !a.allowedEncoding(t, enc) {
		return
	}
	if err := codec.Check(t.doc.String(), enc); err != nil {
		a.sayError(i18n.F("encodingLoss", map[string]any{"name": enc.Label()}))
		return
	}
	t.enc = enc
	t.encDirty = t.savedEnc != enc
	a.message = ""
	a.rememberEncoding(enc)
	a.redraw()
}
