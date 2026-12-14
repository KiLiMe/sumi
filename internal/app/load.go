package app

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/sys"
)

// loadLimit is the size past which a file is read off the thread that
// draws: reading and decoding a large file there would hold the window
// still until it is done.
const loadLimit = 4 << 20

// maxOpenBytes is the largest file the window opens. Past it the text, its
// lines and its undo history cost more memory than the window is worth, and
// reading it would be the last thing the window did.
const maxOpenBytes = 200 << 20

// highlightLineLimit is the longest line worth laying out in colors: a whole
// line is painted on every frame, so the one line of a minified script would
// cost what the file weighs (zpad stops at the same 128 KB).
const highlightLineLimit = 128 << 10

// readOnlyLineLimit is the longest line worth editing: a keystroke walks the
// line it is on, so a text with a longer one is shown read-only rather than
// slow (FeatherPad stops a little under this, at 500 thousand characters).
const readOnlyLineLimit = 1 << 20

// megabytes names one of the limits above as the window says it, so that the
// words and the number cannot drift apart.
func megabytes(size int) string { return fmt.Sprintf("%d MB", size>>20) }

func (a *App) binaryWanted(path string, data []byte) bool {
	if !codec.LooksBinary(data[:min(len(data), codec.SniffBytes)]) {
		return true
	}
	return a.ask(mygo.MessageQuestion, "binaryFileTitle", "binaryFileAsk", "openAnyway", false,
		map[string]any{"name": filepath.Base(path)})
}

// pendingRead is a file waiting to be read: the tab it goes in, and the version
// of the text the tab held when it was queued, which a keystroke changes.
type pendingRead struct {
	tab            *tab
	version        uint64
	path           string
	reload         bool
	disk, original sys.Stamp
	enc            codec.Encoding
	ending         string
}

// openLater shows the tab at once and hands its file to the reader, so that the
// window stays alive while a large file comes in.
func (a *App) openLater(path string) {
	t := a.place(path, codec.Decoded{})
	t.loading = true
	t.st.ReadOnly = true
	a.message = ""
	a.refresh()
	a.queueRead(pendingRead{tab: t, path: t.path, version: t.buf.Version()})
}

func (a *App) queueRead(r pendingRead) {
	a.pending = append(a.pending, r)
	if head, ok := a.nextRead(); ok {
		a.readFile(head)
	}
}

// nextRead takes the file at the head of the queue, if nothing is being read
// and one is waiting: the queue is one deep by design, and a tab closed while
// it waited is skipped rather than read for nobody.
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

// readFile reads the file of head off the thread that draws, and hands the text
// back to the main thread.
func (a *App) readFile(head pendingRead) {
	go func() {
		doc, err := sys.ReadText(head.path)
		mygo.RunOnMain(func() { a.finishRead(head, doc, err) })
	}()
}

func (a *App) finishRead(r pendingRead, doc codec.Decoded, err error) {
	t, version := r.tab, r.version
	defer func() {
		a.reading = false
		if head, ok := a.nextRead(); ok {
			a.readFile(head)
		}
	}()
	if !a.isOpen(t) {
		// The tab was closed while its file was read: nothing to fill.
		return
	}
	if r.reload {
		t.reloading = false
		// Reload keeps the original tab editable while the reader runs.
		if t.path != r.path || t.buf.Version() != version || t.stamp != r.original || t.enc != r.enc || t.ending != r.ending {
			return
		}
		if st, statErr := sys.Stat(r.path); err != nil || statErr != nil || st != r.disk {
			a.say(i18n.F("openFailed", map[string]any{"path": r.path}))
			return
		}
		a.put(t, doc)
		a.refresh()
		a.say(i18n.F("reloaded", map[string]any{"path": r.path}))
		return
	}
	if err != nil {
		// The tab never held anything but the wait: it goes with the
		// failure, and the message says why.
		if i := slices.Index(a.tabs, t); i >= 0 && t.buf.Version() == version {
			a.CloseTab(i)
		}
		a.say(i18n.F("openFailed", map[string]any{"path": t.path}))
		return
	}
	if t.buf.Version() != version {
		// The user typed before the file was ready; the text stays theirs.
		t.loading = false
		a.longLine(t, t.buf.String())
		a.refresh()
		return
	}
	a.put(t, doc)
	t.loading = false
	a.refresh()
}

// isOpen tells whether the tab is still one of the window's: the work that
// comes back from a goroutine asks before it touches a tab the user may have
// closed meanwhile.
func (a *App) isOpen(t *tab) bool { return slices.Contains(a.tabs, t) }

// put puts a text read from the file of t into the tab: the text, the scheme
// it is read with, the encoding and the ending of the file, which saving
// writes back, and the stamp it had when it was read, so that a later change
// by another program is noticed and this read is not.
func (a *App) put(t *tab, doc codec.Decoded) {
	// The text on screen is the file's again, so a copy of what it had is a
	// copy of nothing.
	a.forgetDraft(t)
	t.buf.Reset(doc.Text)
	a.longLine(t, doc.Text)
	t.enc = doc.Encoding
	t.ending = t.buf.LineEnding()
	t.savedEnding = t.ending
	t.encDirty = false
	a.stamp(t)
}

// longestLine is the length in bytes of the longest line of the buffer. It
// reads the text a chunk at a time, so measuring a large one copies none of it
// (zpad's hasLongLine): the buffer keeps its lines with \n, whatever the file
// spelled them with, so a line is what lies between two of those.
func longestLine(buf *editor.Buffer) int {
	snap := buf.Snapshot()
	longest, current := 0, 0
	snap.Chunks(0, snap.Len(), func(piece string) bool {
		for {
			nl := strings.IndexByte(piece, '\n')
			if nl < 0 {
				current += len(piece)
				return true
			}
			longest = max(longest, current+nl)
			current = 0
			piece = piece[nl+1:]
		}
	})
	return max(longest, current)
}

// longLine gives the tab what follows from the longest line of its text: a line
// too long to lay out in colors is read as plain text, and one too long to walk
// is not edited at all. Both are said where the user looks — the bar names the
// scheme as unlit and marks the tab read-only — because a window that quietly
// stopped coloring a file would read as a highlighter that broke.
func (a *App) longLine(t *tab, text string) {
	longest := longestLine(t.buf)
	t.st.ReadOnly = longest > readOnlyLineLimit
	var l *editor.Language
	if t.path != "" {
		l = languages.ForText(t.path, text)
	}
	// A text with no scheme has none to leave unlit: the bar would otherwise
	// say "plain text (not highlighted)", which is one thing said twice.
	t.unlit = l != nil && longest > highlightLineLimit
	t.setLanguage(l)
	if t.st.ReadOnly {
		a.say(i18n.F("hugeLineReadOnly", map[string]any{"limit": megabytes(readOnlyLineLimit)}))
	}
}
