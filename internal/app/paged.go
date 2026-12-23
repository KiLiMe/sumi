package app

import (
	"io/fs"
	"path/filepath"
	"strconv"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/paged"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// pagedOpenBytes is the size past which a file opens in the paged read-only
// viewer instead of being read whole into memory. It is a variable so tests
// can exercise the mode on a small file.
var pagedOpenBytes int64 = 64 << 20

const (
	pagedWindowLines  = 200
	pagedEstimateRows = 30
)

type pagedTabState struct {
	top         int
	caretLine   int
	caretColumn int
	caretOffset int64
	selStart    int64
	selEnd      int64
	hitLine     int
	hitStart    int64
	hitEnd      int64
	search      *pagedSearchJob
}

func (a *App) newPagedTab(path, title string, file *sys.RandomFile, doc *paged.Document) *tab {
	t := &tab{
		key: a.newKey(), path: path, title: title,
		enc: codec.UTF8, savedEnc: codec.UTF8, ending: "\n", savedEnding: "\n",
		readOnly: true, paged: doc, pagedFile: file,
		pagedSurface: uiw.NewPagedSurface(),
	}
	t.pagedState = pagedTabState{hitLine: -1}
	t.find.QueryField.Bind(&t.find.Session.Query)
	t.find.ReplacementField.Bind(&t.find.Session.Replacement)
	t.find.Session.Clipboard = clipboardRead
	t.doc = newEditor("")
	t.view = a.makeEditorView(t)
	t.surface = uiw.NewEditorSurface(t.view)
	t.surface.OnScroll = t.dragScrolled
	t.markSaved()
	return t
}

func (a *App) openPaged(path string, info fs.FileInfo, options openOptions) int {
	file, err := sys.OpenRandom(path)
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": path}))
		return -1
	}
	invalid := a.invalid
	wake := func() {
		if invalid != nil {
			invalid.Invalidate()
		}
	}
	doc := paged.New(file, info.Size(), wake)
	t := a.newPagedTab(path, filepath.Base(path), file, doc)
	a.placeTab(t)
	if !options.restoring {
		a.rememberFile(path)
	}
	a.redraw()
	return a.active
}

func (t *tab) closePaged() {
	if t.pagedState.search != nil {
		t.cancelPagedSearch()
	}
	if t.paged != nil {
		t.paged.Close()
		t.paged = nil
	}
	if t.pagedFile != nil {
		_ = t.pagedFile.Close()
		t.pagedFile = nil
	}
}

func (t *tab) pagedSetCaret(line, column int) bool {
	if t.paged == nil {
		return false
	}
	total := max(1, t.paged.Progress().Lines)
	line = max(0, min(line, total-1))
	offset, col, ok := t.paged.OffsetAtLineColumn(line, max(1, column))
	if !ok {
		return false
	}
	s := &t.pagedState
	s.caretLine, s.caretColumn, s.caretOffset = line, col, offset
	s.selStart, s.selEnd = offset, offset
	s.hitLine = -1
	return true
}

func (t *tab) pagedEnsureVisible(line int) {
	if t.paged == nil {
		return
	}
	s := &t.pagedState
	if line < s.top {
		s.top = line
	}
	if line >= s.top+pagedEstimateRows {
		s.top = line - pagedEstimateRows + 1
	}
	total := max(1, t.paged.Progress().Lines)
	s.top = max(0, min(s.top, max(0, total-pagedEstimateRows)))
}

func (t *tab) pagedFollowEnd() {
	if t.paged == nil {
		return
	}
	total := max(1, t.paged.Progress().Lines)
	s := &t.pagedState
	s.top = max(0, total-pagedEstimateRows)
	s.caretLine = total - 1
	s.caretColumn = 1
	if offset, ok := t.paged.LineStart(s.caretLine); ok {
		s.caretOffset, s.selStart, s.selEnd = offset, offset, offset
	}
	s.hitLine = -1
}

func (a *App) pagedAction(prefix, arg string) {
	t := a.current()
	if t == nil || t.paged == nil {
		return
	}
	s := &t.pagedState
	switch prefix {
	case "pagedScroll":
		n, err := strconv.Atoi(arg)
		if err != nil {
			return
		}
		total := max(1, t.paged.Progress().Lines)
		s.top = max(0, min(s.top+n, max(0, total-pagedEstimateRows)))
	case "pagedTop":
		n, err := strconv.Atoi(arg)
		if err != nil {
			return
		}
		total := max(1, t.paged.Progress().Lines)
		s.top = max(0, min(n, max(0, total-pagedEstimateRows)))
	case "pagedClick":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 || n >= max(1, t.paged.Progress().Lines) {
			return
		}
		t.pagedSetCaret(n, 1)
	case "pagedKey":
		total := max(1, t.paged.Progress().Lines)
		line := s.caretLine
		switch arg {
		case "up":
			line--
		case "down":
			line++
		case "pageup":
			line -= pagedEstimateRows
		case "pagedown":
			line += pagedEstimateRows
		case "home":
			line = 0
		case "end":
			line = total - 1
		default:
			return
		}
		line = max(0, min(line, total-1))
		if t.pagedSetCaret(line, 1) {
			t.pagedEnsureVisible(line)
		}
	}
	a.redraw()
}

func (a *App) pagedPage(t *tab) *uiw.PagedView {
	if t.paged == nil {
		return nil
	}
	progress := t.paged.Progress()
	total := max(1, progress.Lines)
	s := &t.pagedState
	if t.follow {
		wantTop := max(0, total-pagedEstimateRows)
		if s.top != wantTop || s.caretLine != total-1 {
			t.pagedFollowEnd()
		}
	}
	s.caretLine = max(0, min(s.caretLine, total-1))
	s.top = max(0, min(s.top, max(0, total-pagedEstimateRows)))
	lines, err := t.paged.Window(s.top, pagedWindowLines, s.caretLine, s.caretOffset)
	if err != nil {
		lines = nil
	}
	out := make([]uiw.PagedLine, 0, len(lines))
	for _, line := range lines {
		row := uiw.PagedLine{Number: line.Number, Text: line.Text, Clipped: line.Clipped}
		if s.hitLine == line.Number && s.hitEnd > line.DisplayOffset && s.hitStart < line.DisplayOffset+int64(len(line.Text)) {
			from := max(0, int(s.hitStart-line.DisplayOffset))
			to := min(len(line.Text), int(s.hitEnd-line.DisplayOffset))
			if from < to {
				row.Match, row.MatchFrom, row.MatchTo = true, from, to
			}
		}
		out = append(out, row)
	}
	return &uiw.PagedView{
		Lines: out, TopLine: s.top, TotalLines: total, Indexed: progress.Done,
		IndexedBytes: progress.IndexedBytes, TotalBytes: progress.Size,
		CaretLine: s.caretLine, CaretColumn: max(1, s.caretColumn),
		LineNumbers: a.settings.LineNumbers, FontFamily: a.settings.FontFamily,
		FontSize: t.fontSize(a.settings), TabSize: t.tabWidth(a.settings),
		Language: t.lang, Encoding: t.enc.Label(), Ending: t.ending,
		Zoom: t.zoomOf(), ReadOnly: true,
	}
}

func (a *App) pagedGoToLine(t *tab, line, column int) bool {
	if t == nil || t.paged == nil {
		return false
	}
	if !t.pagedSetCaret(line, column) {
		return false
	}
	s := &t.pagedState
	total := max(1, t.paged.Progress().Lines)
	s.top = max(0, min(s.caretLine-pagedEstimateRows/2, max(0, total-pagedEstimateRows)))
	return true
}

func (a *App) reloadPaged(t *tab, automatic bool) bool {
	st, err := sys.Stat(t.path)
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": t.path}))
		return false
	}
	old := t.paged.Progress()
	if automatic && st.Size >= old.Size && t.pagedFile != nil {
		t.paged.Sync(st.Size)
		t.stamp, t.notified, t.missing = st, sys.Stamp{}, false
		if t.follow {
			t.pagedFollowEnd()
		}
		a.redraw()
		return true
	}
	file, err := sys.OpenRandom(t.path)
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": t.path}))
		return false
	}
	invalid := a.invalid
	wake := func() {
		if invalid != nil {
			invalid.Invalidate()
		}
	}
	doc := paged.New(file, st.Size, wake)
	if t.paged != nil {
		t.paged.Close()
	}
	if t.pagedFile != nil {
		_ = t.pagedFile.Close()
	}
	t.pagedFile, t.paged = file, doc
	t.stamp, t.notified, t.missing = st, sys.Stamp{}, false
	a.redraw()
	return true
}
