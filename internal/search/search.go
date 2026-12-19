// Package search finds and replaces text the way the find and replace dialog
// asks: plain text, wildcards or a regular expression, with case, word and
// backslash options, always working on UTF-8 strings and reporting byte
// offsets. It is a package of its own so the search rules stay pure and the
// window keeps only the dialog around them.
package search

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/vivaui/viva/text"
)

// DefaultLimit is how many matches Matches collects when asked for none in
// particular: more than a person can step through, and a bound on what an
// accidental pattern such as a single space can allocate in a megabyte of text.
const DefaultLimit = 10_000

// Options says how a pattern is read. The fields follow the check boxes of the
// dialog. WordStart and WholeWord apply to plain text, as Notepad4's Scintilla
// ignores them while an expression or wildcards drive the search.
type Options struct {
	// CaseSensitive makes "a" not match "A".
	CaseSensitive bool
	// WholeWord keeps only matches that do not sit inside a longer word.
	WholeWord bool
	// WordStart keeps only matches that begin at the start of a word.
	WordStart bool
	// Regexp reads the pattern as a regular expression.
	Regexp bool
	// DotAll lets "." match a line break in a regular expression.
	DotAll bool
	// TransformBackslashes reads \n, \t, \xHH and friends in the pattern and
	// the replacement.
	TransformBackslashes bool
	// Wildcard reads * as any text and ? as one character.
	Wildcard bool
}

// Match is the byte range [Start, End) of one match, a text.Span: the matches
// of a search are what a code editor paints marks at.
type Match = text.Span

// Edit is a replacement of the bytes [Start, End) of a text by Text.
type Edit struct {
	Start, End int
	Text       string
}

// Query is a compiled pattern. It is immutable and safe for concurrent use.
type Query struct {
	pattern string
	options Options
	// re is the expression the matches come from: the compiled regular
	// expression, the quoted pattern when case is ignored, or the wildcard
	// translation. It is nil for a plain case-sensitive search.
	re *regexp.Regexp
	// literal is the plain pattern after a backslash transformation.
	literal string
	// regexpTemplate says whether replacements use the regular expression
	// template syntax ($1, \1 and friends).
	regexpTemplate bool
}

// Compile prepares pattern for searching. An empty pattern is valid and has no
// matches; a regular expression that does not parse returns its error.
func Compile(pattern string, options Options) (*Query, error) {
	query := &Query{pattern: pattern, options: options}
	if pattern == "" {
		return query, nil
	}
	if options.Regexp {
		flags := "(?m"
		if !options.CaseSensitive {
			flags += "i"
		}
		if options.DotAll {
			flags += "s"
		}
		re, err := regexp.Compile(flags + ")" + pattern)
		if err != nil {
			return nil, err
		}
		query.re = re
		query.regexpTemplate = true
		return query, nil
	}
	literal := pattern
	if options.TransformBackslashes {
		literal = ExpandBackslashes(literal)
	}
	if options.Wildcard {
		flags := "(?m"
		if !options.CaseSensitive {
			flags += "i"
		}
		re, err := regexp.Compile(flags + ")" + wildcardExpression(literal))
		if err != nil {
			return nil, err
		}
		query.re = re
		return query, nil
	}
	query.literal = literal
	if options.CaseSensitive {
		return query, nil
	}
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(literal))
	if err != nil {
		return nil, err
	}
	query.re = re
	return query, nil
}

// wildcardExpression turns a wildcard pattern into a regular expression: only
// * and ? keep a meaning, every other expression character is quoted.
func wildcardExpression(pattern string) string {
	var out strings.Builder
	for _, r := range pattern {
		switch r {
		case '*':
			out.WriteString(".*")
		case '?':
			out.WriteString(".")
		default:
			out.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	return out.String()
}

// Pattern is the text the query was compiled from.
func (query *Query) Pattern() string { return query.pattern }

// Options is how the query reads its pattern.
func (query *Query) Options() Options { return query.options }

// Empty reports whether the query has nothing to look for.
func (query *Query) Empty() bool { return query.pattern == "" }

// Matches appends to dst the matches of the query in value, in order and without
// overlap, at most limit of them (DefaultLimit when limit is zero or less), and
// reports whether there were more.
func (query *Query) Matches(dst []Match, value string, limit int) (matches []Match, truncated bool) {
	return query.MatchesInRange(dst, value, Match{Start: 0, End: len(value)}, limit)
}

// MatchesInRange is Matches limited to the matches that lie wholly inside
// scope, as the search of Selection only walks only the selection.
func (query *Query) MatchesInRange(dst []Match, value string, scope Match, limit int) (matches []Match, truncated bool) {
	if query.Empty() {
		return dst, false
	}
	if scope.Start < 0 {
		scope.Start = 0
	}
	if scope.End > len(value) {
		scope.End = len(value)
	}
	if scope.Start >= scope.End {
		return dst, false
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	if query.options.Regexp || query.options.Wildcard {
		found := query.re.FindAllStringIndex(value, -1)
		for _, span := range found {
			if span[0] < scope.Start || span[1] > scope.End {
				continue
			}
			if len(dst) >= limit {
				return dst, true
			}
			dst = append(dst, Match{Start: span[0], End: span[1]})
		}
		return dst, false
	}
	wordStart := query.options.WordStart
	wholeWord := query.options.WholeWord
	for from := scope.Start; from <= scope.End; {
		start, end, ok := query.literalMatch(value, from)
		if !ok || end > scope.End {
			break
		}
		accepted := true
		if wordStart && !wordStartAt(value, start) {
			accepted = false
		}
		if accepted && wholeWord && !wholeWordAt(value, start, end) {
			accepted = false
		}
		if !accepted {
			from = start + runeLength(value, start) // a longer match may start inside this one
			continue
		}
		if len(dst) >= limit {
			return dst, true
		}
		dst = append(dst, Match{Start: start, End: end})
		from = end
	}
	return dst, false
}

func runeLength(value string, at int) int {
	if at >= len(value) {
		return 1
	}
	_, size := utf8.DecodeRuneInString(value[at:])
	return size
}

// literalMatch finds the first plain match at or after from.
func (query *Query) literalMatch(value string, from int) (start, end int, ok bool) {
	if query.re == nil {
		index := strings.Index(value[from:], query.literal)
		if index < 0 {
			return 0, 0, false
		}
		return from + index, from + index + len(query.literal), true
	}
	found := query.re.FindStringIndex(value[from:])
	if found == nil {
		return 0, 0, false
	}
	return from + found[0], from + found[1], true
}

// wordStartAt reports whether start begins a word: its first character is a
// word character and the one before it is not.
func wordStartAt(value string, start int) bool {
	if start >= len(value) {
		return false
	}
	first, _ := utf8.DecodeRuneInString(value[start:])
	if !isWordRune(first) {
		return false
	}
	if start == 0 {
		return true
	}
	previous, _ := utf8.DecodeLastRuneInString(value[:start])
	return !isWordRune(previous)
}

// IsWholeWord distinguishes a selected word from a phrase or partial word.
func IsWholeWord(value string, start, end int) bool {
	if start < 0 || start >= end || end > len(value) || !wholeWordAt(value, start, end) {
		return false
	}
	for _, r := range value[start:end] {
		if !isWordRune(r) {
			return false
		}
	}
	return true
}

// wholeWordAt reports whether [start, end) of value stands as a word of its own.
func wholeWordAt(value string, start, end int) bool {
	if start == end {
		return true
	}
	first, _ := utf8.DecodeRuneInString(value[start:end])
	last, _ := utf8.DecodeLastRuneInString(value[start:end])
	if start > 0 && isWordRune(first) {
		if previous, _ := utf8.DecodeLastRuneInString(value[:start]); isWordRune(previous) {
			return false
		}
	}
	if end < len(value) && isWordRune(last) {
		if next, _ := utf8.DecodeRuneInString(value[end:]); isWordRune(next) {
			return false
		}
	}
	return true
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// Replacement is the text that replaces match when the query is applied with
// template. A regular expression reads groups as $1, ${name} and \1, $& for
// the whole match, $$ for a dollar and the backslash escapes of the dialog;
// plain text and wildcards use the template as it is, with backslashes
// transformed when that option is on.
func (query *Query) Replacement(value string, match Match, template string) string {
	if query.options.Regexp {
		if query.options.TransformBackslashes {
			template = ExpandBackslashes(template)
		}
		if query.re == nil {
			return template
		}
		submatch := query.findSubmatch(value, match)
		if submatch == nil {
			return template
		}
		return query.expandTemplate(template, value, submatch)
	}
	if query.options.TransformBackslashes {
		return ExpandBackslashes(template)
	}
	return template
}

// findSubmatch returns the submatch byte offsets of match in value.
func (query *Query) findSubmatch(value string, match Match) []int {
	for _, submatch := range query.re.FindAllStringSubmatchIndex(value, -1) {
		if submatch[0] == match.Start && submatch[1] == match.End {
			return submatch
		}
	}
	return nil
}

// each calls visit with the bytes [start, end) of every match, in order, and
// the text that replaces it, and returns how many there were.
func (query *Query) each(value, template string, scope Match, visit func(start, end int, replacement string)) int {
	if query.Empty() {
		return 0
	}
	count := 0
	if query.options.Regexp {
		processed := template
		if query.options.TransformBackslashes {
			processed = ExpandBackslashes(template)
		}
		for _, submatch := range query.re.FindAllStringSubmatchIndex(value, -1) {
			start, end := submatch[0], submatch[1]
			if start < scope.Start || end > scope.End {
				continue
			}
			replacement := query.expandTemplate(processed, value, submatch)
			visit(start, end, replacement)
			count++
		}
		return count
	}
	if query.options.Wildcard {
		if query.options.TransformBackslashes {
			template = ExpandBackslashes(template)
		}
		for _, span := range query.re.FindAllStringIndex(value, -1) {
			start, end := span[0], span[1]
			if start < scope.Start || end > scope.End {
				continue
			}
			visit(start, end, template)
			count++
		}
		return count
	}
	if query.options.TransformBackslashes {
		template = ExpandBackslashes(template)
	}
	matches, _ := query.Matches(nil, value, len(value)+1)
	for _, match := range matches {
		if match.Start < scope.Start || match.End > scope.End {
			continue
		}
		visit(match.Start, match.End, template)
		count++
	}
	return count
}

// ReplaceAll returns value with every match of the query replaced by template
// (see Replacement), and the number of replacements. It is one pass: a
// replacement is never searched again.
func (query *Query) ReplaceAll(value, template string) (string, int) {
	edit, count := query.ReplaceAllEdit(value, template)
	if count == 0 {
		return value, 0
	}
	return value[:edit.Start] + edit.Text + value[edit.End:], count
}

// ReplaceAllEdit is ReplaceAll as the one edit that makes it: from the start
// of the first match to the end of the last, which an editor applies as a
// single undo unit without rewriting the text around it.
func (query *Query) ReplaceAllEdit(value, template string) (Edit, int) {
	return query.ReplaceAllInRangeEdit(value, template, Match{Start: 0, End: len(value)})
}

// ReplaceAllInRangeEdit is ReplaceAllEdit limited to the matches that lie
// wholly inside scope.
func (query *Query) ReplaceAllInRangeEdit(value, template string, scope Match) (Edit, int) {
	if scope.Start < 0 {
		scope.Start = 0
	}
	if scope.End > len(value) {
		scope.End = len(value)
	}
	var out strings.Builder
	edit := Edit{Start: -1}
	count := 0
	query.each(value, template, scope, func(start, end int, replacement string) {
		count++
		if edit.Start < 0 {
			edit.Start = start
		} else {
			out.WriteString(value[edit.End:start])
		}
		out.WriteString(replacement)
		edit.End = end
	})
	if count == 0 {
		return Edit{}, 0
	}
	edit.Text = out.String()
	return edit, count
}

// Next is the index of the first match that starts at or after offset, wrapping
// to the first match when there is none, and -1 when there are no matches.
func Next(matches []Match, offset int) int {
	low, high := 0, len(matches)
	for low < high {
		middle := (low + high) / 2
		if matches[middle].Start < offset {
			low = middle + 1
		} else {
			high = middle
		}
	}
	if low == len(matches) {
		return 0
	}
	return low
}

// Previous is the index of the last match that starts before offset, wrapping to
// the last match when there is none, and -1 when there are no matches.
func Previous(matches []Match, offset int) int {
	index := Next(matches, offset)
	if index <= 0 {
		return len(matches) - 1
	}
	return index - 1
}

// Index is the index of the match that is exactly the range [start, end), or -1.
func Index(matches []Match, start, end int) int {
	low, high := 0, len(matches)
	for low < high {
		middle := (low + high) / 2
		if matches[middle].Start < start {
			low = middle + 1
		} else {
			high = middle
		}
	}
	if low < len(matches) && matches[low].Start == start && matches[low].End == end {
		return low
	}
	return -1
}

// ExpandBackslashes turns the escape sequences of the Transform backslashes
// option into the characters they name. An escape it does not know stays as it
// was written.
func ExpandBackslashes(value string) string {
	var out strings.Builder
	out.Grow(len(value))
	for i := 0; i < len(value); {
		r, size := utf8.DecodeRuneInString(value[i:])
		if r != '\\' || i+1 >= len(value) {
			out.WriteRune(r)
			i += size
			continue
		}
		next := value[i+1]
		switch next {
		case '\\':
			out.WriteByte('\\')
			i += 2
		case 'a':
			out.WriteByte('\a')
			i += 2
		case 'b':
			out.WriteByte('\b')
			i += 2
		case 'e':
			out.WriteByte(0x1b)
			i += 2
		case 'f':
			out.WriteByte('\f')
			i += 2
		case 'n':
			out.WriteByte('\n')
			i += 2
		case 'r':
			out.WriteByte('\r')
			i += 2
		case 't':
			out.WriteByte('\t')
			i += 2
		case 'v':
			out.WriteByte('\v')
			i += 2
		case 'x':
			if v, ok := parseHex(value[i+2:], 2); ok {
				out.WriteRune(rune(v))
				i += 4
			} else {
				out.WriteString(`\x`)
				i += 2
			}
		case 'u':
			if v, ok := parseHex(value[i+2:], 4); ok {
				advance := 6
				if utf16.IsSurrogate(rune(v)) && strings.HasPrefix(value[i+advance:], `\u`) {
					if low, ok := parseHex(value[i+advance+2:], 4); ok {
						if decoded := utf16.DecodeRune(rune(v), rune(low)); decoded != utf8.RuneError {
							out.WriteRune(decoded)
							i += advance + 6
							continue
						}
					}
				}
				out.WriteRune(rune(v))
				i += advance
			} else {
				out.WriteString(`\u`)
				i += 2
			}
		default:
			out.WriteByte('\\')
			i++
		}
	}
	return out.String()
}

func parseHex(value string, digits int) (int, bool) {
	if len(value) < digits {
		return 0, false
	}
	result := 0
	for i := 0; i < digits; i++ {
		digit := hexDigit(value[i])
		if digit < 0 {
			return 0, false
		}
		result = result<<4 | digit
	}
	return result, true
}

func hexDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// expandTemplate expands a regular expression replacement template for one
// match.
func (query *Query) expandTemplate(template, value string, submatch []int) string {
	var out strings.Builder
	group := func(index int) {
		if index >= 0 && 2*index+1 < len(submatch) {
			start, end := submatch[2*index], submatch[2*index+1]
			if start >= 0 && end >= start {
				out.WriteString(value[start:end])
			}
		}
	}
	for i := 0; i < len(template); {
		c := template[i]
		if c == '\\' && i+1 < len(template) {
			next := template[i+1]
			switch {
			case next >= '0' && next <= '9':
				group(int(next - '0'))
				i += 2
				continue
			case next == '\\':
				out.WriteByte('\\')
				i += 2
				continue
			case next == 'a':
				out.WriteByte('\a')
				i += 2
				continue
			case next == 'b':
				out.WriteByte('\b')
				i += 2
				continue
			case next == 'e':
				out.WriteByte(0x1b)
				i += 2
				continue
			case next == 'f':
				out.WriteByte('\f')
				i += 2
				continue
			case next == 'n':
				out.WriteByte('\n')
				i += 2
				continue
			case next == 'r':
				out.WriteByte('\r')
				i += 2
				continue
			case next == 't':
				out.WriteByte('\t')
				i += 2
				continue
			case next == 'v':
				out.WriteByte('\v')
				i += 2
				continue
			case next == 'x':
				if v, ok := parseHex(template[i+2:], 2); ok {
					out.WriteRune(rune(v))
					i += 4
					continue
				}
			case next == 'u':
				if v, ok := parseHex(template[i+2:], 4); ok {
					out.WriteRune(rune(v))
					i += 6
					continue
				}
			}
			out.WriteByte('\\')
			i++
			continue
		}
		if c != '$' || i+1 >= len(template) {
			r, size := utf8.DecodeRuneInString(template[i:])
			out.WriteRune(r)
			i += size
			continue
		}
		next := template[i+1]
		switch {
		case next == '$':
			out.WriteByte('$')
			i += 2
		case next == '&':
			group(0)
			i += 2
		case next == '{':
			end := strings.IndexByte(template[i+2:], '}')
			if end < 0 {
				out.WriteByte('$')
				i++
				continue
			}
			name := template[i+2 : i+2+end]
			if index := query.groupNumber(name); index >= 0 {
				group(index)
			}
			i += 2 + end + 1
		case next >= '0' && next <= '9':
			j := i + 1
			for j < len(template) && template[j] >= '0' && template[j] <= '9' {
				j++
			}
			index, ok := parseDecimal(template[i+1 : j])
			if ok {
				group(index)
			}
			i = j
		case next == '_' || next >= 'a' && next <= 'z' || next >= 'A' && next <= 'Z':
			j := i + 1
			for j < len(template) && (template[j] == '_' || template[j] >= 'a' && template[j] <= 'z' || template[j] >= 'A' && template[j] <= 'Z' || template[j] >= '0' && template[j] <= '9') {
				j++
			}
			if index := query.groupNumber(template[i+1 : j]); index >= 0 {
				group(index)
			}
			i = j
		default:
			out.WriteByte('$')
			i++
		}
	}
	return out.String()
}

func (query *Query) groupNumber(name string) int {
	if query.re == nil {
		return -1
	}
	if index, ok := parseDecimal(name); ok {
		if index <= query.re.NumSubexp() {
			return index
		}
		return -1
	}
	return query.re.SubexpIndex(name)
}

func parseDecimal(value string) (int, bool) {
	if value == "" {
		return 0, false
	}
	result := 0
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return 0, false
		}
		result = result*10 + int(value[i]-'0')
		if result > 1000 {
			return 0, false
		}
	}
	return result, true
}

// ShiftSpan moves span across edit: text inserted before it moves it, text
// inserted inside grows it, and text replaced by edit is replaced in span too.
func ShiftSpan(span Match, edit Edit) Match {
	if edit.End < edit.Start {
		edit.Start, edit.End = edit.End, edit.Start
	}
	delta := len(edit.Text) - (edit.End - edit.Start)
	switch {
	case edit.End <= span.Start:
		span.Start += delta
		span.End += delta
	case edit.Start >= span.End:
	case edit.Start == span.Start:
		span.End = edit.Start + len(edit.Text) + max(span.End-edit.End, 0)
	case edit.Start < span.Start && edit.End >= span.End:
		span.Start = edit.Start
		span.End = edit.Start + len(edit.Text)
	case edit.Start < span.Start:
		span.Start = edit.Start + len(edit.Text)
		span.End += delta
	case edit.End >= span.End:
		span.End = edit.Start + len(edit.Text)
	default:
		span.End += delta
	}
	if span.Start < 0 {
		span.Start = 0
	}
	if span.End < span.Start {
		span.End = span.Start
	}
	return span
}
