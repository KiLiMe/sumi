package languages

import "strings"

// IsINI reports whether name selects the INI-like syntax rules.
func IsINI(name string) bool {
	return strings.EqualFold(name, "INI") || strings.EqualFold(name, "properties")
}

// INISection describes one INI section header in value. Offsets are byte
// offsets, so they can be passed to the editor's text decoration APIs.
type INISection struct {
	Line       int
	Start, End int
}

// INISectionHeader reports whether line is a section header and returns its
// byte offset after leading spaces and tabs.
func INISectionHeader(line string) (int, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "[") || !strings.HasSuffix(trimmed, "]") || len(trimmed) < 3 {
		return 0, false
	}
	return len(line) - len(strings.TrimLeft(line, " \t")), true
}

// INISections returns the section headers in source order.
func INISections(value string) []INISection {
	var sections []INISection
	offset := 0
	line := 0
	for raw := range strings.SplitSeq(value, "\n") {
		start, ok := INISectionHeader(raw)
		if ok {
			sections = append(sections, INISection{Line: line, Start: offset + start, End: offset + len(raw)})
		}
		offset += len(raw) + 1
		line++
	}
	return sections
}
