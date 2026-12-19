package app

import (
	"slices"
	"strings"

	"github.com/vivaui/viva/text"
)

func cellAdvance(r rune, col, width int) int {
	if r == '\t' {
		return width - col%width
	}
	return text.CellWidth(r)
}

// Both ends use logical lines, even when the view wraps a line across rows.
func selectRectangle(doc *text.Editor, anchor, head, width int) {
	if width <= 0 {
		width = 4
	}
	value := doc.String()
	position := func(index int) (int, int) {
		end := doc.ByteOffset(index)
		start := strings.LastIndexByte(value[:end], '\n') + 1
		col := 0
		for _, r := range value[start:end] {
			col += cellAdvance(r, col, width)
		}
		return start, col
	}
	a, left := position(anchor)
	b, right := position(head)
	start := min(a, b)
	base := doc.RuneIndex(start)
	var ranges []text.Range
	for {
		line, _, _ := strings.Cut(value[start:], "\n")
		at := func(target int) int {
			col, index := 0, base
			for _, r := range line {
				step := cellAdvance(r, col, width)
				// Snap to the closest cell boundary and keep combining marks with their base.
				if step > 0 && target-col < (step+1)/2 {
					break
				}
				col += step
				index++
			}
			return index
		}
		ranges = append(ranges, text.Range{Start: at(left), End: at(right)})
		if start == max(a, b) {
			break
		}
		start += len(line) + 1
		base += runeCount(line) + 1
	}
	main := 0
	if b > a {
		main = len(ranges) - 1
	}
	doc.SetSelections(ranges, main)
}

func (a *App) selectNextOccurrence() {
	t := a.current()
	if t == nil || t.loading || t.doc == nil || t.readOnly {
		return
	}
	doc := t.doc
	value := doc.String()
	primary := doc.Selection()
	if primary.Start == primary.End {
		word := text.WordRange(value, primary.Start)
		if !t.blankRange(value, word) {
			doc.AddSelection(word)
		}
		return
	}
	needle := selectedText(doc, primary)
	spans := doc.SelectionSpans()
	primaryStart := doc.ByteOffset(primary.Start)
	main := slices.IndexFunc(spans, func(span text.Span) bool { return span.Start == primaryStart })
	// Search only the gaps so an overlapping match cannot merge two selections.
	for j := 0; j <= len(spans); j++ {
		k := (main + 1 + j) % (len(spans) + 1)
		lo, hi := 0, len(value)
		if k > 0 {
			lo = spans[k-1].End
		}
		if k < len(spans) {
			hi = spans[k].Start
		}
		if offset := strings.Index(value[lo:hi], needle); offset >= 0 {
			start := doc.RuneIndex(lo + offset)
			doc.AddSelection(text.Range{Start: start, End: start + (primary.End - primary.Start)})
			return
		}
	}
}

func selectionClipboard(doc *text.Editor) string {
	if doc.SelectionCount() == 1 {
		return selectedText(doc, doc.Selection())
	}
	value := doc.String()
	var pieces []string
	nonempty := false
	for _, span := range doc.SelectionSpans() {
		pieces = append(pieces, value[span.Start:span.End])
		nonempty = nonempty || span.Start != span.End
	}
	if !nonempty {
		return ""
	}
	return strings.Join(pieces, "\n")
}

func pasteSelectionLines(doc *text.Editor, value string) bool {
	if strings.Count(value, "\n")+1 != doc.SelectionCount() {
		return false
	}
	lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	ranges := doc.Selections()
	edits := make([]text.Replacement, len(ranges))
	main, shift := 0, 0
	for i, r := range ranges {
		if r == doc.Selection() {
			main = i
		}
		edits[i] = text.Replacement{Range: r, Text: lines[i]}
		pos := r.Start + shift + runeCount(lines[i])
		ranges[i] = text.Range{Start: pos, End: pos}
		shift = pos - r.End
	}
	if err := doc.ReplaceRangesWith(edits, text.ReplaceRangesOptions{AfterSelection: &ranges[main]}); err != nil {
		return false
	}
	doc.SetSelections(ranges, main)
	return true
}
