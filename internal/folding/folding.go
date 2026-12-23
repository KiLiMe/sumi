// Package folding computes which lines fold and how deep each line sits.
// JSON and INI follow the folding state machines of Notepad4's lexers
// (LexJSON and LexProps); other schemes keep sumi's brace/indent ranges.
package folding

import "sumi/internal/languages"

// Line is one logical line's fold state. Level 0 is the top level, matching
// Scintilla's SC_FOLDLEVELBASE.
type Line struct {
	Level  int
	Header bool
}

// Range is one foldable block. LastLine is the last line whose level stays
// above the header's level, so it also carries the closing brace or the last
// body line where Notepad4 draws a fold corner.
type Range struct {
	Header, LastLine int
}

type Result struct {
	Lines  []Line
	Ranges []Range
}

// Compute builds the fold levels and foldable ranges of value in language.
func Compute(value, language string) Result {
	var lines []Line
	switch {
	case languages.IsINI(language):
		lines = iniLines(value)
	case isJSON(language):
		lines = jsonLines(value)
	default:
		lines = indentLines(value)
	}
	return Result{Lines: lines, Ranges: rangesOf(lines)}
}

func isJSON(language string) bool {
	l := languages.Named(language)
	return l != nil && l.Name == "JSON"
}

// rangesOf turns per-line fold levels into foldable blocks. A line folds a
// following line whenever its level is higher, as Scintilla's GetLastChild
// tests for a subordinate level.
func rangesOf(lines []Line) []Range {
	var ranges []Range
	for i, line := range lines {
		if !line.Header {
			continue
		}
		end := i
		for j := i + 1; j < len(lines) && lines[j].Level > line.Level; j++ {
			end = j
		}
		if end > i {
			ranges = append(ranges, Range{Header: i, LastLine: end})
		}
	}
	return ranges
}
