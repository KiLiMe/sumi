package app

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"

	"sumi/internal/i18n"
	"sumi/internal/languages"
)

type completion struct {
	revision uint64
	caret    int
	suffix   string
}

func wordChar(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

// Prefer the nearest spelling in the file. Keep lookup bounded even in logs.
func wordSuffix(value string, at int, lang string, automatic bool) string {
	if at <= 0 || at > len(value) {
		return ""
	}
	if at < len(value) {
		r, _ := utf8.DecodeRuneInString(value[at:])
		if wordChar(r) || automatic && r != '\n' {
			return ""
		}
	}
	start := at
	for start > 0 {
		r, n := utf8.DecodeLastRuneInString(value[:start])
		if !wordChar(r) {
			break
		}
		start -= n
		if at-start > 256 {
			return ""
		}
	}
	prefix := value[start:at]
	if prefix == "" || automatic && utf8.RuneCountInString(prefix) < 2 {
		return ""
	}
	const radius = 64 << 10
	best, distance := "", radius+1
	lo, hi := max(0, start-radius), min(len(value), at+radius)
	for pos := lo; pos < hi; {
		i := strings.Index(value[pos:hi], prefix)
		if i < 0 {
			break
		}
		i += pos
		pos = i + len(prefix)
		if i == start {
			continue
		}
		if i > 0 {
			prev, _ := utf8.DecodeLastRuneInString(value[:i])
			if wordChar(prev) {
				continue
			}
		}
		end := pos
		for end < len(value) && end-pos <= 256 {
			r, n := utf8.DecodeRuneInString(value[end:])
			if !wordChar(r) {
				break
			}
			end += n
		}
		delta := max(i-start, start-i)
		if end > pos && end-pos <= 256 && delta < distance {
			best, distance = value[pos:end], delta
		}
	}
	if best == "" {
		if l := languages.Named(lang); l != nil {
			best = l.Complete(prefix)
		}
	}
	return best
}

func (t *tab) canComplete() bool {
	if t == nil || t.doc == nil || t.loading || t.isReadOnly() || t.doc.SelectionCount() != 1 {
		return false
	}
	sel := t.doc.Selection()
	_, composing := t.doc.Composition()
	return !composing && sel.Start == sel.End
}

func (t *tab) suggestion(auto bool) string {
	if !auto || !t.canComplete() {
		t.completion = completion{}
		return ""
	}
	c := &t.completion
	revision, caret := t.doc.TrackEdits(), t.doc.Caret()
	if c.revision != revision || c.caret != caret {
		*c = completion{revision: revision, caret: caret}
		c.suffix = wordSuffix(t.doc.String(), t.doc.ByteOffset(caret), t.lang, true)
	}
	return c.suffix
}

func (a *App) completeWord() {
	t := a.current()
	if !t.canComplete() {
		return
	}
	suffix := wordSuffix(t.doc.String(), t.doc.ByteOffset(t.doc.Caret()), t.lang, false)
	if suffix == "" {
		a.say(i18n.T("noCompletion"))
		return
	}
	t.doc.ReplaceRange(t.doc.Selection(), suffix)
	a.redraw()
}

func (t *tab) completionKey(ev gfx.KeyEvent) bool {
	c := &t.completion
	if c.suffix == "" || ev.Modifiers != 0 || (ev.Key != gfx.KeyTab && ev.Key != gfx.KeyEscape) || !t.canComplete() || c.revision != t.doc.TrackEdits() || c.caret != t.doc.Caret() {
		return false
	}
	if ev.Key == gfx.KeyTab {
		t.doc.ReplaceRange(text.Range{Start: c.caret, End: c.caret}, c.suffix)
	}
	c.suffix = ""
	return true
}
