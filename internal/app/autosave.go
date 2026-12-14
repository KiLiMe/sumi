package app

import (
	"log"
	"time"

	"sumi/internal/sys"

	"github.com/egoist/mygo"
)

// armAutoSave sets the timer of the periodic save (ADR-024): the setting counts
// minutes between saves, and zero means only when the user asks. It is called
// when the setting changes, when the window starts, and after each save of its
// own.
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
		mygo.RunOnMain(func() {
			a.autoSaveTimer = nil
			a.autoSave()
			a.armAutoSave()
		})
	})
}

// autoSave writes every text that has changes to its own file, as a save would:
// without a question and without a word in the bar, since it runs while the user
// is looking at something else, and a question asked then would be a trap. A
// text with no file, or one whose file another program changed, is left alone —
// a save nobody asked for must not write over someone else's work.
func (a *App) autoSave() {
	for _, t := range a.tabs {
		if !t.modified() || t.path == "" || t.loading || t.st.ReadOnly {
			continue
		}
		// A file another program changed, and one that is no longer there, are
		// both left alone: the first would lose that program's text, and the
		// second would write back a file the user may have deleted.
		if st, err := sys.Stat(t.path); err != nil || st != t.stamp {
			log.Print("autosave: " + t.path + " was changed or removed by another program, so it is not saved")
			continue
		}
		a.save(t, t.path)
	}
}
