package app

import (
	"errors"
	"log"
	"path/filepath"
	"sync"

	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/sys"
)

// saveAsyncBytes is the text size past which encoding and writing run off the
// window thread. Smaller saves keep writeTab's immediate return contract.
const saveAsyncBytes = 4 << 20

type saveRequest struct {
	tab     *tab
	path    string
	clean   string
	ending  string
	enc     codec.Encoding
	version uint64
	edits   []text.Replacement
	options text.ReplaceRangesOptions
	backup  bool
	saveAs  bool
	done    func(bool)
}

type saveJob struct {
	mu       sync.Mutex
	req      saveRequest
	done     bool
	finished bool
	err      error
}

// planTabSave applies the optional cleanup settings and validates the edits
// on the window thread before the file is written.
func (a *App) planTabSave(t *tab) (string, []text.Replacement, text.ReplaceRangesOptions, bool) {
	editable := !t.isReadOnly()
	clean, edits, options := planSaveCleanup(t.doc, editable && a.settings.TrimTrailingWhitespace, editable && a.settings.InsertFinalNewline)
	if err := t.doc.ValidateReplaceRanges(edits, options); err != nil {
		if errors.Is(err, text.ErrUndoBudget) {
			a.sayError(i18n.T("cleanupTooLarge"))
		} else {
			a.sayError(err.Error())
		}
		return "", nil, text.ReplaceRangesOptions{}, false
	}
	return clean, edits, options, true
}

func reportSaveError(a *App, path string, err error) {
	detail := err
	for cause := errors.Unwrap(err); cause != nil; cause = errors.Unwrap(cause) {
		detail = cause
	}
	a.sayError(i18n.F("saveFailed", map[string]any{"path": path}) + " — " + detail.Error())
}

func copyBackup(path string) {
	if err := sys.CopyFile(path, path+backupSuffix); err != nil {
		log.Print(err.Error())
	}
}

// saveTabAsync writes a large file or runs the normal synchronous save.
func (a *App) saveTabAsync(t *tab, path string, asNew bool, done func(bool)) {
	if t == nil || t.loading || t.preview || t.saving {
		if done != nil {
			done(false)
		}
		return
	}
	if (a.settingsFile != "" && samePath(path, a.settingsFile)) || len(t.doc.String()) <= saveAsyncBytes {
		ok := a.writeTab(t, path)
		if ok && asNew {
			a.finishSaveAs(t, path)
			a.redraw()
		}
		if done != nil {
			done(ok)
		}
		return
	}
	clean, edits, options, ok := a.planTabSave(t)
	if !ok {
		if done != nil {
			done(false)
		}
		return
	}
	job := &saveJob{req: saveRequest{
		tab: t, path: path, clean: clean, ending: t.ending, enc: t.enc,
		version: t.doc.TrackEdits(), edits: edits, options: options,
		backup: a.settings.BackupOnSave, saveAs: asNew, done: done,
	}}
	t.saving = true
	t.saveJob = job
	delivery, invalid := a.delivery, a.invalid
	go func() {
		req := job.req
		if req.backup {
			copyBackup(req.path)
		}
		value := withEnding(req.clean, req.ending)
		err := sys.WriteText(req.path, value, req.enc)
		job.mu.Lock()
		job.err = err
		job.done = true
		job.mu.Unlock()
		if invalid != nil {
			invalid.Invalidate()
		}
		if delivery != nil {
			delivery.Post(func() { a.finishSave(job) })
		}
	}()
}

func (a *App) pollSaves() {
	tabs := append([]*tab(nil), a.tabs...)
	for _, t := range tabs {
		if t.saveJob != nil {
			a.finishSave(t.saveJob)
		}
	}
}

func (a *App) finishSave(job *saveJob) {
	job.mu.Lock()
	if !job.done || job.finished {
		job.mu.Unlock()
		return
	}
	job.finished = true
	err := job.err
	req := job.req
	job.mu.Unlock()

	t := req.tab
	if t.saveJob != job {
		return
	}
	t.saveJob = nil
	t.saving = false
	if err != nil {
		reportSaveError(a, req.path, err)
		if req.done != nil {
			req.done(false)
		}
		a.redraw()
		return
	}
	a.completeSave(req)
	if req.done != nil {
		req.done(true)
	}
	a.redraw()
}

func (a *App) finishSaveAs(t *tab, path string) {
	t.path = path
	a.rememberFile(path)
	a.stamp(t)
	t.title = filepath.Base(path)
	if !t.langChosen {
		a.refreshLanguage(t, t.doc.String())
	}
}

func (a *App) completeSave(req saveRequest) {
	t := req.tab
	applied := false
	if len(req.edits) > 0 && t.doc.TrackEdits() == req.version {
		if err := t.doc.ReplaceRangesWith(req.edits, req.options); err != nil {
			// The write already succeeded; leave the buffer dirty if the
			// validated cleanup cannot be applied.
			reportSaveError(a, req.path, err)
			return
		}
		applied = true
	}
	savedVersion := req.version
	if applied || len(req.edits) == 0 && t.doc.TrackEdits() == req.version {
		savedVersion = t.doc.TrackEdits()
	}
	t.savedJournal = savedVersion
	t.savedText = ""
	t.trackText = true
	t.savedEnding = req.ending
	t.savedEnc = req.enc
	t.encDirty = t.enc != req.enc
	t.recovered = false
	if req.saveAs {
		a.finishSaveAs(t, req.path)
	} else if t.path == req.path {
		a.stamp(t)
	} else {
		return
	}
	if t.doc.TrackEdits() == t.savedJournal {
		a.forgetDraft(t)
	}
	a.message = ""
	a.confirm(i18n.T("saved") + " · " + filepath.Base(req.path))
}
