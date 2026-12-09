package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/sys"
)

// loadLimit is the size past which a file is read off the thread that
// draws: reading and decoding a large file there would hold the window
// still until it is done.
const loadLimit = 4 << 20

// openLater shows the tab at once and reads its file in the background, so
// that the window stays alive while a large file comes in.
func (a *App) openLater(path string) {
	t := a.place(path, codec.Decoded{})
	t.loading = true
	// The version of the empty text the tab holds: a different one when the
	// file arrives means the user typed, and their text wins over the file.
	version := t.buf.Version()
	a.message = ""
	a.refresh()
	go func() {
		doc, err := sys.ReadText(path)
		mygo.RunOnMain(func() { a.fill(t, version, doc, err) })
	}()
}

// fill puts the text of a file read in the background into its tab, unless
// the tab is gone or the user typed into it meanwhile.
func (a *App) fill(t *tab, version uint64, doc codec.Decoded, err error) {
	if !a.holds(t) {
		// The tab was closed while its file was read: nothing to fill.
		return
	}
	if err != nil {
		// The tab never held anything but the wait: it goes with the
		// failure, and the message says why.
		if i := a.indexOf(t); i >= 0 && t.buf.Version() == version {
			a.CloseTab(i)
		}
		a.say(i18n.F("openFailed", map[string]any{"path": t.path}))
		return
	}
	if t.buf.Version() != version {
		// The user typed before the file was ready; the text stays theirs.
		t.loading = false
		a.refresh()
		return
	}
	a.put(t, doc)
	t.loading = false
	a.refresh()
}

// put puts a text read from the file of t into the tab: the text, the scheme
// it is read with, the encoding and the ending of the file, which saving
// writes back, and the stamp it had when it was read, so that a later change
// by another program is noticed and this read is not.
func (a *App) put(t *tab, doc codec.Decoded) {
	t.buf.Reset(doc.Text)
	t.buf.SetLanguage(editor.LanguageForText(t.path, doc.Text))
	t.enc = doc.Encoding
	t.ending, t.savedEnding = t.buf.LineEnding(), t.buf.LineEnding()
	t.encDirty = false
	if st, err := sys.Stat(t.path); err == nil {
		t.stamp = st
	}
}

// holds tells whether the tab is still one of the window's.
func (a *App) holds(t *tab) bool { return a.indexOf(t) >= 0 }

// indexOf is where the tab sits in the window, -1 when it is not there.
func (a *App) indexOf(t *tab) int {
	for i, open := range a.tabs {
		if open == t {
			return i
		}
	}
	return -1
}
