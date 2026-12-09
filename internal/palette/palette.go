// Package palette decides what the command palette offers: the commands of
// the menu and the symbols of the tab in front, cut down to what the query
// names. It is pure: the app builds the items and draws the result.
package palette

import (
	"sort"
	"strings"
)

// Item is one thing the palette offers: a command of the menu, or a symbol
// of the tab in front.
type Item struct {
	// ID is what running it sends back: the id of an action ("cut"), or
	// "symbol:<line>" for a symbol.
	ID string
	// Title is what is shown, and what the query is matched against.
	Title string
	// Detail is the small text beside the title: the default key of a
	// command, the kind of a symbol.
	Detail string
}

// Limit is how many items a query keeps: more than fits on the screen is a
// list to narrow down, not to scroll.
const Limit = 200

// Match keeps the items the query names, best first, and drops the rest. The
// query is split on spaces and every word must start a word of a title, in
// either order: "sv all" finds "Save all files" as "sa al" does. A title
// that starts with a word of the query comes before one that has it further
// in, and a short title before a long one, so that "find" leads with Find
// rather than with Find previous.
//
// An empty query keeps the items in the order the app gave them: the
// commands as the menu lists them, then the symbols as the text reads.
func Match(items []Item, query string) []Item {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		if len(items) > Limit {
			return items[:Limit]
		}
		return items
	}
	type scored struct {
		item  Item
		score int
	}
	var kept []scored
	for _, it := range items {
		score, ok := match(words, it.Title)
		if !ok {
			continue
		}
		kept = append(kept, scored{it, score})
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].score != kept[j].score {
			return kept[i].score < kept[j].score
		}
		return len(kept[i].item.Title) < len(kept[j].item.Title)
	})
	out := make([]Item, 0, min(len(kept), Limit))
	for _, k := range kept {
		if len(out) == Limit {
			break
		}
		out = append(out, k.item)
	}
	return out
}

// match scores title against the words of a query: whether every word starts
// a word of the title, and how early the first of them comes, so that an
// earlier one is a better one.
func match(words []string, title string) (int, bool) {
	best := len(title) + 1
	for _, word := range words {
		at, ok := wordAt(title, word)
		if !ok {
			// The words may be typed as one, the way the title is read
			// rather than spelled: "savefile" names "Save File".
			return runAt(title, strings.Join(words, ""))
		}
		best = min(best, at)
	}
	return best, true
}

// runAt is where run starts the title with the spaces and punctuation taken
// out, so that a title is also reachable by its letters alone.
func runAt(title, run string) (int, bool) {
	letters := make([]byte, 0, len(title))
	for i := 0; i < len(title); i++ {
		if strings.IndexByte(" \t-:/()", title[i]) < 0 {
			letters = append(letters, title[i])
		}
	}
	if !strings.HasPrefix(strings.ToLower(string(letters)), run) {
		return 0, false
	}
	return len(title), true
}

// wordAt is where word starts a word of title, the word already in lower
// case: at its start, at a space, or after the punctuation that parts words
// in a title ("Close: others"), and at the start of a camel hump, so that
// "file" finds "SaveFileAs". It is false when it starts none.
func wordAt(title, word string) (int, bool) {
	lower := strings.ToLower(title)
	// Lowering may move the bytes, as with a dotted I; the humps are then
	// not known, and a prefix anywhere in the title will do.
	humps := len(lower) == len(title)
	for i := 0; i+len(word) <= len(lower); i++ {
		if !strings.HasPrefix(lower[i:], word) {
			continue
		}
		if i == 0 || !humps || startsWord(title, i) {
			return i, true
		}
	}
	return -1, false
}

// startsWord reports whether the byte at i starts a word of title.
func startsWord(title string, i int) bool {
	prev, cur := title[i-1], title[i]
	// A title in a language without spaces, as Chinese, has no word
	// boundaries to go by: every character may start what is typed.
	if cur >= 0x80 || prev >= 0x80 {
		return true
	}
	switch prev {
	case ' ', '-', ':', '/', '(', '\t':
		return true
	}
	// A camel hump: SaveFileAs is four words.
	return cur >= 'A' && cur <= 'Z' && (prev >= 'a' && prev <= 'z' || prev >= '0' && prev <= '9')
}

// Move is the item of a step of sel through n items: the ends lead back to
// the other end, as a list of keys does.
func Move(sel, n, step int) int {
	if n <= 0 {
		return 0
	}
	sel += step
	if sel < 0 {
		return n - 1
	}
	if sel >= n {
		return 0
	}
	return sel
}

// Window is the range of the n items of a list that is shown, so that the
// item at sel is in it: rows are shown from top down to last, and the window
// slides as sel moves past either end.
func Window(n, sel, rows int) (top, last int) {
	if n <= 0 || rows <= 0 {
		return 0, 0
	}
	rows = min(rows, n)
	if sel < 0 {
		sel = 0
	}
	if sel > n-1 {
		sel = n - 1
	}
	top = sel - rows + 1
	top = max(top, 0)
	return top, min(top+rows, n)
}
