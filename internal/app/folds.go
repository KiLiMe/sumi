package app

import (
	"strings"
	"sync"
	"time"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/text"

	"sumi/internal/folding"
)

const (
	// foldSyncLimit keeps small documents on the immediate path; past it a
	// full-document scan would make each edit wait for the parser.
	foldSyncLimit = 512 << 10
	// foldMaxBytes bounds the background scan as well as the stored line model.
	foldMaxBytes = 8 << 20
	foldDebounce = 120 * time.Millisecond
)

type foldSnapshot struct {
	lines   []components.CodeEditorFoldRange
	markers []components.CodeEditorFoldMarker
	levels  []folding.Line
}

type foldResult struct {
	version uint64
	lang    string
	result  folding.Result
}

// asyncFold runs one debounced fold scan for a large document. Edits replace
// the pending request while the worker sleeps, so typing does not queue scans.
type asyncFold struct {
	mu          sync.Mutex
	want        bool
	wantText    string
	wantLang    string
	wantVersion uint64
	running     bool
	closed      bool
	ready       bool
	done        foldResult
	invalid     *vapp.Invalidator
}

func (job *asyncFold) request(text, lang string, version uint64) {
	job.mu.Lock()
	if job.closed {
		job.mu.Unlock()
		return
	}
	job.want = true
	job.wantText = text
	job.wantLang = lang
	job.wantVersion = version
	if job.done.version != version || job.done.lang != lang {
		job.ready = false
		job.done = foldResult{}
	}
	start := !job.running
	if start {
		job.running = true
	}
	job.mu.Unlock()
	if start {
		go job.run()
	}
}

func (job *asyncFold) close() {
	job.mu.Lock()
	job.closed = true
	job.want = false
	job.wantText = ""
	job.ready = false
	job.done = foldResult{}
	job.mu.Unlock()
}

func (job *asyncFold) run() {
	for {
		time.Sleep(foldDebounce)
		job.mu.Lock()
		if job.closed || !job.want {
			job.running = false
			job.mu.Unlock()
			return
		}
		textValue, lang, version := job.wantText, job.wantLang, job.wantVersion
		job.want = false
		job.wantText = ""
		job.mu.Unlock()

		result := folding.Compute(textValue, lang)

		job.mu.Lock()
		if job.closed {
			job.running = false
			job.mu.Unlock()
			return
		}
		if job.want {
			// A newer edit arrived while scanning; take it after another debounce.
			job.mu.Unlock()
			continue
		}
		job.ready = true
		job.done = foldResult{version: version, lang: lang, result: result}
		job.running = false
		invalid := job.invalid
		job.mu.Unlock()
		if invalid != nil {
			invalid.Invalidate()
		}
		return
	}
}

func (job *asyncFold) take(version uint64, lang string) (folding.Result, bool) {
	job.mu.Lock()
	defer job.mu.Unlock()
	if !job.ready || job.done.version != version || job.done.lang != lang {
		return folding.Result{}, false
	}
	job.ready = false
	result := job.done.result
	job.done = foldResult{}
	return result, true
}

type tabFolds struct {
	doc          *text.Editor
	lang         string
	state        components.CodeEditorFoldState
	snapshot     foldSnapshot
	selection    text.Range
	async        *asyncFold
	asyncVersion uint64
	asyncLang    string
}

func (f *tabFolds) refresh() {
	f.snapshot.lines, f.snapshot.markers = f.state.Snapshot("", "", nil, nil)
}

func (f *tabFolds) cancel() {
	if f.async != nil {
		f.async.close()
		f.async = nil
	}
	f.asyncVersion, f.asyncLang = 0, ""
}

func (f *tabFolds) install(result folding.Result) []components.CodeEditorFoldRange {
	if len(result.Ranges) > 0 {
		f.snapshot.levels = result.Lines
	} else {
		f.snapshot.levels = nil
	}
	ranges := make([]components.CodeEditorFoldRange, len(result.Ranges))
	for i, r := range result.Ranges {
		ranges[i] = components.CodeEditorFoldRange{Header: r.Header, LastLine: r.LastLine}
	}
	return ranges
}

func (t *tab) settleFoldSelection(f *tabFolds, value string, changed bool) bool {
	sel := t.doc.Selection()
	if (changed || sel != f.selection) && len(f.snapshot.lines) > 0 {
		for _, p := range []int{sel.Start, sel.End} {
			line := strings.Count(value[:t.doc.ByteOffset(p)], "\n")
			if f.state.UnfoldContaining(line) {
				changed = true
			}
			if sel.Start == sel.End {
				break
			}
		}
	}
	f.selection = sel
	return changed
}

func (t *tab) syncFolds(invalid *vapp.Invalidator) foldSnapshot {
	f := &t.folds
	if t.doc == nil || t.loading || t.preview {
		f.cancel()
		*f = tabFolds{}
		return foldSnapshot{}
	}
	value := t.doc.String()
	if len(value) > foldMaxBytes {
		f.cancel()
		*f = tabFolds{}
		return foldSnapshot{}
	}
	if f.doc != t.doc {
		f.cancel()
		*f = tabFolds{doc: t.doc, lang: t.lang}
	} else if f.lang != t.lang {
		// Changing the scheme changes the fold rules without changing the text.
		f.cancel()
		f.lang = t.lang
		f.state.Reset()
		f.snapshot = foldSnapshot{}
		f.selection = text.Range{}
	}

	if len(value) <= foldSyncLimit {
		if f.async != nil {
			f.async.close()
			f.async = nil
			f.asyncVersion, f.asyncLang = 0, ""
		}
		changed := f.state.Sync(value, func(source string) []components.CodeEditorFoldRange {
			return f.install(folding.Compute(source, t.lang))
		})
		changed = t.settleFoldSelection(f, value, changed)
		if changed {
			f.refresh()
		}
		return f.snapshot
	}

	if f.async == nil {
		f.async = &asyncFold{invalid: invalid}
	} else if invalid != nil {
		f.async.mu.Lock()
		f.async.invalid = invalid
		f.async.mu.Unlock()
	}
	version := t.doc.TrackEdits()
	changed := false
	if result, ok := f.async.take(version, t.lang); ok {
		changed = f.state.Sync(value, func(string) []components.CodeEditorFoldRange {
			return f.install(result)
		})
	}
	changed = t.settleFoldSelection(f, value, changed)
	if changed {
		f.refresh()
	}
	if f.asyncVersion != version || f.asyncLang != t.lang {
		f.asyncVersion, f.asyncLang = version, t.lang
		f.async.request(value, t.lang, version)
	}
	return f.snapshot
}

func (t *tab) finishCollapse() {
	f := &t.folds
	f.refresh()
	if len(f.snapshot.lines) == 0 {
		return
	}
	line := t.caretLine()
	for _, r := range f.snapshot.lines {
		if line > r.Header && line <= r.LastLine {
			offset := text.OffsetAt(t.doc.String(), text.Position{Line: r.Header})
			t.doc.MoveTo(t.doc.RuneIndex(offset), false)
			f.selection = t.doc.Selection()
			break
		}
	}
}

func (t *tab) toggleFoldAt(line int, invalid *vapp.Invalidator) {
	t.syncFolds(invalid)
	if t.folds.state.Toggle(line) {
		t.finishCollapse()
	}
}

func (a *App) toggleFold() {
	t := a.current()
	if t == nil || len(t.syncFolds(a.invalid).markers) == 0 {
		return
	}
	if h, ok := t.folds.state.FoldContainingAt(t.caretLine()); ok {
		t.toggleFoldAt(h, a.invalid)
		a.redraw()
	}
}

func (a *App) foldAll() {
	t := a.current()
	if t == nil {
		return
	}
	for _, m := range t.syncFolds(a.invalid).markers {
		if !m.Collapsed {
			t.folds.state.SetCollapsed(m.Line, true)
		}
	}
	t.finishCollapse()
	a.redraw()
}

func (a *App) unfoldAll() {
	t := a.current()
	if t == nil {
		return
	}
	t.syncFolds(a.invalid)
	if t.folds.state.UnfoldAll() {
		t.folds.refresh()
		a.redraw()
	}
}
