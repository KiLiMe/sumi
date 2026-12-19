package app

import (
	"errors"
	"os"

	vapp "github.com/vivaui/viva/app"

	"sumi/internal/i18n"
	"sumi/internal/sys"
)

func (a *App) saveCopy() {
	t := a.current()
	if t == nil || t.loading || t.reloading || t.preview || t.doc == nil {
		return
	}
	path, err := saveFileDialog(vapp.SaveFileOptions{Title: i18n.T("saveCopy"), SuggestedName: suggestedName(t)})
	if err != nil {
		if !errors.Is(err, vapp.ErrCanceled) {
			a.sayError(err.Error())
		}
		return
	}
	if path == "" {
		return
	}
	dest, err := sys.CopyDestination(path)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	for _, other := range a.tabs {
		if other.path == "" {
			continue
		}
		if samePath(other.path, path) {
			a.sayError(i18n.T("copyTargetOpen"))
			return
		}
		if dest != nil {
			if info, err := sys.Inspect(other.path); err == nil && os.SameFile(info, dest) {
				a.sayError(i18n.T("copyTargetOpen"))
				return
			}
		}
	}
	write := func() {
		if !a.isOpen(t) {
			return
		}
		value := withEnding(t.doc.String(), t.ending)
		if err := sys.WriteTextCopy(path, value, t.enc, dest); err != nil {
			a.sayError(err.Error())
			return
		}
		a.message = ""
		a.confirm(i18n.T("saved"))
	}
	if dest != nil {
		a.ask("overwriteTitle", "copyOverwriteAsk", "overwrite", true, map[string]any{"path": path}, write)
		return
	}
	write()
}
