package app

import (
	"log"
	"time"

	"sumi/internal/sys"
)

// armAutoSave sets the timer of the periodic save: the setting counts
// minutes between saves, and zero means only when the user asks.
func (a *App) armAutoSave() {
	if a.autoSaveTimer != nil {
		a.autoSaveTimer.Stop()
		a.autoSaveTimer = nil
	}
	if a.settings.AutoSaveMinutes <= 0 || a.win == nil {
		return
	}
	minutes := time.Duration(a.settings.AutoSaveMinutes) * time.Minute
	a.autoSaveTimer = time.AfterFunc(minutes, func() {
		a.post(func() {
			a.autoSaveTimer = nil
			a.autoSave()
			a.armAutoSave()
		})
	})
}

// autoSave writes every text that has changes to its own file, without a
// question. A text with no file, or one whose file another program changed,
// is left alone.
func (a *App) autoSave() {
	for _, t := range a.tabs {
		if !t.modified() || t.path == "" || t.loading || t.saving || t.isReadOnly() {
			continue
		}
		if st, err := sys.Stat(t.path); err != nil || st != t.stamp {
			log.Print("autosave: " + t.path + " was changed or removed by another program, so it is not saved")
			continue
		}
		a.writeTab(t, t.path)
	}
}
