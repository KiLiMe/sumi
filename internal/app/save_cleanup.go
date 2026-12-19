package app

import (
	"strings"

	"github.com/vivaui/viva/text"
)

// Keep one changed span so even millions of short lines need only one
// history primitive. Map both endpoints while the individual cuts are known.
func planSaveCleanup(doc *text.Editor, trim, finalLF bool) (string, []text.Replacement, text.ReplaceRangesOptions) {
	src := doc.String()
	if !trim && (!finalLF || src == "" || strings.HasSuffix(src, "\n")) {
		return src, nil, text.ReplaceRangesOptions{}
	}
	sel := doc.Selection()
	if doc.Caret() == sel.Start {
		sel.Start, sel.End = sel.End, sel.Start
	}
	after := sel
	var out strings.Builder
	first, copied := -1, 0
	anchor, caret := doc.ByteOffset(sel.Start), doc.ByteOffset(sel.End)
	if trim {
		for start := 0; start < len(src); {
			line, _, _ := strings.Cut(src[start:], "\n")
			end := start + len(line)
			cut := start + len(strings.TrimRight(line, " \t"))
			if cut < end {
				if first < 0 {
					first = cut
					out.Grow(len(src))
				}
				out.WriteString(src[copied:cut])
				// Spaces and tabs each occupy one byte and one rune.
				width := end - cut
				after.Start -= min(width, max(0, anchor-cut))
				after.End -= min(width, max(0, caret-cut))
				copied = end
			}
			start = end + 1
		}
	}
	value := src
	if first >= 0 {
		out.WriteString(src[copied:])
		value = out.String()
	}
	// Keep an EOF caret on the original line, before any new terminator.
	if finalLF && value != "" && !strings.HasSuffix(value, "\n") {
		if first < 0 {
			first = len(src)
			out.Grow(len(src) + 1)
			out.WriteString(src)
		}
		out.WriteByte('\n')
		value = out.String()
		copied = len(src)
	}
	if first < 0 {
		return src, nil, text.ReplaceRangesOptions{}
	}
	target := text.Range{Start: doc.RuneIndex(first), End: doc.RuneIndex(copied)}
	suffix := len(src) - copied
	edits := []text.Replacement{{Range: target, Text: value[first : len(value)-suffix]}}
	return value, edits, text.ReplaceRangesOptions{AfterSelection: &after, RequireUndo: true}
}
