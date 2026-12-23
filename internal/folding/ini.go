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
	return lines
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
