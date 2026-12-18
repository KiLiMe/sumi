package ui

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// CountLimit is the size up to which the bar counts a text as it draws.
// Counting walks the whole text, and a file past this size would pay that
// walk on every keystroke, so its numbers come from TextStats instead.
const CountLimit = 128 << 10

// TextStats is what the bar needs of a text too big to walk as it draws:
// where its lines start, how many characters come before each of them, and
// how many words it holds. It is made off the thread that draws (see
// internal/app's counter) and read here without a walk.
type TextStats struct {
	// Starts holds the byte offset each line starts at, the first one 0.
	Starts []int
	// Chars holds the number of characters before each line's start, so the
	// last entry is the characters in the text.
	Chars []int
	// Words is the words in the whole text, as the bar counts them.
	Words int
	// wordPrefix[i] is the number of words in the lines before line i.
	wordPrefix []int
}

// CountText makes the stats of text in one pass over its bytes.
func CountText(text string) *TextStats {
	// Exact capacities avoid repeated growth and copying for short lines.
	lines := strings.Count(text, "\n") + 1
	st := &TextStats{
		Starts:     make([]int, 1, lines),
		Chars:      make([]int, 1, lines),
		wordPrefix: make([]int, 1, lines+1),
	}
	chars, words, inWord := 0, 0, false
	for i := 0; i < len(text); {
		r, size := rune(text[i]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRuneInString(text[i:])
		}
		if r == '\n' {
			// A line break ends its line rather than counting as a
			// character of it, as every editor counts.
			st.Starts = append(st.Starts, i+size)
			st.Chars = append(st.Chars, chars)
			st.wordPrefix = append(st.wordPrefix, words)
			inWord = false
			i += size
			continue
		}
		letter := isWordRune(r)
		if letter && !inWord {
			words++
		}
		inWord = letter
		chars++
		i += size
	}
	st.Words = words
	st.wordPrefix = append(st.wordPrefix, words)
	return st
}

// line is the line the byte offset off falls on: the last one that starts at
// or before it.
func (s *TextStats) line(off int) int {
	return max(sort.SearchInts(s.Starts, off+1)-1, 0)
}

// isWordRune says whether r is part of a word, as the counts of the bar read
// a text.
func isWordRune(r rune) bool {
	if r < utf8.RuneSelf {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_'
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// CharsTo is the caret's place in characters at the byte offset off,
// counting from 1 as the bar counts it.
func (s *TextStats) CharsTo(text string, off int) int {
	if s == nil || len(s.Starts) == 0 {
		return 1
	}
	if off > len(text) {
		off = len(text)
	}
	i := s.line(off)
	start := s.Starts[i]
	if off < start {
		off = start
	}
	return s.Chars[i] + utf8.RuneCountInString(text[start:off]) + 1
}

// CharsBetween is how many characters the text from start to end holds, for
// the "selected" number of the bar.
func (s *TextStats) CharsBetween(text string, start, end int) int {
	if start > end {
		start, end = end, start
	}
	if start == end {
		return 0
	}
	return s.CharsTo(text, end) - s.CharsTo(text, start)
}

// WordsIn counts the words from start to end. Whole lines between the
// endpoints come from wordPrefix, so a selection over a large text only scans
// the parts of the first and last lines it cuts.
func (s *TextStats) WordsIn(text string, start, end int) int {
	if start > end {
		start, end = end, start
	}
	if start == end || start < 0 || end > len(text) {
		return 0
	}
	if s == nil || len(s.Starts) == 0 || len(s.wordPrefix) != len(s.Starts)+1 {
		return countWords(text[start:end])
	}
	first, last := s.line(start), s.line(end-1)
	if first == last {
		return s.wordsOnLine(text, first, start, end)
	}
	words := s.wordsOnLine(text, first, start, len(text))
	if first+1 < last {
		words += s.wordPrefix[last] - s.wordPrefix[first+1]
	}
	words += s.wordsOnLine(text, last, s.Starts[last], end)
	return words
}

// wordsOnLine counts the words of text[start:end] where start and end fall
// within line i, taking the whole line from wordPrefix when both ends cover it.
func (s *TextStats) wordsOnLine(text string, i, start, end int) int {
	lineStart := s.Starts[i]
	lineEnd := len(text)
	if i+1 < len(s.Starts) {
		lineEnd = s.Starts[i+1] - 1
	}
	start, end = max(start, lineStart), min(end, lineEnd)
	if end <= start {
		return 0
	}
	if start == lineStart && end == lineEnd {
		return s.wordPrefix[i+1] - s.wordPrefix[i]
	}
	return countWords(text[start:end])
}

// LinesIn is the number of lines the text from start to end covers, as the
// bar counts a selection: its line breaks plus one.
func (s *TextStats) LinesIn(start, end int) int {
	if start > end {
		start, end = end, start
	}
	if start == end {
		return 0
	}
	from := sort.SearchInts(s.Starts, start+1)
	to := sort.SearchInts(s.Starts, end+1)
	return to - from + 1
}
