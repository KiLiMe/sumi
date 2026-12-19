package app

import (
	"cmp"
	"errors"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"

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

// draftIdle is how long the text holds still before a copy is written.
const draftIdle = time.Second

// draftMax is the longest a change waits while the user keeps typing.
const draftMax = 5 * time.Second

// draftLimit is the size past which a text is not copied.
const draftLimit = 4 << 20

// loadDrafts reads the index of the recovery copies the last window left, or
// clears the copies when the setting that keeps them is off.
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
	if st, err := sys.Stat(path); err != nil || !st.Known() {
		return
	}
	data, err := sys.ReadWhole(path, fault.DraftRead)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	ix, err := draft.Parse(data)
	if err != nil {
		a.sayError(fault.Line(fault.DraftRead, path+": "+err.Error()))
		return
	}
	a.drafts = ix
}

// restoreDrafts puts the unsaved text of the last window back on screen: the
// copy of a file the session opened goes into that tab, and a copy no tab
// took opens one of its own.
func (a *App) restoreDrafts() int {
	if len(a.drafts.Entries) == 0 {
		return 0
	}
	dir, err := sys.DraftsDir()
	if err != nil {
		log.Print(err.Error())
		return 0
	}
	entries := slices.Clone(a.drafts.Entries)
	slices.SortFunc(entries, func(x, y draft.Entry) int {
		if c := cmp.Compare(x.SavedAt, y.SavedAt); c != 0 {
			return c
		}
		return cmp.Compare(x.ID, y.ID)
	})
	restored := 0
	active := a.current()
	if active != nil && active.path == "" {
		active = nil
	}
	for _, e := range entries {
		if t := a.attachDraft(dir, e); t != nil {
			restored++
			if e.Position > 0 && e.Path == "" {
				a.MoveTab(slices.Index(a.tabs, t), min(e.Position-1, len(a.tabs)-1))
			}
			if e.Active {
				active = t
			}
		}
	}
	if active != nil {
		a.activate(slices.Index(a.tabs, active))
	}
	if restored < len(entries) {
		a.sayError(i18n.F("draftPartial", map[string]any{"count": restored, "failed": len(entries) - restored}))
	} else if restored > 0 {
		a.say(i18n.F("draftsRestored", map[string]any{"count": restored}))
	}
	return restored
}

// attachDraft puts the text of one copy in a tab, and says whether it did.
func (a *App) attachDraft(dir string, e draft.Entry) *tab {
	if !filepath.IsLocal(e.ID) || filepath.Base(e.ID) != e.ID || e.ID == draftIndexName {
		return nil
	}
	data, err := sys.ReadBytes(filepath.Join(dir, e.ID))
	if err != nil {
		log.Print(err.Error())
		return nil
	}
	enc := codec.Encoding(e.Encoding)
	if e.UTF8Body {
		enc = codec.UTF8
	}
	value, _ := normalizeText(codec.DecodeSaved(data, enc))
	// Keep unsafe legacy copies in the recovery index without rendering them.
	if strings.IndexByte(value, 0) >= 0 {
		return nil
	}
	t := a.draftTab(e)
	if t == nil {
		return nil
	}
	a.putDraft(t, e, value)
	return t
}

// draftTab is the tab a copy belongs in: the one the session opened for its
// file, one opened for the file here, or one made for a text that had no file.
func (a *App) draftTab(e draft.Entry) *tab {
	if e.Path != "" {
		if at := a.tabIndex(e.Path); at >= 0 {
			return a.tabs[at]
		}
		info, err := sys.Inspect(e.Path)
		a.openInspected(e.Path, info, err, openOptions{restoring: true})
		if at := a.tabIndex(e.Path); at >= 0 {
			return a.tabs[at]
		}
		// The file is gone and the copy is what is left of it: the tab keeps
		// the name it had, so that saving writes the file again.
		a.place(e.Path, codec.Decoded{})
		return a.current()
	}
	if t := a.current(); t != nil && len(a.tabs) == 1 && t.path == "" && !t.modified() {
		return t
	}
	a.NewFile()
	return a.current()
}

// putDraft puts the text of a copy in the tab, as text that was not saved.
func (a *App) putDraft(t *tab, e draft.Entry, value string) {
	gone := !t.stamp.Known()
	t.recovered = gone || t.loading || t.trackText
	// A late disk read must not replace a recovered draft, even if both
	// documents still have edit revision zero.
	t.loading = false
	t.pendingSession = nil
	a.setDoc(t, newEditor(value))
	t.restoreView(e.Caret, e.View)
	a.longLine(t, value)
	if e.Language != "" {
		a.setTabLanguage(t, languages.Named(e.Language))
		t.langChosen = true
	}
	if enc, ok := codec.Named(e.Encoding); ok {
		t.encDirty = t.encDirty || enc != t.enc
		t.enc = enc
	}
	if e.Ending != "" {
		t.ending = e.Ending
	}
	if gone {
		t.savedEnding = t.ending
		t.savedText = ""
		t.trackText = false
	}
	if st := (sys.Stamp{Size: e.Size, Written: e.Written}); st.Known() {
		t.stamp = st
	}
	t.draftID = e.ID
	version := t.doc.TrackEdits()
	t.draftCopy = version
	t.draftEncoding = t.enc
	t.draftSeen = version
	t.resetDraftClock()
}

// trackDrafts keeps a copy of the text that is not saved: a text that changed
// is copied once it holds still (draftIdle), and one that keeps changing is
// copied every draftMax.
func (a *App) trackDrafts() {
	if a.independent || !a.settings.KeepUnsaved {
		return
	}
	now := time.Now()
	indexChanged := false
	for _, t := range a.tabs {
		if !a.draftWanted(t) {
			a.forgetDraft(t)
			continue
		}
		version := t.doc.TrackEdits()
		if version != t.draftSeen {
			t.draftSeen = version
			t.draftIdleAt = now
			if t.draftFirstAt.IsZero() {
				t.draftFirstAt = now
			}
		}
		if t.draftID != "" && t.draftCopy == version && t.draftEncoding == t.enc {
			t.resetDraftClock()
			continue
		}
		if now.Sub(t.draftIdleAt) >= draftIdle || now.Sub(t.draftFirstAt) >= draftMax {
			if a.writeDraftBody(t) {
				indexChanged = true
			}
		}
	}
	if indexChanged || (!a.draftIndexRetry.IsZero() && !now.Before(a.draftIndexRetry)) {
		a.commitDraftIndex()
	}
	if a.win != nil && a.draftsPending() {
		a.armDraftTimer()
	}
}

// draftWanted tells whether the text of a tab is one to keep.
func (a *App) draftWanted(t *tab) bool {
	if a.independent || !a.settings.KeepUnsaved || t.loading || t.readOnly || t.doc == nil {
		return false
	}
	if !t.modified() {
		return false
	}
	return len(t.doc.String()) <= draftLimit
}

// draftsPending reports whether a copy is owed or an index write is owed.
func (a *App) draftsPending() bool {
	if !a.draftIndexRetry.IsZero() {
		return true
	}
	for _, t := range a.tabs {
		if a.draftWanted(t) && (t.draftID == "" || t.draftCopy != t.doc.TrackEdits() || t.draftEncoding != t.enc) {
			return true
		}
	}
	return false
}

// armDraftTimer looks at the unsaved text again in a moment.
func (a *App) armDraftTimer() {
	if a.draftsTimer != nil {
		return
	}
	a.draftsTimer = time.AfterFunc(draftIdle, func() {
		a.post(func() {
			a.draftsTimer = nil
			a.trackDrafts()
			if a.win != nil {
				a.redraw()
			}
		})
	})
}

// writeDraftBody writes the copy of the text of t, and keeps it in the index.
func (a *App) writeDraftBody(t *tab) bool {
	dir, err := sys.DraftsDir()
	if err != nil {
		log.Print(err.Error())
		return false
	}
	entry := a.draftEntry(t)
	// Edits may include characters the selected output encoding cannot represent.
	entry.UTF8Body = true
	data := []byte(withEnding(t.doc.String(), t.ending))
	version := t.doc.TrackEdits()
	if err := sys.WriteWhole(filepath.Join(dir, entry.ID), data, fault.DraftWrite); err != nil {
		log.Print(err.Error())
		return false
	}
	a.drafts.Put(entry)
	t.draftID = entry.ID
	t.draftCopy = version
	t.draftEncoding = t.enc
	t.resetDraftClock()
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
		Caret:    t.doc.Caret(),
		View:     t.sessionView(),
		Active:   a.current() == t,
	}
	if t.path == "" {
		e.Position = slices.Index(a.tabs, t) + 1
	}
	if t.langChosen {
		e.Language = t.savedSyntax()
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

// resetDraftClock clears the wait before the next copy is written.
func (t *tab) resetDraftClock() {
	t.draftIdleAt, t.draftFirstAt = time.Time{}, time.Time{}
}

// forgetDraft drops the copy of a tab whose text is not unsaved any more.
func (a *App) forgetDraft(t *tab) {
	if t.draftID == "" {
		return
	}
	id := t.draftID
	t.draftID, t.draftCopy = "", 0
	t.resetDraftClock()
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
		t.resetDraftClock()
	}
	a.draftIndexRetry = time.Time{}
	a.drafts = draft.Index{}
	if err := sys.ClearDrafts(); err != nil {
		log.Print(err.Error())
	}
}

// keepUnsavedChanged is what turning the setting over does.
func (a *App) keepUnsavedChanged() {
	if a.independent {
		return
	}
	if !a.settings.KeepUnsaved {
		a.clearDrafts()
		return
	}
	a.loadDrafts()
	a.trackDrafts()
}

// An explicit keep-and-quit cannot wait for the idle timer. A failed body
// or index write must leave the window open with the edits intact.
func (a *App) keepDraftsForExit(tabs []*tab) bool {
	for _, t := range tabs {
		if !a.draftWanted(t) || !a.writeDraftBody(t) {
			a.sayError(i18n.F("draftExitFailed", map[string]any{"name": t.title}))
			return false
		}
	}
	if err := a.writeDraftIndex(); err != nil {
		a.draftIndexRetry = time.Now().Add(draftIdle)
		a.sayError(err.Error())
		return false
	}
	a.draftIndexRetry = time.Time{}
	return true
}
