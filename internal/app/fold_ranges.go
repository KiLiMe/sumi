package app

import (
	"strings"

	"github.com/vivaui/viva/components"
)

// Keep only nested or disjoint ranges. A closing brace belongs to its
// opening line even when the indentation would end the block earlier.
func foldRangesForLanguage(value, language string) []components.CodeEditorFoldRange {
	if strings.EqualFold(language, "INI") || strings.EqualFold(language, "properties") {
		return iniFoldRanges(value)
	}
	return foldRanges(value)
}

func iniFoldRanges(value string) []components.CodeEditorFoldRange {
	lines := strings.Split(value, "\n")
	headers := make([]int, 0)
	for line, raw := range lines {
		body := strings.TrimSpace(raw)
		if strings.HasPrefix(body, "[") && strings.HasSuffix(body, "]") && len(body) >= 3 {
			headers = append(headers, line)
		}
	}
	lastLine := len(lines) - 1
	for lastLine > 0 && strings.TrimSpace(lines[lastLine]) == "" {
		lastLine--
	}
	ranges := make([]components.CodeEditorFoldRange, 0, len(headers))
	for i, header := range headers {
		end := lastLine
		if i+1 < len(headers) {
			end = headers[i+1] - 1
		}
		if end > header {
			ranges = append(ranges, components.CodeEditorFoldRange{Header: header, LastLine: end})
		}
	}
	return ranges
}

func foldRanges(value string) []components.CodeEditorFoldRange {
	type level struct{ line, indent int }
	var levels []level
	var braces braceScanner
	var ends []int
	previous, depth := -1, 0
	for raw := range strings.SplitSeq(value, "\n") {
		line := len(ends)
		ends = append(ends, 0)
		body := strings.TrimLeft(raw, " \t\r")
		if body == "" {
			continue
		}
		indent := len(raw) - len(body)
		for len(levels) > 0 && levels[len(levels)-1].indent >= indent {
			h := levels[len(levels)-1].line
			levels = levels[:len(levels)-1]
			if ends[h] == 0 {
				ends[h] = previous
			}
		}
		if previous >= 0 && indent > depth {
			levels = append(levels, level{previous, depth})
		}
		previous, depth = line, indent
		braces.scan(body, line, ends)
	}
	for _, l := range levels {
		if ends[l.line] == 0 {
			ends[l.line] = previous
		}
	}
	var ranges []components.CodeEditorFoldRange
	var parents []int
	for line, end := range ends {
		if end <= line {
			continue
		}
		for len(parents) > 0 && parents[len(parents)-1] <= line {
			parents = parents[:len(parents)-1]
		}
		if len(parents) > 0 && end > parents[len(parents)-1] {
			continue
		}
		// Viva validates each SetCollapsed by scanning all ranges. Bound the
		// quadratic cost of fold-all on generated, densely nested input.
		if len(ranges) == 8192 {
			return nil
		}
		ranges = append(ranges, components.CodeEditorFoldRange{Header: line, LastLine: end})
		parents = append(parents, end)
	}
	return ranges
}

type braceScanner struct {
	stack        []int
	quote        byte
	blockComment bool
}

func (b *braceScanner) scan(body string, line int, ends []int) {
	for i := 0; i < len(body); i++ {
		c := body[i]
		if b.blockComment {
			if strings.HasPrefix(body[i:], "*/") {
				b.blockComment = false
				i++
			}
			continue
		}
		if b.quote != 0 {
			if c == b.quote {
				b.quote = 0
			} else if c == '\\' && b.quote != '`' {
				i++
			}
			continue
		}
		switch c {
		case '#':
			return
		case '/':
			if strings.HasPrefix(body[i:], "//") {
				return
			} else if strings.HasPrefix(body[i:], "/*") {
				b.blockComment = true
				i++
			}
		case '\'', '"', '`':
			b.quote = c
		case '{':
			b.stack = append(b.stack, line)
		case '}':
			if n := len(b.stack); n > 0 {
				h := b.stack[n-1]
				b.stack = b.stack[:n-1]
				if h < line {
					ends[h] = line
				}
			}
		}
	}
	if b.quote != '`' {
		b.quote = 0
	}
}
