package app

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/sys"
)

// loadLimit is the size past which a file is read off the thread that draws.
const loadLimit = 4 << 20

// maxOpenBytes is the largest file the whole-text editor opens; files over
// pagedOpenBytes take the paged viewer before reaching this limit.
const maxOpenBytes = 200 << 20

// highlightLineLimit is the longest line worth laying out in colors.
const highlightLineLimit = 128 << 10

// readOnlyLineLimit is the longest line worth editing.
const readOnlyLineLimit = 1 << 20

// megabytes names one of the limits above as the window says it.
func megabytes(size int) string { return fmt.Sprintf("%d MB", size>>20) }

func runeCount(s string) int { return utf8.RuneCountInString(s) }

// prepareRead reads the head of a file, or all of it when it is small
// enough, and says whether it can be opened at all.
func (a *App) prepareRead(path string, size int64) (data []byte, large, ok bool) {
	if size > maxOpenBytes {
		a.say(i18n.F("fileTooLarge", map[string]any{"limit": megabytes(maxOpenBytes)}))
		return nil, false, false
	}
	large = size > loadLimit
	var err error
	if large {
		data, err = sys.ReadHead(path, codec.SniffBytes)
	} else {
		data, err = sys.ReadBytes(path)
	}
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": path}))
		return nil, false, false
	}
	return data, large, true
}

// pendingRead is a file waiting to be read: the tab it goes in, and the
// version of the text the tab held when it was queued.
type pendingRead struct {
	remember       bool
	tab            *tab
	version        uint64
	path           string
	reload         bool
	as             codec.Encoding
	explicit       bool
	automatic      bool
	disk, original sys.Stamp
	enc            codec.Encoding
	ending         string
}

// openLater shows the tab at once and hands its file to the reader, so that
// the window stays alive while a large file comes in.
func (a *App) openLater(path string, options openOptions) {
	t := a.place(path, codec.Decoded{})
	t.loading = true
	t.readOnly = true
	a.message = ""
	a.redraw()
	a.queueRead(pendingRead{tab: t, path: t.path, as: options.preferred, remember: !options.restoring, version: t.doc.TrackEdits()})
}

func (a *App) queueRead(r pendingRead) {
	a.pending = append(a.pending, r)
	if head, ok := a.nextRead(); ok {
		a.readFile(head)
	}
}

// nextRead takes the file at the head of the queue when nothing is being
// read, skipping a tab that was closed while it waited.
func (a *App) nextRead() (pendingRead, bool) {
	if a.reading {
		return pendingRead{}, false
	}
	for len(a.pending) > 0 {
		head := a.pending[0]
		a.pending = a.pending[1:]
		if a.isOpen(head.tab) {
			a.reading = true
			return head, true
		}
	}
	return pendingRead{}, false
}

// Session preferences are hints. Explicit reloads must never fall back to
// a different encoding or replace the buffer after a failed decode.
func decodeFile(data []byte, as codec.Encoding, reload bool) (codec.Decoded, error) {
	doc, err := codec.DecodeDocument(data, as)
	if err != nil && err != codec.ErrBinary && as != "" && !reload {
		return codec.DecodeDocument(data, "")
	}
	return doc, err
}

// loadedText is the normalized text, its editor and its longest line length,
// all prepared on the reader goroutine so the window thread only swaps a
// buffer instead of walking every byte of a large file.
type loadedText struct {
	value   string
	ending  string
	longest int
	editor  *text.Editor
}

type readResult struct {
	doc    codec.Decoded
	loaded loadedText
	err    error
}

func prepareLoaded(doc *codec.Decoded) loadedText {
	value, ending := normalizeText(doc.Text)
	doc.Text = value
	return loadedText{value: value, ending: ending, longest: longestLine(value), editor: newEditor(value)}
}

// readFile reads the file of head off the thread that draws, and hands the
// text back to the window thread.
func (a *App) readFile(head pendingRead) {
	delivery := a.delivery
	go func() {
		var result readResult
		data, err := sys.ReadBytes(head.path)
		if err == nil {
			result.doc, result.err = decodeFile(data, head.as, head.reload)
		} else {
			result.err = err
		}
		data = nil
		if result.err == nil {
			result.loaded = prepareLoaded(&result.doc)
		}
		if delivery == nil {
			a.finishReadResult(head, result)
			return
		}
		// A full delivery queue must never move a buffer swap onto the reader.
		// Reads are serialized, so each completion owns its slot until consumed.
		slot := delivery.NewLatest()
		delivery.PostLatest(slot, func() {
			slot.Release()
			if !a.closing {
				a.finishReadResult(head, result)
			}
		})
	}()
}

// finishRead keeps the synchronous path used by tests and callers that already
// hold a decoded document.
func (a *App) finishRead(r pendingRead, doc codec.Decoded, err error) {
	var loaded loadedText
	if err == nil {
		loaded = prepareLoaded(&doc)
	}
	a.finishReadResult(r, readResult{doc: doc, loaded: loaded, err: err})
}

func (a *App) finishReadResult(r pendingRead, result readResult) {
	doc, loaded, err := result.doc, result.loaded, result.err
	t, version := r.tab, r.version
	defer func() {
		a.reading = false
		if head, ok := a.nextRead(); ok {
			a.readFile(head)
		}
	}()
	if !a.isOpen(t) {
		return
	}
	if !r.reload && !t.loading {
		return
	}
	if r.reload {
		t.reloading = false
		stale := t.path != r.path || t.doc.TrackEdits() != version || t.stamp != r.original || t.enc != r.enc || t.ending != r.ending
		if stale || (r.automatic && (a.closing || !t.autoReload || t.modified())) {
			if r.automatic {
				t.notified = sys.Stamp{}
			}
			return
		}
		if err == codec.ErrBinary {
			a.binaryError(r.path)
			return
		}
		if err == codec.ErrLossy {
			a.encodingError(r.as)
			return
		}
		if st, statErr := sys.Stat(r.path); err != nil || statErr != nil || st != r.disk {
			a.say(i18n.F("openFailed", map[string]any{"path": r.path}))
			return
		}
		a.putReload(t, doc, loaded, r.disk, r.automatic)
		if r.explicit {
			a.rememberEncoding(r.as)
		}
		a.redraw()
		a.say(i18n.F("reloaded", map[string]any{"path": r.path}))
		return
	}
	if err != nil {
		if a.isOpen(t) && t.doc.TrackEdits() == version {
			a.removeTab(t)
			if len(a.tabs) == 0 {
				a.NewFile()
			}
		}
		if err == codec.ErrBinary {
			a.binaryError(r.path)
			return
		}
		a.say(i18n.F("openFailed", map[string]any{"path": t.path}))
		return
	}
	if t.doc.TrackEdits() != version {
		// The user typed before the file was ready; the text stays theirs.
		t.loading = false
		t.pendingSession = nil
		a.longLine(t, t.doc.String())
		a.takeFocus()
		a.redraw()
		return
	}
	a.putLoaded(t, doc, loaded)
	if r.remember {
		a.rememberFile(t.path)
	}
	t.loading = false
	if f := t.pendingSession; f != nil {
		t.pendingSession = nil
		a.restoreTab(t, *f)
	}
	a.takeFocus()
	a.redraw()
}

// put puts a text read from the file of t into the tab: the text, the scheme,
// the encoding and the ending, and the stamp it had when it was read.
func (a *App) put(t *tab, doc codec.Decoded) {
	a.putLoaded(t, doc, prepareLoaded(&doc))
}

func (a *App) putLoaded(t *tab, doc codec.Decoded, loaded loadedText) {
	st, _ := sys.Stat(t.path)
	a.putReload(t, doc, loaded, st, false)
}

func (a *App) putReload(t *tab, doc codec.Decoded, loaded loadedText, st sys.Stamp, automatic bool) {
	selection := t.doc.Selection()
	a.forgetDraft(t)
	t.preview = false
	editor := loaded.editor
	if editor == nil {
		editor = newEditor(loaded.value)
	}
	a.setDoc(t, editor)
	t.enc = doc.Encoding
	if t.enc == "" {
		t.enc = codec.UTF8
	}
	t.ending = loaded.ending
	t.savedEnding = loaded.ending
	t.encDirty = false
	a.longLineKnown(t, loaded.value, loaded.longest)
	t.markSaved()
	// A later stat could acknowledge a write that arrived during layout.
	t.stamp, t.notified, t.missing = st, sys.Stamp{}, false
	if t.follow {
		t.followEnd()
	} else if automatic {
		selection.Start = min(selection.Start, t.doc.RuneCount())
		selection.End = min(selection.End, t.doc.RuneCount())
		t.doc.SetSelection(selection)
		t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
	}
}

// longestLine is the length in bytes of the longest line of text.
func longestLine(text string) int {
	longest := 0
	for {
		line, rest, more := strings.Cut(text, "\n")
		longest = max(longest, len(line))
		if !more {
			return longest
		}
		text = rest
	}
}

// longLine gives the tab what follows from the longest line of its text: a
// line too long to lay out in colors is read as plain text, and one too long
// to walk is not edited at all.
func (a *App) longLine(t *tab, text string) {
	a.longLineKnown(t, text, longestLine(text))
}

func (a *App) longLineKnown(t *tab, text string, longest int) {
	t.readOnly = longest > readOnlyLineLimit
	t.unlit = longest > highlightLineLimit
	a.setTabLanguage(t, a.chooseLanguage(t, text))
	if t.readOnly {
		a.say(i18n.F("hugeLineReadOnly", map[string]any{"limit": megabytes(readOnlyLineLimit)}))
	}
}

func (a *App) chooseLanguage(t *tab, text string) *languages.Language {
	switch {
	case t.langChosen:
		return languages.Named(t.lang)
	case t.path == "" || !a.settings.AutoSyntax:
		return languages.Named(a.settings.DefaultSyntax)
	default:
		return languages.ForText(t.path, text)
	}
}

// refreshLanguage re-runs auto-detection without re-walking the text's lines.
func (a *App) refreshLanguage(t *tab, text string) {
	a.setTabLanguage(t, a.chooseLanguage(t, text))
}

// setTabLanguage reads the tab with l: the buffer highlights it unless the
// text is one whose line is too long for that, in which case the scheme is
// only what the bar and the menus name and the text stays plain.
func (a *App) setTabLanguage(t *tab, l *languages.Language) {
	t.completion = completion{}
	t.lang = ""
	if l != nil {
		t.lang = l.Name
	}
	a.applyCode(t)
}

// applyCode gives the tab's editor the code editing options of its scheme
// and the indentation style of the file.
func (a *App) applyCode(t *tab) {
	if t.doc == nil {
		return
	}
	var l *languages.Language
	if !t.unlit {
		l = languages.Named(t.lang)
	}
	comment := "//"
	indentAfter := "{[("
	if l != nil {
		if c := l.CommentPrefix(); c != "" {
			comment = c
		}
		if l.ColonIndent {
			indentAfter += ":"
		}
	}
	t.indent = t.detectIndent(a.settings)
	t.doc.SetCode(text.CodeOptions{
		TabWidth:    t.tabWidth(a.settings),
		HardTabs:    t.indent.hard,
		AutoIndent:  true,
		AutoClose:   true,
		IndentAfter: indentAfter,
		LineComment: comment,
	})
}
