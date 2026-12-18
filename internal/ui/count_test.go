package ui

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTextStatsMatchesDirectCounts(t *testing.T) {
	texts := []string{
		"",
		"hello world\nsecond line\n",
		"a b\n\nc_1 d2\n",
		"αβγ δε\n中文 words\twith tab\n",
		"one\r\ntwo\r\n",
		strings.Repeat("lorem ipsum ", 4) + "\n" + strings.Repeat("x", 80) + "\nend",
	}
	for _, text := range texts {
		stats := CountText(text)
		if stats.Words != countWords(text) {
			t.Fatalf("Words %q: got %d want %d", text, stats.Words, countWords(text))
		}
		var bounds []int
		for i := range text {
			bounds = append(bounds, i)
		}
		bounds = append(bounds, len(text))
		for _, start := range bounds {
			if got, want := stats.CharsTo(text, start), utf8.RuneCountInString(strings.ReplaceAll(text[:start], "\n", ""))+1; got != want {
				t.Fatalf("CharsTo %q at %d: got %d want %d", text, start, got, want)
			}
			for _, end := range bounds {
				if end < start {
					continue
				}
				wantChars := utf8.RuneCountInString(strings.ReplaceAll(text[start:end], "\n", ""))
				if got := stats.CharsBetween(text, start, end); got != wantChars {
					t.Fatalf("CharsBetween %q [%d,%d): got %d want %d", text, start, end, got, wantChars)
				}
				if got, want := stats.WordsIn(text, start, end), countWords(text[start:end]); got != want {
					t.Fatalf("WordsIn %q [%d,%d): got %d want %d", text, start, end, got, want)
				}
				wantLines := 0
				if start != end {
					wantLines = strings.Count(text[start:end], "\n") + 1
				}
				if got := stats.LinesIn(start, end); got != wantLines {
					t.Fatalf("LinesIn %q [%d,%d): got %d want %d", text, start, end, got, wantLines)
				}
			}
		}
	}
}
