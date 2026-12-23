package app

import (
	"context"
	"errors"
	"sync"

	"sumi/internal/i18n"
	"sumi/internal/paged"
	"sumi/internal/search"
)

type pagedSearchJob struct {
	mu      sync.Mutex
	done    bool
	forward bool
	result  paged.Match
	found   bool
	wrapped bool
	err     error
	cancel  context.CancelFunc
}

func (t *tab) cancelPagedSearch() {
	job := t.pagedState.search
	if job == nil {
		return
	}
	job.mu.Lock()
	if job.cancel != nil {
		job.cancel()
	}
	job.mu.Unlock()
	t.pagedState.search = nil
}

func (a *App) pollPaged() {
	tabs := append([]*tab(nil), a.tabs...)
	for _, t := range tabs {
		if t.paged != nil && t.pagedState.search != nil {
			a.finishPagedSearch(t)
		}
	}
}

func (a *App) finishPagedSearch(t *tab) {
	job := t.pagedState.search
	if job == nil {
		return
	}
	job.mu.Lock()
	if !job.done {
		job.mu.Unlock()
		return
	}
	result, found, wrapped, failed, forward := job.result, job.found, job.wrapped, job.err, job.forward
	job.mu.Unlock()
	t.pagedState.search = nil
	if job.cancel != nil {
		job.cancel()
	}
	if failed != nil {
		if !errors.Is(failed, paged.ErrClosed) && !errors.Is(failed, context.Canceled) {
			a.say(failed.Error())
		}
		return
	}
	if !found {
		if t.find.Open {
			t.find.Notice = i18n.T("searchNotFound")
		} else {
			a.say(i18n.T("searchNotFound"))
		}
		return
	}
	s := &t.pagedState
	line, col, _ := t.paged.LineColAt(result.Start)
	s.hitLine, s.hitStart, s.hitEnd = result.Line, result.Start, result.End
	s.caretLine, s.caretColumn, s.caretOffset = line, col, result.Start
	s.selStart, s.selEnd = result.Start, result.End
	t.pagedEnsureVisible(line)
	if t.find.Open {
		t.find.Notice = ""
		t.find.FocusQuery = true
		a.rememberSearch(t, t.find.Replacing)
		if !t.find.Replacing && t.find.CloseAfter {
			a.closeFindDialog(t)
			return
		}
	}
	if wrapped {
		a.say(wrapNotice(forward))
	}
	a.redraw()
}

func (a *App) findPagedStep(t *tab, forward bool) {
	f := &t.find
	if !f.Open && f.Session.Empty() {
		a.openFind(false)
		return
	}
	pattern := f.Session.Query.String()
	if pattern == "" {
		if !f.Open {
			a.openFind(false)
		}
		return
	}
	query, err := search.Compile(pattern, f.Session.Options)
	if err != nil {
		if f.Open {
			f.Notice = i18n.T("searchInvalidRegex")
		} else {
			a.say(i18n.T("searchInvalidRegex"))
		}
		return
	}
	t.cancelPagedSearch()
	s := &t.pagedState
	cursor := s.caretOffset
	if forward {
		cursor = s.selEnd
	} else {
		cursor = s.selStart
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &pagedSearchJob{forward: forward, cancel: cancel}
	t.pagedState.search = job
	invalid := a.invalid
	doc := t.paged
	wrap := !f.NoWrap
	go func() {
		match, ok, wrapped, err := doc.Search(ctx, query, cursor, forward, wrap)
		job.mu.Lock()
		job.done, job.result, job.found, job.wrapped, job.err = true, match, ok, wrapped, err
		job.mu.Unlock()
		if invalid != nil {
			invalid.Invalidate()
		}
	}()
}
