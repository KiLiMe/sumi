package app

import (
	"strings"
	"unicode/utf8"

	"github.com/vivaui/viva/text"

	"sumi/internal/languages"
)

func (a *App) jumpBracket()   { a.navigateBracket(false) }
func (a *App) selectBracket() { a.navigateBracket(true) }

func (a *App) navigateBracket(selectPair bool) {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	doc := t.doc
	at := doc.ByteOffset(doc.Caret())
	open, close, ok := text.MatchBracket(doc.String(), at)
	if !ok {
		return
	}
	// MatchBracket prefers the bracket on the left, including inside an empty pair.
	anchor, target := open, close+1
	if selectPair {
		anchor, target = open+1, close
	}
	if at > open+1 {
		anchor, target = target, anchor
	}
	if selectPair {
		doc.SetSelection(text.Range{Start: doc.RuneIndex(anchor), End: doc.RuneIndex(target)})
	} else {
		doc.MoveTo(doc.RuneIndex(target), false)
	}
	t.view.Code.Reveal(target)
	a.redraw()
}

func canBlockComment(t *tab) bool {
	if t == nil || t.loading || t.isReadOnly() {
		return false
	}
	lang := languages.Named(t.lang)
	return lang != nil && lang.BlockComment[0] != "" && lang.BlockComment[1] != ""
}

func (a *App) toggleBlockComment() {
	a.edit(func(t *tab) {
		if !canBlockComment(t) {
			return
		}
		markers := languages.Named(t.lang).BlockComment
		left, right := markers[0], markers[1]
		doc := t.doc
		s, sel := doc.String(), doc.Selection()
		start, end := doc.ByteOffset(sel.Start), doc.ByteOffset(sel.End)
		if start == end {
			start = strings.LastIndexByte(s[:start], '\n') + 1
			line, _, _ := strings.Cut(s[start:], "\n")
			end = start + len(strings.TrimSuffix(line, "\r"))
		}
		body := s[start:end]
		result := body
		inner := doc.RuneIndex(start)
		switch {
		case len(body) >= len(left)+len(right) && strings.HasPrefix(body, left) && strings.HasSuffix(body, right):
			body = body[len(left) : len(body)-len(right)]
			result = body
		case strings.HasSuffix(s[:start], left) && strings.HasPrefix(s[end:], right):
			start -= len(left)
			end += len(right)
			inner = doc.RuneIndex(start)
		default:
			result = left + body + right
			inner += utf8.RuneCountInString(left)
		}
		after := text.Range{Start: inner, End: inner + utf8.RuneCountInString(body)}
		if sel.Start != sel.End && doc.Caret() == sel.Start {
			after.Start, after.End = after.End, after.Start
		}
		target := text.Range{Start: doc.RuneIndex(start), End: doc.RuneIndex(end)}
		err := doc.ReplaceRangesWith([]text.Replacement{{Range: target, Text: result}}, text.ReplaceRangesOptions{AfterSelection: &after, RequireUndo: true})
		if err != nil {
			a.transformError(err)
		}
	})
}
