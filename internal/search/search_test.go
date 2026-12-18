package search

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func m(start, end int) Match { return Match{Start: start, End: end} }

func ms(pairs ...int) []Match {
	var out []Match
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, m(pairs[i], pairs[i+1]))
	}
	return out
}

func mustCompile(t testing.TB, pattern string, options Options) *Query {
	t.Helper()
	query, err := Compile(pattern, options)
	if err != nil {
		t.Fatalf("Compile(%q, %+v): %v", pattern, options, err)
	}
	return query
}

func spans(t testing.TB, pattern string, options Options, value string) []Match {
	t.Helper()
	matches, _ := mustCompile(t, pattern, options).Matches(nil, value, 0)
	return matches
}

func TestMatchesPlainText(t *testing.T) {
	sensitive := Options{CaseSensitive: true}
	cases := []struct {
		name, pattern, value string
		options              Options
		want                 []Match
	}{
		{"case sensitive", "ab", "ab AB aB ab", sensitive, ms(0, 2, 9, 11)},
		{"ignoring case", "ab", "ab AB aB xb", Options{}, ms(0, 2, 3, 5, 6, 8)},
		{"multi-byte offsets are bytes", "文", "中文 文", sensitive, ms(3, 6, 7, 10)},
		{"ignoring case in other scripts", "ÄB", "xäb ÄB", Options{}, ms(1, 4, 5, 8)},
		{"matches do not overlap", "aa", "aaaaa", sensitive, ms(0, 2, 2, 4)},
		{"special characters are plain", "a.b*", "a.b* axb", Options{}, ms(0, 4)},
		{"empty pattern", "", "abc", sensitive, nil},
		{"no match", "z", "abc", sensitive, nil},
		{"across lines", "b\nc", "a b\nc", sensitive, ms(2, 5)},
	}
	for _, c := range cases {
		if got := spans(t, c.pattern, c.options, c.value); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestWholeWord(t *testing.T) {
	cases := []struct {
		name, pattern, value string
		options              Options
		want                 []Match
	}{
		{"skips inner matches", "cat", "cat concat cats cat_ cat.", Options{CaseSensitive: true, WholeWord: true}, ms(0, 3, 21, 24)},
		{"a longer match may start inside a rejected one", "aa", "aaa aa", Options{CaseSensitive: true, WholeWord: true}, ms(4, 6)},
		{"ignoring case", "Cat", "CAT cats", Options{WholeWord: true}, ms(0, 3)},
		{"words in other scripts", "文字", "文字 汉文字", Options{CaseSensitive: true, WholeWord: true}, ms(0, 6)},
		{"punctuation at the end needs no boundary", "foo(", "foo( xfoo( foo(x", Options{CaseSensitive: true, WholeWord: true}, ms(0, 4, 11, 15)},
	}
	for _, c := range cases {
		if got := spans(t, c.pattern, c.options, c.value); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	// Like Notepad4, word options are ignored while an expression is searched.
	regex := Options{CaseSensitive: true, Regexp: true, WholeWord: true, WordStart: true}
	if got := spans(t, `c.t`, regex, "cat cut cats"); !reflect.DeepEqual(got, ms(0, 3, 4, 7, 8, 11)) {
		t.Errorf("regexp with word options: %+v", got)
	}
}

func TestWordStart(t *testing.T) {
	cases := []struct {
		name, pattern, value string
		options              Options
		want                 []Match
	}{
		{"starts of words only", "cat", "cat concat cats cat", Options{CaseSensitive: true, WordStart: true}, ms(0, 3, 11, 14, 16, 19)},
		{"whole word and start together", "cat", "cat concat cats cat", Options{CaseSensitive: true, WordStart: true, WholeWord: true}, ms(0, 3, 16, 19)},
		{"ignoring case", "Cat", "cat concat CAT", Options{WordStart: true}, ms(0, 3, 11, 14)},
		{"word characters in other scripts", "文字", "文字 汉文字", Options{CaseSensitive: true, WordStart: true}, ms(0, 6)},
	}
	for _, c := range cases {
		if got := spans(t, c.pattern, c.options, c.value); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestMatchesRegularExpressions(t *testing.T) {
	multiline := Options{CaseSensitive: true, Regexp: true}
	cases := []struct {
		name, pattern, value string
		options              Options
		want                 []Match
	}{
		{"digits", `\d+`, "a1 b22 c333", multiline, ms(1, 2, 4, 6, 8, 11)},
		{"line anchors", `^b`, "a\nb\nbc", multiline, ms(2, 3, 4, 5)},
		{"end of line", `a$`, "ba\nab\na", multiline, ms(1, 2, 6, 7)},
		{"ignoring case", `a+`, "aA a", Options{Regexp: true}, ms(0, 2, 3, 4)},
		{"zero-width matches", `^`, "a\nb", multiline, ms(0, 0, 2, 2)},
		{"dot does not cross a line", `a.b`, "a\nb axb", multiline, ms(4, 7)},
		{"dot crosses a line with dotall", `a.b`, "a\nb axb", Options{CaseSensitive: true, Regexp: true, DotAll: true}, ms(0, 3, 4, 7)},
	}
	for _, c := range cases {
		if got := spans(t, c.pattern, c.options, c.value); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	if _, err := Compile(`(`, Options{Regexp: true}); err == nil {
		t.Error("an unbalanced group compiled")
	}
	if _, err := Compile(`(`, Options{}); err != nil {
		t.Errorf("a plain parenthesis is not an expression: %v", err)
	}
}

func TestTransformBackslashes(t *testing.T) {
	if got := ExpandBackslashes(`a\nb\tc\r\n`); got != "a\nb\tc\r\n" {
		t.Errorf("escapes gave %q", got)
	}
	if got := ExpandBackslashes(`\a\b\e\f\v\\`); got != "\a\b\x1b\f\v\\" {
		t.Errorf("control escapes gave %q", got)
	}
	if got := ExpandBackslashes(`\x41\u4e2d\uD83D\uDE00`); got != "A中😀" {
		t.Errorf("hex escapes gave %q", got)
	}
	if got := ExpandBackslashes(`\q\xZZ`); got != `\q\xZZ` {
		t.Errorf("unknown escapes changed: %q", got)
	}
	if got := ExpandBackslashes(`\x4`); got != `\x4` {
		t.Errorf("short hex escape changed: %q", got)
	}
	// The option applies to a plain pattern and its replacement.
	options := Options{CaseSensitive: true, TransformBackslashes: true}
	if got := spans(t, `one\ntwo`, options, "one\ntwo one\\ntwo"); !reflect.DeepEqual(got, ms(0, 7)) {
		t.Errorf("transformed pattern matched %+v", got)
	}
	query := mustCompile(t, "x", options)
	if got, count := query.ReplaceAll("axb", `\n\t`); got != "a\n\tb" || count != 1 {
		t.Errorf("transformed replacement gave %q, %d", got, count)
	}
}

func TestWildcard(t *testing.T) {
	options := Options{CaseSensitive: false, Wildcard: true}
	query := mustCompile(t, `a?c*e`, options)
	value := "xx abcde yyy"
	got, _ := query.Matches(nil, value, 0)
	want := ms(3, 8)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("wildcard matches %+v, want %+v", got, want)
	}
	// A wildcard does not cross a line on its own.
	if got := spans(t, "a*e", Options{Wildcard: true}, "a\ne ae"); !reflect.DeepEqual(got, ms(4, 6)) {
		t.Errorf("wildcard across lines: %+v", got)
	}
	// Other expression characters are literal.
	if got := spans(t, "a.b+(c)", Options{Wildcard: true, CaseSensitive: true}, "axb a.b+(c)"); !reflect.DeepEqual(got, ms(4, 11)) {
		t.Errorf("literal expression characters: %+v", got)
	}
	if got, count := query.ReplaceAll("abcde", "X"); got != "X" || count != 1 {
		t.Errorf("wildcard replace gave %q, %d", got, count)
	}
}

func TestMatchesAreLimited(t *testing.T) {
	value := strings.Repeat("a ", 100)
	query := mustCompile(t, "a", Options{CaseSensitive: true})
	matches, truncated := query.Matches(nil, value, 10)
	if len(matches) != 10 || !truncated {
		t.Fatalf("limit 10 gave %d matches, truncated %v", len(matches), truncated)
	}
	if matches, truncated = query.Matches(nil, value, 100); len(matches) != 100 || truncated {
		t.Fatalf("limit 100 gave %d matches, truncated %v", len(matches), truncated)
	}
	if matches, _ = query.Matches(nil, strings.Repeat("a", DefaultLimit+50), 0); len(matches) != DefaultLimit {
		t.Fatalf("the default limit gave %d matches", len(matches))
	}
	regular := mustCompile(t, "a", Options{Regexp: true})
	if matches, truncated = regular.Matches(nil, value, 10); len(matches) != 10 || !truncated {
		t.Fatalf("regular expression limit gave %d matches, truncated %v", len(matches), truncated)
	}
}

func TestMatchesAppendToDst(t *testing.T) {
	query := mustCompile(t, "a", Options{CaseSensitive: true})
	dst := make([]Match, 1, 8)
	dst[0] = Match{Start: -1}
	got, _ := query.Matches(dst, "aa", 0)
	if len(got) != 3 || got[0].Start != -1 || got[1] != (m(0, 1)) {
		t.Fatalf("Matches did not append: %+v", got)
	}
}

func TestReplaceAll(t *testing.T) {
	cases := []struct {
		name, pattern, value, template string
		options                        Options
		want                           string
		count                          int
	}{
		{"plain", "a", "banana", "o", Options{CaseSensitive: true}, "bonono", 3},
		{"a dollar in plain text stays", "a", "ba", "$1", Options{CaseSensitive: true}, "b$1", 1},
		{"groups", `(\w+)@(\w+)`, "me@host you@there", "$2:$1", Options{CaseSensitive: true, Regexp: true}, "host:me there:you", 2},
		{"a replacement is not searched again", "a", "aa", "aa", Options{CaseSensitive: true}, "aaaa", 2},
		{"insert at line starts", `^`, "a\nb", "// ", Options{Regexp: true, CaseSensitive: true}, "// a\n// b", 2},
		{"deleting", "x", "axbxc", "", Options{CaseSensitive: true}, "abc", 2},
		{"whole words", "cat", "cat concat", "dog", Options{CaseSensitive: true, WholeWord: true}, "dog concat", 1},
		{"no match", "z", "abc", "y", Options{CaseSensitive: true}, "abc", 0},
		{"empty pattern", "", "abc", "y", Options{CaseSensitive: true}, "abc", 0},
		{"ignoring case", "ab", "AB ab", "x", Options{}, "x x", 2},
		{"multi-byte", "文", "中文x", "字", Options{CaseSensitive: true}, "中字x", 1},
	}
	for _, c := range cases {
		got, count := mustCompile(t, c.pattern, c.options).ReplaceAll(c.value, c.template)
		if got != c.want || count != c.count {
			t.Errorf("%s: %q, %d; want %q, %d", c.name, got, count, c.want, c.count)
		}
	}
}

func TestReplacementTemplates(t *testing.T) {
	query := mustCompile(t, `(?P<num>\d+)-(\d+)`, Options{CaseSensitive: true, Regexp: true})
	value := "1-2 and 30-40"
	matches, _ := query.Matches(nil, value, 0)
	if len(matches) != 2 {
		t.Fatal(matches)
	}
	cases := []struct{ template, want string }{
		{"$2/$1", "40/30"},
		{`\2/\1`, "40/30"},
		{`$0`, "30-40"},
		{`\0`, "30-40"},
		{`$&`, "30-40"},
		{`$$`, "$"},
		{`${num}!`, "30!"},
		{`$num!`, "30!"},
		{`\n`, "\n"},
		{`\q`, `\q`},
		{`$x`, ""},
		{"a\\", "a\\"},
	}
	for _, c := range cases {
		if got := query.Replacement(value, matches[1], c.template); got != c.want {
			t.Errorf("template %q gave %q, want %q", c.template, got, c.want)
		}
	}
	plain := mustCompile(t, "a", Options{CaseSensitive: true})
	if got := plain.Replacement("a", m(0, 1), "$1"); got != "$1" {
		t.Fatalf("plain replacement = %q", got)
	}
	// Backslashes in a regexp template work even without the transform option.
	bare := mustCompile(t, `(\w+)`, Options{CaseSensitive: true, Regexp: true})
	got, count := bare.ReplaceAll("a b", `\1\n`)
	if got != "a\n b\n" || count != 2 {
		t.Fatalf("regexp escape replacement gave %q, %d", got, count)
	}
}

func TestReplaceAllInRange(t *testing.T) {
	query := mustCompile(t, "a", Options{CaseSensitive: true})
	value := "a a a a"
	edit, count := query.ReplaceAllInRangeEdit(value, "b", m(2, 5))
	if count != 2 || edit != (Edit{Start: 2, End: 5, Text: "b b"}) {
		t.Fatalf("scoped edit %+v, %d", edit, count)
	}
	if got := value[:edit.Start] + edit.Text + value[edit.End:]; got != "a b b a" {
		t.Fatalf("scoped result %q", got)
	}
	regex := mustCompile(t, `^`, Options{Regexp: true, CaseSensitive: true})
	edit, count = regex.ReplaceAllInRangeEdit("a\nb\nc", ">", m(2, 3))
	if count != 1 || edit != (Edit{Start: 2, End: 2, Text: ">"}) {
		t.Fatalf("line start edit %+v, %d", edit, count)
	}
}

func TestNextPreviousIndex(t *testing.T) {
	matches := ms(2, 3, 5, 6, 9, 10)
	nexts := []struct{ offset, want int }{{0, 0}, {2, 0}, {3, 1}, {5, 1}, {6, 2}, {10, 0}, {99, 0}}
	for _, c := range nexts {
		if got := Next(matches, c.offset); got != c.want {
			t.Errorf("Next(%d) = %d, want %d", c.offset, got, c.want)
		}
	}
	previous := []struct{ offset, want int }{{0, 2}, {2, 2}, {3, 0}, {5, 0}, {6, 1}, {10, 2}, {99, 2}}
	for _, c := range previous {
		if got := Previous(matches, c.offset); got != c.want {
			t.Errorf("Previous(%d) = %d, want %d", c.offset, got, c.want)
		}
	}
	if Index(matches, 5, 6) != 1 || Index(matches, 5, 7) != -1 || Index(matches, 4, 4) != -1 || Index(nil, 0, 0) != -1 {
		t.Error("Index finds only an exact match")
	}
}

func TestShiftSpan(t *testing.T) {
	span := m(10, 20)
	if got := ShiftSpan(span, Edit{Start: 0, End: 2, Text: "longer"}); got != (m(14, 24)) {
		t.Errorf("shift before span: %+v", got)
	}
	if got := ShiftSpan(span, Edit{Start: 10, End: 12, Text: "x"}); got != (m(10, 19)) {
		t.Errorf("edit at start: %+v", got)
	}
	if got := ShiftSpan(span, Edit{Start: 15, End: 16, Text: "abc"}); got != (m(10, 22)) {
		t.Errorf("edit inside: %+v", got)
	}
	if got := ShiftSpan(span, Edit{Start: 25, End: 30, Text: "x"}); got != span {
		t.Errorf("edit after: %+v", got)
	}
	if got := ShiftSpan(span, Edit{Start: 5, End: 15, Text: "x"}); got != (m(6, 11)) {
		t.Errorf("edit over start: %+v", got)
	}
	if got := ShiftSpan(span, Edit{Start: 15, End: 25, Text: "x"}); got != (m(10, 16)) {
		t.Errorf("edit over end: %+v", got)
	}
}

// naive is a reference for plain case-sensitive search.
func naive(value, pattern string) []Match {
	var out []Match
	for from := 0; from < len(value); {
		index := strings.Index(value[from:], pattern)
		if index < 0 {
			break
		}
		out = append(out, Match{Start: from + index, End: from + index + len(pattern)})
		from += index + len(pattern)
	}
	return out
}

func TestPlainSearchAgreesWithStrings(t *testing.T) {
	random := rand.New(rand.NewSource(5))
	alphabet := []string{"a", "b", "A", "中", "é", " ", "\n"}
	build := func(n int) string {
		var out strings.Builder
		for range n {
			out.WriteString(alphabet[random.Intn(len(alphabet))])
		}
		return out.String()
	}
	for range 200 {
		value := build(random.Intn(40))
		pattern := build(1 + random.Intn(3))
		query := mustCompile(t, pattern, Options{CaseSensitive: true})
		got, _ := query.Matches(nil, value, 0)
		if want := naive(value, pattern); !reflect.DeepEqual(got, want) {
			t.Fatalf("value %q pattern %q: %+v, want %+v", value, pattern, got, want)
		}
	}
}

func TestMatchesInRangeKeepsScopeBeforeLimit(t *testing.T) {
	query := mustCompile(t, "a", Options{CaseSensitive: true})
	value := "a a a a"
	got, truncated := query.MatchesInRange(nil, value, m(4, 7), 10)
	if !reflect.DeepEqual(got, ms(4, 5, 6, 7)) || truncated {
		t.Fatalf("scoped matches %+v truncated %v", got, truncated)
	}
	// A limit counts only the matches inside the scope.
	got, truncated = query.MatchesInRange(nil, value, m(4, 7), 1)
	if !reflect.DeepEqual(got, ms(4, 5)) || !truncated {
		t.Fatalf("limited scoped matches %+v truncated %v", got, truncated)
	}
	// A long run of matches before the scope must not exhaust the limit.
	far := strings.Repeat("a ", 200) + "a"
	got, truncated = query.MatchesInRange(nil, far, m(len(far)-1, len(far)), 10)
	if len(got) != 1 || got[0] != (Match{Start: len(far) - 1, End: len(far)}) || truncated {
		t.Fatalf("far scope matches %+v truncated %v", got, truncated)
	}
	regex := mustCompile(t, "a", Options{CaseSensitive: true, Regexp: true})
	got, _ = regex.MatchesInRange(nil, value, m(4, 7), 10)
	if !reflect.DeepEqual(got, ms(4, 5, 6, 7)) {
		t.Fatalf("regex scoped matches %+v", got)
	}
}
