package ui

import (
	"strings"

	"github.com/vivaui/viva/text"

	"sumi/internal/search"
)

const (
	occurrenceMaxBytes = 2 << 20
	occurrenceLimit    = 2000
)

type occurrenceCache struct {
	doc       *text.Editor
	revision  uint64
	selection text.Range
	marks     []search.Match
}

func (c *occurrenceCache) matches(doc *text.Editor) []search.Match {
	sel, revision := doc.Selection(), doc.TrackEdits()
	if c.doc == doc && c.revision == revision && c.selection == sel {
		return c.marks
	}
	*c = occurrenceCache{doc: doc, revision: revision, selection: sel}
	if sel.Start == sel.End || doc.RuneCount() > occurrenceMaxBytes {
		return nil
	}
	value := doc.String()
	if len(value) > occurrenceMaxBytes {
		return nil
	}
	start, end := doc.ByteOffset(sel.Start), doc.ByteOffset(sel.End)
	pattern := value[start:end]
	if strings.ContainsAny(pattern, "\r\n") || strings.TrimSpace(pattern) == "" {
		return nil
	}
	query, err := search.Compile(pattern, search.Options{CaseSensitive: true, WholeWord: search.IsWholeWord(value, start, end)})
	if err != nil {
		return nil
	}
	c.marks, _ = query.Matches(nil, value, occurrenceLimit)
	return c.marks
}
