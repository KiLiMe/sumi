package folding

import "strings"

// jsonLines ports the folding part of Notepad4's LexJSON. Braces and square
// brackets raise the level, block comments raise it too, and each line's
// level is the level at its start. A line is a header when its end level is
// higher than its start, which puts the closing brace on the fold tail line.
func jsonLines(value string) []Line {
	raws := strings.Split(value, "\n")
	lines := make([]Line, len(raws))
	const (
		jsonDefault = iota
		jsonStringDouble
		jsonStringSingle
		jsonLineComment
		jsonBlockComment
	)
	state := jsonDefault
	continuation := false
	level := 0
	for i, raw := range raws {
		raw = strings.TrimSuffix(raw, "\r")
		if state == jsonLineComment {
			state = jsonDefault
		}
		if (state == jsonStringDouble || state == jsonStringSingle) && !continuation {
			state = jsonDefault
		}
		continuation = false
		start := level
		for j := 0; j < len(raw); j++ {
			ch := raw[j]
			switch state {
			case jsonLineComment:
				continue
			case jsonStringDouble, jsonStringSingle:
				quote := byte('"')
				if state == jsonStringSingle {
					quote = '\''
				}
				if ch == '\\' {
					if j+1 < len(raw) {
						j++
					} else {
						continuation = true
					}
				} else if ch == quote {
					state = jsonDefault
				}
			case jsonBlockComment:
				if ch == '*' && j+1 < len(raw) && raw[j+1] == '/' {
					state = jsonDefault
					level--
					j++
				}
			default:
				switch ch {
				case '{', '[':
					level++
				case '}', ']':
					level--
				case '"':
					state = jsonStringDouble
				case '\'':
					state = jsonStringSingle
				case '/':
					if j+1 < len(raw) {
						switch raw[j+1] {
						case '/':
							state = jsonLineComment
						case '*':
							state = jsonBlockComment
							level++
							j++
						}
					}
				}
			}
		}
		if level < 0 {
			level = 0
		}
		lines[i] = Line{Level: start, Header: start < level}
	}
	return lines
}
