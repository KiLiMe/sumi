package transform

import (
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lines transforms LF-delimited text. A final LF terminates the last line.
func Lines(s, id, prefix, suffix string) string {
	if s == "" {
		return s
	}
	body, terminated := strings.CutSuffix(s, "\n")
	var out strings.Builder
	wrote := false
	emit := func(line string) {
		if wrote {
			out.WriteByte('\n')
		}
		wrote = true
		out.WriteString(line)
	}
	lines := strings.SplitSeq(body, "\n")
	switch id {
	case "sortAsc", "sortDesc", "sortNatural", "sortIgnoreCase", "sortShuffle":
		rows := strings.Split(body, "\n")
		switch id {
		case "sortAsc":
			slices.Sort(rows)
		case "sortDesc":
			slices.Sort(rows)
			slices.Reverse(rows)
		case "sortNatural":
			slices.SortStableFunc(rows, naturalCompare)
		case "sortIgnoreCase":
			slices.SortStableFunc(rows, compareLower)
		case "sortShuffle":
			rand.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
		}
		out.Grow(len(s))
		for _, line := range rows {
			emit(line)
		}
	case "uniqueLines", "removeRepeated", "removeUnique":
		seen := make(map[string]bool)
		if id == "uniqueLines" {
			for line := range lines {
				if !seen[line] {
					seen[line] = true
					emit(line)
				}
			}
		} else {
			for line := range lines {
				_, found := seen[line]
				seen[line] = found
			}
			for line := range strings.SplitSeq(body, "\n") {
				if seen[line] == (id == "removeUnique") {
					emit(line)
				}
			}
		}
	case "removeBlank", "mergeBlank":
		previousBlank := false
		for line := range lines {
			blank := strings.TrimSpace(line) == ""
			if !blank || (id == "mergeBlank" && !previousBlank) {
				emit(line)
			}
			previousBlank = blank
		}
	case "trimLeading":
		for line := range lines {
			emit(strings.TrimLeftFunc(line, unicode.IsSpace))
		}
	case "trimTrailing":
		for line := range lines {
			emit(strings.TrimRightFunc(line, unicode.IsSpace))
		}
	case "modifyLines":
		for line := range lines {
			emit(prefix)
			out.WriteString(line)
			out.WriteString(suffix)
		}
	case "compressSpaces":
		for line := range lines {
			emit("")
			space := false
			for _, r := range line {
				if unicode.IsSpace(r) {
					if !space {
						out.WriteByte(' ')
					}
					space = true
				} else {
					out.WriteRune(r)
					space = false
				}
			}
		}
	case "joinLines":
		out.Grow(len(s))
		for line := range lines {
			if wrote {
				out.WriteByte(' ')
			}
			out.WriteString(line)
			wrote = true
		}
	case "splitLines":
		for word := range strings.FieldsSeq(body) {
			emit(word)
		}
	default:
		return s
	}
	if wrote && terminated {
		out.WriteByte('\n')
	}
	return out.String()
}

func compareLower(a, b string) int {
	for a != "" && b != "" {
		x, i := utf8.DecodeRuneInString(a)
		y, j := utf8.DecodeRuneInString(b)
		if d := unicode.ToLower(x) - unicode.ToLower(y); d != 0 {
			return int(d)
		}
		a, b = a[i:], b[j:]
	}
	return len(a) - len(b)
}

// Decimal digit ranges consist of consecutive blocks of ten, starting at zero.
func decimal(r rune) int {
	if r < utf8.RuneSelf {
		if r >= '0' && r <= '9' {
			return int(r - '0')
		}
		return -1
	}
	if !unicode.IsDigit(r) {
		return -1
	}
	if r <= 0xffff {
		for _, span := range unicode.Digit.R16 {
			if r <= rune(span.Hi) {
				return int(r-rune(span.Lo)) % 10
			}
		}
	} else {
		for _, span := range unicode.Digit.R32 {
			if r <= rune(span.Hi) {
				return int(r-rune(span.Lo)) % 10
			}
		}
	}
	return -1
}

// Compare significant lengths before digit values to avoid integer overflow.
func number(s string) (significant, rest string, size int) {
	start := 0
	end := 0
	for _, r := range s {
		d := decimal(r)
		if d < 0 {
			break
		}
		end += utf8.RuneLen(r)
		if size == 0 && d == 0 {
			start = end
		} else {
			size++
		}
	}
	return s[start:end], s[end:], size
}

func naturalCompare(a, b string) int {
	for a != "" && b != "" {
		x, i := utf8.DecodeRuneInString(a)
		y, j := utf8.DecodeRuneInString(b)
		dx, dy := decimal(x), decimal(y)
		if dx >= 0 && dy >= 0 {
			u, ar, m := number(a)
			v, br, n := number(b)
			if m != n {
				return m - n
			}
			for u != "" {
				p, k := utf8.DecodeRuneInString(u)
				q, l := utf8.DecodeRuneInString(v)
				if d := decimal(p) - decimal(q); d != 0 {
					return d
				}
				u, v = u[k:], v[l:]
			}
			a, b = ar, br
			continue
		}
		// All digit scripts must sort at the same position relative to letters.
		if dx >= 0 {
			x = '0'
		}
		if dy >= 0 {
			y = '0'
		}
		if x != y {
			return int(x - y)
		}
		a, b = a[i:], b[j:]
	}
	return len(a) - len(b)
}
