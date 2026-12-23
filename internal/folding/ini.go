package folding

import "strings"

const (
	foldLevelBase       = 0x400
	foldLevelNumberMask = 0x0fff
	foldLevelHeader     = 0x2000
)

type iniState uint8

const (
	iniDefault iniState = iota
	iniComment
	iniSection
)

// iniLines ports FoldPropsDoc from Notepad4's LexProps, including its comment
// block folding and the demotion of an empty section or a single comment line
// before a section.
func iniLines(value string) []Line {
	raws := strings.Split(value, "\n")
	states := make([]iniState, len(raws))
	for i, raw := range raws {
		states[i] = iniLineState(raw)
	}
	levels := make([]int, len(raws))
	prevLevel := foldLevelBase
	prevState, prev2State := iniDefault, iniDefault
	commentHead := false
	for current, init := range states {
		var nextLevel int
		if init == iniComment {
			if prevLevel&foldLevelHeader != 0 {
				nextLevel = (prevLevel & foldLevelNumberMask) + 1
			} else {
				nextLevel = prevLevel
			}
			commentHead = prevState != iniComment
			if commentHead {
				nextLevel |= foldLevelHeader
			}
		} else {
			if init == iniSection {
				nextLevel = foldLevelBase | foldLevelHeader
				if prevState == iniSection {
					commentHead = true // empty section
				}
			} else {
				switch {
				case commentHead:
					nextLevel = prevLevel & foldLevelNumberMask
				case prevLevel&foldLevelHeader != 0:
					nextLevel = (prevLevel & foldLevelNumberMask) + 1
				case prevState == iniComment && prev2State == iniComment:
					nextLevel = prevLevel - 1
				default:
					nextLevel = prevLevel
				}
			}
			if commentHead {
				commentHead = false
				if current > 0 {
					levels[current-1] = prevLevel & foldLevelNumberMask
				}
			}
		}
		levels[current] = nextLevel
		prevLevel = nextLevel
		prev2State = prevState
		prevState = init
	}
	lines := make([]Line, len(raws))
	for i, level := range levels {
		number := (level & foldLevelNumberMask) - foldLevelBase
		if number < 0 {
			number = 0
		}
		lines[i] = Line{Level: number, Header: level&foldLevelHeader != 0}
	}
	suppressDuplicateCommentFolds(lines, states, raws)
	return lines
}

// suppressDuplicateCommentFolds drops a comment block fold when it already is
// the whole body of its section: Notepad4 would put a nested fold box on the
// first comment line and another box on the section line over the same lines.
// Comment blocks beside real keys keep their own fold.
func suppressDuplicateCommentFolds(lines []Line, states []iniState, raws []string) {
	for i := 1; i < len(lines); i++ {
		if states[i] != iniComment || !lines[i].Header {
			continue
		}
		parent := -1
		for j := i - 1; j >= 0; j-- {
			if lines[j].Header && lines[j].Level+1 == lines[i].Level && states[j] == iniSection {
				parent = j
				break
			}
		}
		if parent < 0 || !onlyBlank(raws, parent+1, i-1) {
			continue
		}
		commentEnd := foldEnd(lines, i, lines[i].Level)
		sectionEnd := foldEnd(lines, parent, lines[parent].Level)
		if commentEnd <= i || !onlyBlank(raws, commentEnd+1, sectionEnd) {
			continue
		}
		lines[i].Header = false
		for j := i + 1; j <= commentEnd; j++ {
			lines[j].Level--
		}
	}
}

func foldEnd(lines []Line, header, level int) int {
	end := header
	for j := header + 1; j < len(lines) && lines[j].Level > level; j++ {
		end = j
	}
	return end
}

func onlyBlank(raws []string, from, to int) bool {
	for i := from; i <= to && i < len(raws); i++ {
		if i < 0 {
			continue
		}
		if strings.Trim(raws[i], " \t\v\f\r") != "" {
			return false
		}
	}
	return true
}

// iniLineState mirrors the line state ColourisePropsDoc stores for
// FoldPropsDoc. An inline comment after a key leaves the line in the default
// state, so only a line that starts with a comment joins a comment block.
func iniLineState(raw string) iniState {
	line := strings.TrimLeft(raw, " \t\v\f\r")
	if line == "" {
		return iniDefault
	}
	switch line[0] {
	case '#', ';', '!':
		return iniComment
	case '[':
		return iniSection
	default:
		return iniDefault
	}
}
