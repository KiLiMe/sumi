package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/vivaui/viva/text"

	"sumi/internal/search"
)

func TestSelectionOccurrences(t *testing.T) {
	for _, tc := range []struct {
		value      string
		start, end int
		want       []search.Match
	}{
		{"foo Foo food _foo foo2 foo", 0, 3, []search.Match{{Start: 0, End: 3}, {Start: 23, End: 26}}},
		{"中文 中文字 中文", 0, 2, []search.Match{{Start: 0, End: 6}, {Start: 17, End: 23}}},
		{"food foo", 0, 3, []search.Match{{Start: 0, End: 3}, {Start: 5, End: 8}}},
		{"a.b axb xa.b", 0, 3, []search.Match{{Start: 0, End: 3}, {Start: 9, End: 12}}},
		{" a  a ", 0, 3, []search.Match{{Start: 0, End: 3}, {Start: 3, End: 6}}},
		{"abc", 1, 1, nil}, {"\t　 ", 0, 3, nil}, {"a\nb", 0, 3, nil}, {"a\rb", 0, 3, nil},
	} {
		doc := text.NewEditor(tc.value)
		doc.SetSelection(text.Range{Start: tc.start, End: tc.end})
		var cache occurrenceCache
		if got := cache.matches(doc); !slices.Equal(got, tc.want) {
			t.Errorf("%q got %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestOccurrenceCache(t *testing.T) {
	var cache occurrenceCache
	doc := text.NewEditor("a a b")
	first := text.Range{Start: 0, End: 1}
	doc.SetSelection(first)
	a := cache.matches(doc)
	if len(a) != 2 || &cache.matches(doc)[0] != &a[0] {
		t.Fatal("expected cached matches")
	}
	doc.SetSelection(text.Range{Start: 4, End: 5})
	if got := cache.matches(doc); len(got) != 1 || got[0].Start != 4 {
		t.Fatal(got)
	}
	doc.SetSelection(first)
	cache.matches(doc)
	doc.Insert("b")
	doc.SetSelection(first)
	if got := cache.matches(doc); len(got) != 2 || got[1].Start != 4 {
		t.Fatal(got)
	}
	other := text.NewEditor("a")
	other.SetSelection(first)
	if got := cache.matches(other); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestOccurrenceLimits(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  int
	}{
		{strings.Repeat("a ", occurrenceLimit+1), occurrenceLimit},
		{"a " + strings.Repeat("中", occurrenceMaxBytes/3+1), 0},
	} {
		doc := text.NewEditor(tc.value)
		doc.SetSelection(text.Range{Start: 0, End: 1})
		var cache occurrenceCache
		if got := len(cache.matches(doc)); got != tc.want {
			t.Errorf("got %d marks, want %d", got, tc.want)
		}
	}
}
