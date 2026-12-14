package app

import (
	"cmp"
	"errors"
	"log"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"sumi/internal/codec"
	"sumi/internal/draft"
	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/sys"
)

// draftIndexName is the file in the folder of the copies that says which tab
// each copy belongs to.
const draftIndexName = "index.json"

// draftIdle is how long the text holds still before a copy is written: typing
// is not copied a keystroke at a time.
const draftIdle = time.Second

// draftMax is the longest a change waits while the user keeps typing: a crash
// in the middle of a paragraph keeps the paragraph.
const draftMax = 5 * time.Second

// draftLimit is the size past which a text is not copied: writing a copy of a
// large text every few seconds spends what that text already costs, on a crash
// that may never come (ADR-024).
const draftLimit = 4 << 20

// loadDrafts reads the index of the recovery copies the last window left, or
// clears the copies when the setting that keeps them is off: a window that does
// not keep them leaves nothing behind for the next one to find.
func (a *App) loadDrafts() {
	a.draftIndexRetry = time.Time{}
	a.drafts = draft.Index{}
	if !a.settings.KeepUnsaved {
		if err := sys.ClearDrafts(); err != nil {
			log.Print(err.Error())
		}
		return
	}
	dir, err := sys.DraftsDir()
	if err != nil {
		log.Print(err.Error())
		return
	}
	path := filepath.Join(dir, draftIndexName)
	// A window that never crashed has no index, which is not a fault and is
	// not said.
	if st, err := sys.Stat(path); err != nil || !st.Known() {
		return
	}
	data, err := sys.ReadWhole(path, fault.DraftRead)
	if err != nil {
		log.Print(err.Error())
		return
	}
	ix, err := draft.Parse(data)
	if err != nil {
		log.Print(fault.Line(fault.DraftRead, path+": "+err.Error()))
		return
	}
	a.drafts = ix
}

// restoreDrafts puts the unsaved text of the last window back on screen: the
// copy of a file the session opened goes into that tab, and a copy no tab took
// opens one of its own. It reports how many changes came back, and the window
// says so: more tabs than the window closed with have some explaining to do.
func (a *App) restoreDrafts() int {
	if len(a.drafts.Entries) == 0 {
		return 0
	}
	// The copies come back in the order they were made, so that the tabs sit
	// where they did.
	entries := slices.Clone(a.drafts.Entries)
	slices.SortFunc(entries, func(x, y draft.Entry) int {
		if c := cmp.Compare(x.SavedAt, y.SavedAt); c != 0 {
			return c
		}
		return cmp.Compare(x.ID, y.ID)
	})
	restored := 0
	for _, e := range entries {
		if a.attachDraft(e) {
			restored++
		}
	}
	if restored > 0 {
		a.say(i18n.F("draftsRestored", map[string]any{"count": restored}))
	}
	return restored
}

// attachDraft puts the text of one copy in a tab, and says whether it did.
func (a *App) attachDraft(e draft.Entry) bool {
	dir, err := sys.DraftsDir()
	if err != nil {
		log.Print(err.Error())
		return false
	}
	data, err := sys.ReadBytes(filepath.Join(dir, e.ID))
	if err != nil {
		log.Print(err.Error())
		return false
	}
	t := a.draftTab(e)
	if t == nil {
		return false
	}
	a.putDraft(t, e, codec.DecodeSaved(data, codec.Encoding(e.Encoding)))
	return true
}

// draftTab is the tab a copy belongs in: the one the session opened for its
// file, one opened for the file here, or one made for a text that had no file.
func (a *App) draftTab(e draft.Entry) *tab {
	if e.Path != "" {
		if at := a.tabIndex(e.Path); at >= 0 {
			return a.tabs[at]
		}
		a.open(e.Path)
		if at := a.tabIndex(e.Path); at >= 0 {
			return a.tabs[at]
		}
		// The file is gone and the copy is what is left of it: the tab keeps
		// the name it had, so that saving writes the file again.
		a.place(e.Path, codec.Decoded{})
		return a.current()
	}
	// A tab that was never saved: the empty one a window just started with can
	// take the first of them, the rest need one each.
	if t := a.current(); t != nil && len(a.tabs) == 1 && t.path == "" && !t.modified() {
		return t
	}
	a.NewFile()
	return a.current()
}

// putDraft puts the text of a copy in the tab, as text that was not saved: Set
// rather than Reset, so that the tab says it has changes and the window asks
// about them as it asks about any others.
func (a *App) putDraft(t *tab, e draft.Entry, text string) {
	// The file this text belongs to may be gone: then there is nothing on disk
	// for the ending or the encoding to differ from.
	gone := !t.stamp.Known()
	t.buf.Set(text)
	// The scheme of the file and what a long line makes of it, then the scheme
	// the user picked over them.
	a.longLine(t, text)
	if e.Language != "" {
		t.setLanguage(languages.Named(e.Language))
		t.langChosen = true
	}
	if enc, ok := encodingNamed(e.Encoding); ok {
		t.enc = enc
	}
	if e.Ending != "" {
		t.ending = e.Ending
	}
	if gone {
		t.savedEnding = t.ending
	}
	if st := (sys.Stamp{Size: e.Size, Written: e.Written}); st.Known() {
		// The file looked like this when the copy was made: a file that moved
		// since is one the window asks about before writing over it (ADR-010).
		t.stamp = st
	}
	t.draftID = e.ID
	t.draftCopy = t.buf.Version()
	t.draftSeen = t.buf.Version()
}

// trackDrafts keeps a copy of the text that is not saved: a text that changed
// is copied once it holds still (draftIdle), and one that keeps changing is
// copied every draftMax, so that a crash mid-paragraph keeps the paragraph. It
// runs each frame, as the count of a large text does, and arms one timer for
// the frames that will not come.
func (a *App) trackDrafts() {
	if !a.settings.KeepUnsaved {
		return
	}
	now := time.Now()
	indexChanged := false
	for _, t := range a.tabs {
		if !a.draftWanted(t) {
			a.forgetDraft(t)
			continue
		}
		version := t.buf.Version()
		if version != t.draftSeen {
			t.draftSeen = version
			t.draftIdleAt = now
			if t.draftFirstAt.IsZero() {
				t.draftFirstAt = now
			}
		}
		if t.draftCopy == version {
			t.draftIdleAt, t.draftFirstAt = time.Time{}, time.Time{}
			continue
		}
		if now.Sub(t.draftIdleAt) >= draftIdle || now.Sub(t.draftFirstAt) >= draftMax {
			if a.writeDraftBody(t) {
				indexChanged = true
			}
		}
	}
	// Retry the current index so a tab discarded while waiting stays gone.
	if indexChanged || (!a.draftIndexRetry.IsZero() && !now.Before(a.draftIndexRetry)) {
		a.commitDraftIndex()
	}
	// One timer for the window, and none while every text is saved: a window
	// with nothing to copy wakes for nothing.
	if a.win != nil && a.draftsPending() {
		a.armDraftTimer()
	}
}

// draftWanted tells whether the text of a tab is one to keep: it has changes
// that are not on disk, it is a text the user can edit, and it is not so large
// that copying it is the thing that hurts.
func (a *App) draftWanted(t *tab) bool {
	return a.settings.KeepUnsaved && t.buf.Modified() && !t.loading && !t.st.ReadOnly &&
		t.buf.Len() <= draftLimit
}

// The timer must also wake for a body whose index entry failed to commit.
func (a *App) draftsPending() bool {
	if !a.draftIndexRetry.IsZero() {
		return true
	}
	for _, t := range a.tabs {
		if a.draftWanted(t) && t.draftCopy != t.buf.Version() {
			return true
		}
	}
	return false
}

// armDraftTimer looks at the unsaved text again in a moment, for the window
// that will not draw another frame before that: one timer for the window rather
// than a goroutine that ticks.
func (a *App) armDraftTimer() {
	if a.draftsTimer != nil {
		return
	}
	a.draftsTimer = time.AfterFunc(draftIdle, func() {
		mygo.RunOnMain(func() {
			a.draftsTimer = nil
			a.trackDrafts()
		})
	})
}

// writeDraftBody writes the copy of the text of t, and keeps it in the index: the
// bytes a save would write, so that the copy is a text like any other. It is
// written on the thread that draws, once the text has stopped changing: a text
// of a few hundred kilobytes is a few milliseconds, and a text of megabytes is
// not copied at all (draftLimit).
func (a *App) writeDraftBody(t *tab) bool {
	dir, err := sys.DraftsDir()
	if err != nil {
		log.Print(err.Error())
		return false
	}
	entry := a.draftEntry(t)
	data, err := codec.Encode(withEnding(t.buf.String(), t.ending), t.enc)
	if err != nil {
		log.Print(fault.Line(fault.DraftWrite, t.path+": "+err.Error()))
		return false
	}
	version := t.buf.Version()
	if err := sys.WriteWhole(filepath.Join(dir, entry.ID), data, fault.DraftWrite); err != nil {
		log.Print(err.Error())
		return false
	}
	a.drafts.Put(entry)
	t.draftID = entry.ID
	t.draftCopy = version
	t.draftIdleAt, t.draftFirstAt = time.Time{}, time.Time{}
	return true
}

// draftEntry is the index entry of the copy of the text of t.
func (a *App) draftEntry(t *tab) draft.Entry {
	id := t.draftID
	if id == "" {
		if t.path != "" {
			id = draft.IDFor(t.path)
		} else {
			id = draft.NewID()
		}
	}
	e := draft.Entry{
		ID:       id,
		Path:     t.path,
		Encoding: string(t.enc),
		Ending:   t.ending,
		Size:     t.stamp.Size,
		Written:  t.stamp.Written,
		SavedAt:  time.Now().UnixNano(),
	}
	// The scheme is the file's own unless the user picked it, and a picked one
	// is the only thing a re-read cannot give back.
	if t.langChosen {
		e.Language = t.lang
	}
	return e
}

func (a *App) commitDraftIndex() {
	if err := a.writeDraftIndex(); err != nil {
		log.Print(err.Error())
		a.draftIndexRetry = time.Now().Add(draftIdle)
		return
	}
	a.draftIndexRetry = time.Time{}
}

func (a *App) writeDraftIndex() error {
	dir, err := sys.DraftsDir()
	if err != nil {
		return err
	}
	data, err := draft.Marshal(a.drafts)
	if err != nil {
		return errors.New(fault.Line(fault.DraftWrite, err.Error()))
	}
	return sys.WriteWhole(filepath.Join(dir, draftIndexName), data, fault.DraftWrite)
}

// forgetDraft drops the copy of a tab whose text is not unsaved any more: it
// was saved, read again from the disk, closed, or it grew too big to copy.
func (a *App) forgetDraft(t *tab) {
	if t.draftID == "" {
		return
	}
	id := t.draftID
	t.draftID, t.draftCopy = "", 0
	t.draftIdleAt, t.draftFirstAt = time.Time{}, time.Time{}
	if !a.drafts.Remove(id) {
		return
	}
	dir, err := sys.DraftsDir()
	if err != nil {
		log.Print(err.Error())
		return
	}
	if err := sys.Remove(filepath.Join(dir, id)); err != nil {
		log.Print(fault.Line(fault.DraftWrite, err.Error()))
	}
	a.commitDraftIndex()
}

// clearDrafts drops every copy: the window is closing with the unsaved text
// discarded, or the setting that keeps them was turned off.
func (a *App) clearDrafts() {
	for _, t := range a.tabs {
		t.draftID, t.draftCopy = "", 0
		t.draftIdleAt, t.draftFirstAt = time.Time{}, time.Time{}
	}
	a.draftIndexRetry = time.Time{}
	a.drafts = draft.Index{}
	if err := sys.ClearDrafts(); err != nil {
		log.Print(err.Error())
	}
}

// keepUnsavedChanged is what turning the setting over does: on, the text on
// screen is copied from now on; off, every copy goes.
func (a *App) keepUnsavedChanged() {
	if !a.settings.KeepUnsaved {
		a.clearDrafts()
		return
	}
	a.loadDrafts()
	a.trackDrafts()
}
