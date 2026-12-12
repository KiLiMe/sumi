package app

import (
	"github.com/egoist/mygo"

	"sumi/internal/codec"
	"sumi/internal/i18n"
)

// encodings are what the menu offers: what a text file is read and written
// with on the platforms this editor runs on.
var encodings = []codec.Encoding{
	codec.UTF8,
	codec.UTF8BOM,
	codec.UTF16LE,
	codec.UTF16BE,
	codec.GB18030,
}

// encodingNames is the encodings as the status bar lists them: the names never
// change, so the list is made once and read every frame.
var encodingNames = func() []string {
	out := make([]string, len(encodings))
	for i, enc := range encodings {
		out[i] = string(enc)
	}
	return out
}()

// encodingNamed is the encoding of that name, false for a name this window does
// not offer: a session written by another version may name one, and the file's
// own encoding is a better answer than a guess.
func encodingNamed(name string) (codec.Encoding, bool) {
	for _, enc := range encodings {
		if string(enc) == name {
			return enc, true
		}
	}
	return "", false
}

// currentEncoding is what the tab in front is written with, UTF-8 while
// the window holds no tab at all.
func (a *App) currentEncoding() codec.Encoding {
	if t := a.current(); t != nil {
		return t.enc
	}
	return codec.UTF8
}

// encodingMenu is the submenu of encodings, one ticked with the one the tab
// was read with.
func (a *App) encodingMenu() *mygo.MenuItem {
	current := a.currentEncoding()
	items := make([]*mygo.MenuItem, 0, len(encodings))
	for _, enc := range encodings {
		items = append(items, radioItem("encoding:"+string(enc), string(enc), enc == current, func() { a.SetEncoding(enc) }))
	}
	return &mygo.MenuItem{Label: i18n.T("encodingMenu"), Disabled: !a.enabled("encoding"), Submenu: items}
}

// SetEncoding writes the file with another encoding from now on. The text
// does not change, the bytes on disk do, so the tab counts as changed.
func (a *App) SetEncoding(enc codec.Encoding) {
	t := a.current()
	if t == nil || t.loading || t.st.ReadOnly || t.enc == enc {
		return
	}
	t.enc = enc
	t.encDirty = true
	a.refresh()
}
