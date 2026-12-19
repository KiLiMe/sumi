// Package transform provides text operations on LF-normalized documents.
package transform

import (
	"strings"
	"unicode"

	"github.com/vivaui/viva/text"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func ChangeCase(s, id string) string {
	switch id {
	case "upperCase":
		return cases.Upper(language.Und).String(s)
	case "lowerCase":
		return cases.Lower(language.Und).String(s)
	case "titleCase":
		return cases.Title(language.Und).String(s)
	case "invertCase":
		return strings.Map(func(r rune) rune {
			if unicode.IsLower(r) {
				return unicode.ToUpper(r)
			}
			return unicode.ToLower(r)
		}, s)
	case "sentenceCase":
		first := true
		return strings.Map(func(r rune) rune {
			switch {
			case strings.ContainsRune(".!?。！？\n", r):
				first = true
			case unicode.IsLetter(r):
				if first {
					first = false
					return unicode.ToUpper(r)
				}
				return unicode.ToLower(r)
			}
			return r
		}, s)
	}
	return s
}

// Tabs starts at the visual column after prefix, which may contain wide glyphs.
func Tabs(s, prefix string, width int, expand bool) string {
	if width < 1 {
		return s
	}
	col := 0
	for _, r := range prefix {
		if r == '\t' {
			col += width - col%width
		} else {
			col += text.CellWidth(r)
		}
	}
	var out strings.Builder
	spaces := strings.Repeat(" ", width)
	pending := 0
	for _, r := range s {
		if !expand && r == ' ' {
			pending++
			col++
			if col%width == 0 {
				if pending > 1 {
					out.WriteByte('\t')
				} else {
					out.WriteByte(' ')
				}
				pending = 0
			}
			continue
		}
		out.WriteString(spaces[:pending])
		pending = 0
		switch r {
		case '\n':
			col = 0
		case '\t':
			n := width - col%width
			col += n
			if expand {
				out.WriteString(spaces[:n])
				continue
			}
		default:
			col += text.CellWidth(r)
		}
		out.WriteRune(r)
	}
	out.WriteString(spaces[:pending])
	return out.String()
}
