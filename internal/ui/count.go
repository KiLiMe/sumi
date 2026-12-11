package ui

import (
	"sort"
	"unicode"
	"unicode/utf8"
)

// CountLimit is the size up to which the bar counts a text as it draws.
// Counting walks the whole text, and a file past this size would pay that
// walk on every keystroke, so its numbers come from TextStats instead.
const CountLimit = 1 << 20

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
}

// isWordRune tells whether r is part of a word as the bar counts words: a
// letter, a digit, or an underscore.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// CountText makes the stats of text in one pass over its bytes.
func CountText(text string) *TextStats {
	st := &TextStats{
		Starts: append(make([]int, 0, 64), 0),
		Chars:  append(make([]int, 0, 64), 0),
	}
	chars, words, inWord := 0, 0, false
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == '\n' {
			// A line break ends its line rather than counting as a
			// character of it, as every editor counts.
			st.Starts = append(st.Starts, i+size)
			st.Chars = append(st.Chars, chars)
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
	return st
}

// line is the line the byte offset off falls on: the last one that starts at
// or before it.
func (s *TextStats) line(off int) int {
	i := sort.SearchInts(s.Starts, off+1) - 1
	if i < 0 {
		return 0
	}
	return i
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

// WordsIn counts the words from start to end: it walks the selection, which
// is why the bar only asks about a selection it can afford.
func (s *TextStats) WordsIn(text string, start, end int) int {
	if start > end {
		start, end = end, start
	}
	if start == end || start < 0 || end > len(text) {
		return 0
	}
	return countWords(text[start:end])
}

// Lines is how many lines the text has.
func (s *TextStats) Lines() int { return len(s.Starts) }
