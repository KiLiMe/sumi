package languages

import (
	"cmp"
	"slices"
	"strings"
)

// Common keeps the most frequently selected schemes first. The initial
// choices also break ties until the user has built up a history.
func Common(uses map[string]int) []string {
	names := []string{"Go", "JavaScript", "JSON", "Markdown", "Python", "TOML"}
	for _, l := range All() {
		if uses[l.Name] > 0 && !slices.Contains(names, l.Name) {
			names = append(names, l.Name)
		}
	}
	slices.SortStableFunc(names, func(a, b string) int { return cmp.Compare(uses[b], uses[a]) })
	return names[:min(len(names), 6)]
}

// Exact extensions outrank partial names, so typing js selects JavaScript
// even when another scheme also contains those letters.
func Search(q string) []string {
	q = strings.ToLower(strings.TrimSpace(q))
	var exact, partial []string
	for _, l := range All() {
		match := strings.Contains(strings.ToLower(l.Name), q)
		found := strings.EqualFold(l.Name, q)
		for _, terms := range [][]string{l.Aliases, l.Extensions, l.Filenames} {
			for _, term := range terms {
				term = strings.ToLower(term)
				found = found || term == q || strings.TrimPrefix(term, ".") == q
				match = match || strings.Contains(term, q)
			}
		}
		if found {
			exact = append(exact, l.Name)
		} else if match {
			partial = append(partial, l.Name)
		}
	}
	return append(exact, partial...)
}
