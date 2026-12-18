package languages

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Highlight classifies one line of the scheme named name: the spans are byte
// ranges of line, in order, and what is left out is plain text.
func Highlight(name, line string) []Span {
	l := Named(name)
	if l == nil || line == "" {
		return nil
	}
	switch l.shape {
	case shapeINI:
		return highlightINI(line)
	case shapeJSON:
		return highlightJSON(line)
	case shapeTOML:
		return highlightTOMLLine(line)
	case shapeYAML:
		return highlightYAML(line)
	case shapeMarkdown:
		return highlightMarkdown(line)
	case shapeCSS:
		return highlightCSS(l, line)
	case shapeMarkup:
		return highlightMarkup(line)
	case shapeDiff:
		return highlightDiff(line)
	case shapeShell:
		return highlightShell(l, line)
	case shapePython:
		return highlightPython(l, line)
	}
	return highlightGeneric(l, line, false)
}

// spanList collects spans in order, merging neighbours of one kind so the
// drawing side gets the fewest runs.
type spanList struct {
	out []Span
}

func (s *spanList) add(start, end int, k Kind) {
	if end <= start || k == Plain {
		return
	}
	if n := len(s.out); n > 0 && s.out[n-1].End == start && s.out[n-1].Kind == k {
		s.out[n-1].End = end
		return
	}
	s.out = append(s.out, Span{Start: start, End: end, Kind: k})
}

func (s *spanList) spans() []Span { return s.out }

// wordSet is a language's words by kind, made once per lookup.
func classify(l *Language, word string, next byte) Kind {
	if word == "" {
		return Plain
	}
	if slicesContains(l.keywords, word) {
		return Keyword
	}
	if slicesContains(l.constants, word) {
		return Constant
	}
	if slicesContains(l.types, word) {
		return Type
	}
	if slicesContains(l.functions, word) {
		return Function
	}
	// A word directly before an open parenthesis reads as a call.
	if next == '(' {
		return Function
	}
	// Capitalized words in languages that name types that way.
	if word[0] >= 'A' && word[0] <= 'Z' && (l.shape == shapeGeneric && l.Name != "Go" || l.Name == "Go") {
		return Plain
	}
	return Plain
}

func slicesContains(list []string, word string) bool {
	for _, w := range list {
		if w == word {
			return true
		}
	}
	return false
}

func isWordStart(b byte) bool {
	return b == '_' || b == '$' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func isWordPart(b byte) bool {
	return isWordStart(b) || b >= '0' && b <= '9'
}

// highlightGeneric colors comments, strings, numbers, words and operators of
// one line. allowDash lets identifiers hold a dash, as shell commands do.
func highlightGeneric(l *Language, line string, allowDash bool) []Span {
	var out spanList
	for i := 0; i < len(line); {
		if l.LineComment != "" && strings.HasPrefix(line[i:], l.LineComment) {
			out.add(i, len(line), Comment)
			break
		}
		if l.BlockComment[0] != "" && strings.HasPrefix(line[i:], l.BlockComment[0]) {
			end := len(line)
			if at := strings.Index(line[i+len(l.BlockComment[0]):], l.BlockComment[1]); at >= 0 {
				end = i + len(l.BlockComment[0]) + at + len(l.BlockComment[1])
			}
			out.add(i, end, Comment)
			i = end
			continue
		}
		b := line[i]
		if b == '"' || b == '\'' || b == '`' {
			end := stringEnd(line, i, b, b == '`')
			out.add(i, end, String)
			i = end
			continue
		}
		if b >= '0' && b <= '9' {
			end := numberEnd(line, i)
			out.add(i, end, Number)
			i = end
			continue
		}
		if isWordStart(b) {
			j := i + 1
			for j < len(line) && (isWordPart(line[j]) || allowDash && line[j] == '-') {
				j++
			}
			next := byte(0)
			if j < len(line) {
				next = line[j]
			}
			if k := classify(l, line[i:j], next); k != Plain {
				out.add(i, j, k)
			}
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(line[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		_ = r
		i += size
	}
	return out.spans()
}

func stringEnd(line string, start int, quote byte, raw bool) int {
	j := start + 1
	for j < len(line) {
		if !raw && line[j] == '\\' && j+1 < len(line) {
			j += 2
			continue
		}
		if line[j] == quote {
			return j + 1
		}
		j++
	}
	return len(line)
}

func numberEnd(line string, start int) int {
	j := start
	for j < len(line) {
		c := line[j]
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' || c == 'x' || c == 'X' || c == '.' || c == '_' {
			j++
			continue
		}
		if (c == '+' || c == '-') && j > start && (line[j-1] == 'e' || line[j-1] == 'E') {
			j++
			continue
		}
		break
	}
	return j
}

func highlightJSON(line string) []Span {
	var out spanList
	for i := 0; i < len(line); {
		b := line[i]
		if b == '/' && i+1 < len(line) && (line[i+1] == '/' || line[i+1] == '*') {
			if line[i+1] == '/' {
				out.add(i, len(line), Comment)
				break
			}
			end := len(line)
			if at := strings.Index(line[i+2:], "*/"); at >= 0 {
				end = i + 2 + at + 2
			}
			out.add(i, end, Comment)
			i = end
			continue
		}
		if b == '"' || b == '\'' {
			end := stringEnd(line, i, b, false)
			kind := Kind(String)
			j := end
			for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
				j++
			}
			if j < len(line) && line[j] == ':' {
				kind = Property
			}
			out.add(i, end, kind)
			i = end
			continue
		}
		if b >= '0' && b <= '9' || b == '-' && i+1 < len(line) && line[i+1] >= '0' && line[i+1] <= '9' {
			end := i + 1
			for end < len(line) && (line[end] >= '0' && line[end] <= '9' || line[end] == '.' || line[end] == 'e' || line[end] == 'E' || line[end] == '+' || line[end] == '-') {
				end++
			}
			out.add(i, end, Number)
			i = end
			continue
		}
		if isWordStart(b) {
			j := i + 1
			for j < len(line) && isWordPart(line[j]) {
				j++
			}
			switch line[i:j] {
			case "true", "false", "null":
				out.add(i, j, Constant)
			}
			i = j
			continue
		}
		i++
	}
	return out.spans()
}

// highlightINI colors one line of INI as notepad4's Scintilla properties
// lexer does: a comment when #, ; or ! starts the line; a section when [
// does; a key up to the first = or :, the assignment, and a value whose #,
// ; or ! after whitespace starts a trailing comment.
func highlightINI(line string) []Span {
	var out spanList
	start := 0
	for start < len(line) && (line[start] == ' ' || line[start] == '\t') {
		start++
	}
	if start == len(line) {
		return nil
	}
	switch line[start] {
	case '#', ';', '!':
		out.add(start, len(line), Comment)
		return out.spans()
	case '[':
		out.add(start, len(line), Type)
		return out.spans()
	case '@':
		out.add(start, start+1, Operator)
		j := start + 1
		for j < len(line) && isWordPart(line[j]) {
			j++
		}
		out.add(start+1, j, Property)
		if j < len(line) && (line[j] == '=' || line[j] == ':') {
			out.add(j, j+1, Operator)
			iniValue(&out, line, j+1)
		}
		return out.spans()
	}
	assign := strings.IndexAny(line[start:], "=:")
	if assign < 0 {
		return nil
	}
	assign += start
	keyEnd := assign
	for keyEnd > start && (line[keyEnd-1] == ' ' || line[keyEnd-1] == '\t') {
		keyEnd--
	}
	out.add(start, keyEnd, Property)
	out.add(assign, assign+1, Operator)
	iniValue(&out, line, assign+1)
	return out.spans()
}

func iniValue(out *spanList, line string, from int) {
	start := from
	for start < len(line) && (line[start] == ' ' || line[start] == '\t') {
		start++
	}
	if start < len(line) && (line[start] == '"' || line[start] == '\'') {
		end := stringEnd(line, start, line[start], false)
		out.add(start, end, String)
		return
	}
	for i := from; i < len(line); i++ {
		if line[i] != '#' && line[i] != ';' && line[i] != '!' {
			continue
		}
		if i > 0 && (line[i-1] == ' ' || line[i-1] == '\t') {
			out.add(i, len(line), Comment)
			return
		}
	}
}

// highlightTOML colors a TOML line: comments, strings, [table] headers, a key
// before = and the booleans.
func highlightTOMLLine(line string) []Span {
	var out spanList
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	if i == len(line) {
		return nil
	}
	if line[i] == '#' {
		out.add(i, len(line), Comment)
		return out.spans()
	}
	if line[i] == '[' {
		out.add(i, len(line), Type)
		return out.spans()
	}
	// Find a = outside strings and before a comment.
	eq := -1
	comment := -1
	for j := i; j < len(line); j++ {
		if line[j] == '"' || line[j] == '\'' {
			j = stringEnd(line, j, line[j], false) - 1
			continue
		}
		if line[j] == '#' {
			comment = j
			break
		}
		if line[j] == '=' && eq < 0 {
			eq = j
		}
	}
	if eq > i {
		keyEnd := eq
		for keyEnd > i && (line[keyEnd-1] == ' ' || line[keyEnd-1] == '\t') {
			keyEnd--
		}
		out.add(i, keyEnd, Property)
		out.add(eq, eq+1, Operator)
		i = eq + 1
	}
	end := len(line)
	if comment >= 0 {
		end = comment
	}
	// The value part: strings, numbers and booleans.
	for k := i; k < end; {
		b := line[k]
		if b == '"' || b == '\'' {
			e := stringEnd(line, k, b, false)
			if e > end {
				e = end
			}
			out.add(k, e, String)
			k = e
			continue
		}
		if b >= '0' && b <= '9' {
			e := numberEnd(line, k)
			if e > end {
				e = end
			}
			out.add(k, e, Number)
			k = e
			continue
		}
		if isWordStart(b) {
			j := k + 1
			for j < end && isWordPart(line[j]) {
				j++
			}
			if w := line[k:j]; w == "true" || w == "false" {
				out.add(k, j, Constant)
			}
			k = j
			continue
		}
		k++
	}
	if comment >= 0 {
		out.add(comment, len(line), Comment)
	}
	return out.spans()
}

func highlightYAML(line string) []Span {
	var out spanList
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	if i == len(line) {
		return nil
	}
	if line[i] == '#' {
		out.add(i, len(line), Comment)
		return out.spans()
	}
	if strings.HasPrefix(line[i:], "---") || strings.HasPrefix(line[i:], "...") {
		out.add(i, i+3, Meta)
		return out.spans()
	}
	// A sequence entry: the dash is a marker and what follows may be a key.
	if line[i] == '-' && (i+1 == len(line) || line[i+1] == ' ' || line[i+1] == '\t') {
		out.add(i, i+1, Operator)
		i++
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
	}
	// A key ends at the first colon outside quotes, followed by space, tab or
	// end of line.
	colon := -1
	for j := i; j < len(line); j++ {
		if line[j] == '"' || line[j] == '\'' {
			j = stringEnd(line, j, line[j], false) - 1
			continue
		}
		if line[j] == '#' && (j == i || line[j-1] == ' ' || line[j-1] == '\t') {
			break
		}
		if line[j] == ':' && (j+1 == len(line) || line[j+1] == ' ' || line[j+1] == '\t') {
			colon = j
			break
		}
	}
	start := i
	if colon > i {
		out.add(i, colon, Property)
		out.add(colon, colon+1, Operator)
		start = colon + 1
	}
	comment := -1
	for k := start; k < len(line); {
		b := line[k]
		if b == '#' && (k == start || line[k-1] == ' ' || line[k-1] == '\t') {
			comment = k
			break
		}
		if b == '"' || b == '\'' {
			e := stringEnd(line, k, b, false)
			out.add(k, e, String)
			k = e
			continue
		}
		if b >= '0' && b <= '9' {
			e := numberEnd(line, k)
			out.add(k, e, Number)
			k = e
			continue
		}
		if isWordStart(b) {
			j := k + 1
			for j < len(line) && (isWordPart(line[j]) || line[j] == '-' || line[j] == '.') {
				j++
			}
			switch line[k:j] {
			case "true", "false", "null", "yes", "no", "on", "off", "True", "False", "Null":
				out.add(k, j, Constant)
			}
			k = j
			continue
		}
		k++
	}
	if comment >= 0 {
		out.add(comment, len(line), Comment)
	}
	return out.spans()
}

func highlightMarkdown(line string) []Span {
	var out spanList
	trimmed := strings.TrimLeft(line, " \t")
	offset := len(line) - len(trimmed)
	if strings.HasPrefix(trimmed, "#") {
		out.add(offset, len(line), Heading)
		return out.spans()
	}
	if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
		out.add(offset, len(line), Meta)
		return out.spans()
	}
	if strings.HasPrefix(trimmed, ">") {
		out.add(offset, len(line), Comment)
		return out.spans()
	}
	// A list marker or a task box.
	if len(trimmed) > 0 && (trimmed[0] == '-' || trimmed[0] == '*' || trimmed[0] == '+') && (len(trimmed) == 1 || trimmed[1] == ' ' || trimmed[1] == '\t') {
		out.add(offset, offset+1, Operator)
	} else {
		j := 0
		for j < len(trimmed) && trimmed[j] >= '0' && trimmed[j] <= '9' {
			j++
		}
		if j > 0 && j < len(trimmed) && (trimmed[j] == '.' || trimmed[j] == ')') {
			out.add(offset, offset+j+1, Operator)
		}
	}
	for i := 0; i < len(line); {
		if line[i] == '`' {
			e := stringEnd(line, i, '`', true)
			out.add(i, e, String)
			i = e
			continue
		}
		if line[i] == '[' {
			if close := strings.IndexByte(line[i+1:], ']'); close >= 0 {
				close += i + 1
				out.add(i+1, close, Property)
				i = close + 1
				continue
			}
		}
		if line[i] == '*' || line[i] == '_' {
			mark := line[i]
			run := 1
			for i+run < len(line) && line[i+run] == mark {
				run++
			}
			if run <= 3 {
				closing := strings.Index(line[i+run:], strings.Repeat(string(mark), run))
				if closing >= 0 && closing > 0 {
					end := i + run + closing
					out.add(i, end+run, Heading)
					i = end + run
					continue
				}
			}
		}
		i++
	}
	return out.spans()
}

func highlightCSS(l *Language, line string) []Span {
	var out spanList
	for i := 0; i < len(line); {
		if strings.HasPrefix(line[i:], "/*") {
			end := len(line)
			if at := strings.Index(line[i+2:], "*/"); at >= 0 {
				end = i + 2 + at + 2
			}
			out.add(i, end, Comment)
			i = end
			continue
		}
		b := line[i]
		if b == '"' || b == '\'' {
			e := stringEnd(line, i, b, false)
			out.add(i, e, String)
			i = e
			continue
		}
		if b == '#' {
			j := i + 1
			for j < len(line) && (line[j] >= '0' && line[j] <= '9' || line[j] >= 'a' && line[j] <= 'f' || line[j] >= 'A' && line[j] <= 'F') {
				j++
			}
			if j > i+1 {
				out.add(i, j, Constant)
				i = j
				continue
			}
		}
		if b >= '0' && b <= '9' {
			e := numberEnd(line, i)
			out.add(i, e, Number)
			i = e
			continue
		}
		if isWordStart(b) || b == '-' {
			j := i + 1
			for j < len(line) && (isWordPart(line[j]) || line[j] == '-') {
				j++
			}
			k := j
			for k < len(line) && (line[k] == ' ' || line[k] == '\t') {
				k++
			}
			word := line[i:j]
			if k < len(line) && line[k] == ':' {
				if strings.HasPrefix(strings.TrimSpace(line), "@") {
					out.add(i, j, Keyword)
				} else {
					out.add(i, j, Property)
				}
			} else if word == "important" {
				out.add(i, j, Constant)
			}
			i = j
			continue
		}
		i++
	}
	return out.spans()
}

func highlightMarkup(line string) []Span {
	var out spanList
	for i := 0; i < len(line); {
		if strings.HasPrefix(line[i:], "<!--") {
			end := len(line)
			if at := strings.Index(line[i+4:], "-->"); at >= 0 {
				end = i + 4 + at + 3
			}
			out.add(i, end, Comment)
			i = end
			continue
		}
		if line[i] == '<' {
			if end := strings.IndexByte(line[i:], '>'); end >= 0 {
				end += i + 1
				// The tag name, then the attributes before their =.
				j := i + 1
				for j < end && (line[j] == '/' || line[j] == '!' || line[j] == '?') {
					j++
				}
				nameStart := j
				for j < end && (isWordPart(line[j]) || line[j] == '-' || line[j] == ':') {
					j++
				}
				if j > nameStart {
					out.add(nameStart, j, Keyword)
				}
				for j < end {
					if line[j] == '"' || line[j] == '\'' {
						e := stringEnd(line, j, line[j], false)
						if e > end {
							e = end
						}
						out.add(j, e, String)
						j = e
						continue
					}
					if isWordStart(line[j]) {
						k := j + 1
						for k < end && (isWordPart(line[k]) || line[k] == '-' || line[k] == ':') {
							k++
						}
						p := k
						for p < end && (line[p] == ' ' || line[p] == '\t') {
							p++
						}
						if p < end && line[p] == '=' {
							out.add(j, k, Property)
						}
						j = k
						continue
					}
					j++
				}
				i = end
				continue
			}
		}
		i++
	}
	return out.spans()
}

func highlightDiff(line string) []Span {
	switch {
	case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"), strings.HasPrefix(line, "@@"), strings.HasPrefix(line, "diff "), strings.HasPrefix(line, "index "):
		return []Span{{Start: 0, End: len(line), Kind: Meta}}
	case strings.HasPrefix(line, "+"):
		return []Span{{Start: 0, End: len(line), Kind: Add}}
	case strings.HasPrefix(line, "-"):
		return []Span{{Start: 0, End: len(line), Kind: Remove}}
	}
	return nil
}

func highlightShell(l *Language, line string) []Span {
	return highlightGeneric(l, line, true)
}

// highlightPython colors a Python line: # comments, strings including the
// triple-quoted ones of this line, numbers, and words.
func highlightPython(l *Language, line string) []Span {
	var out spanList
	for i := 0; i < len(line); {
		b := line[i]
		if b == '#' {
			out.add(i, len(line), Comment)
			break
		}
		if b == '"' || b == '\'' {
			quote := b
			delim := 1
			if i+2 < len(line) && line[i+1] == quote && line[i+2] == quote {
				delim = 3
			}
			e := stringEndN(line, i, quote, delim)
			out.add(i, e, String)
			i = e
			continue
		}
		if b >= '0' && b <= '9' {
			e := numberEnd(line, i)
			out.add(i, e, Number)
			i = e
			continue
		}
		if isWordStart(b) {
			j := i + 1
			for j < len(line) && isWordPart(line[j]) {
				j++
			}
			if k := classify(l, line[i:j], 0); k != Plain {
				out.add(i, j, k)
			}
			i = j
			continue
		}
		i++
	}
	return out.spans()
}

func stringEndN(line string, start int, quote byte, delim int) int {
	j := start + delim
	for j < len(line) {
		if line[j] == '\\' && j+1 < len(line) {
			j += 2
			continue
		}
		if line[j] == quote {
			if delim == 3 {
				if j+2 < len(line) && line[j+1] == quote && line[j+2] == quote {
					return j + 3
				}
			} else {
				return j + 1
			}
		}
		j++
	}
	return len(line)
}

var _ = unicode.IsLetter
