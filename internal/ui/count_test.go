package ui

import "testing"

// TestCountTextOfLinesAndWords: the stats of a text say where its lines start,
// how many characters come before each of them, and how many words it holds.
func TestCountTextOfLinesAndWords(t *testing.T) {
	text := "one two\nthree\n\nfour"
	st := CountText(text)
	if got := len(st.Starts); got != 4 {
		t.Errorf("the text has %d lines, want 4", got)
	}
	if want := []int{0, 8, 14, 15}; !equalInts(st.Starts, want) {
		t.Errorf("the lines start at %v, want %v", st.Starts, want)
	}
	// "one two" is 7 characters, "three" 5, the empty line none.
	if want := []int{0, 7, 12, 12}; !equalInts(st.Chars, want) {
		t.Errorf("the character counts are %v, want %v", st.Chars, want)
	}
	if st.Words != 4 {
		t.Errorf("the text holds %d words, want 4", st.Words)
	}
}

// TestCountTextCountsCharactersNotBytes: a Chinese sentence is counted in
// characters, one per ideograph, and one word per run of them.
func TestCountTextCountsCharactersNotBytes(t *testing.T) {
	text := "中文两行\n第二行"
	st := CountText(text)
	if got := st.Chars[len(st.Chars)-1]; got != 4 {
		t.Errorf("the first line holds %d characters, want 4", got)
	}
	if got := st.Words; got != 2 {
		t.Errorf("the text holds %d words, want 2 (one run per line)", got)
	}
	if got := st.CharsTo(text, len("中文两行\n")); got != 5 {
		t.Errorf("the second line starts at character %d, want 5", got)
	}
}

// TestCharsAndWordsOfASelection: the bar's "selected" numbers come from the
// same stats as the caret's.
func TestCharsAndWordsOfASelection(t *testing.T) {
	text := "alpha beta\ngamma"
	st := CountText(text)
	start, end := 0, len("alpha beta")
	if got := st.CharsBetween(text, start, end); got != 10 {
		t.Errorf("the selection holds %d characters, want 10", got)
	}
	if got := st.WordsIn(text, start, end); got != 2 {
		t.Errorf("the selection holds %d words, want 2", got)
	}
	// The whole text: the words of both lines.
	if got := st.WordsIn(text, 0, len(text)); got != 3 {
		t.Errorf("the whole text holds %d words, want 3", got)
	}
}

// TestCharsToEndsAtTheEndOfTheText: a caret past the last character counts the
// characters before it rather than running off the stats.
func TestCharsToEndsAtTheEndOfTheText(t *testing.T) {
	text := "abc\ndef"
	st := CountText(text)
	if got := st.CharsTo(text, len(text)+5); got != 7 {
		t.Errorf("a caret past the end is at character %d, want 7", got)
	}
	if got := st.CharsTo(text, 0); got != 1 {
		t.Errorf("the first character is at %d, want 1", got)
	}
}

// TestCountTextWithoutABreakAtTheEnd: the last line is counted even when the
// text does not end with a break, which is most files.
func TestCountTextWithoutABreakAtTheEnd(t *testing.T) {
	st := CountText("one\n\ntwo")
	if got := len(st.Starts); got != 3 {
		t.Fatalf("the text has %d lines, want 3", got)
	}
	// "one" and an empty line come before it: three characters.
	if got := st.Chars[2]; got != 3 {
		t.Errorf("the third line starts at character %d, want 3", got)
	}
	if got := st.Starts[2]; got != 5 {
		t.Errorf("the third line starts at byte %d, want 5", got)
	}
}

func equalInts(got, want []int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
