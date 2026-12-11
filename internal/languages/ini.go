package languages

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// tokenizeINI colors one line of an INI file as notepad4's Scintilla
// properties lexer does: a comment when #, ;, or ! starts the line; a
// section when [ does; a key up to the first = or :, the assignment, and a
// value whose #, ;, or ! after whitespace starts a trailing comment.
func tokenizeINI(line string, _ uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	add := func(end int, kind editor.TokenKind) {
		if end <= 0 || (len(tokens) > 0 && end <= tokens[len(tokens)-1].End) {
			return
		}
		tokens = append(tokens, editor.Token{End: end, Kind: kind})
	}
	start := 0
	for start < len(line) && (line[start] == ' ' || line[start] == '\t') {
		start++
	}
	add(start, editor.TokenText)
	if start == len(line) {
		add(len(line), editor.TokenText)
		return tokens, 0
	}
	switch line[start] {
	case '#', ';', '!':
		add(len(line), editor.TokenComment)
		return tokens, 0
	case '[':
		add(len(line), editor.TokenType)
		return tokens, 0
	case '@':
		// @default=value is a default value line in a properties file.
		add(start+1, editor.TokenConstant)
		if start+1 < len(line) && (line[start+1] == '=' || line[start+1] == ':') {
			add(start+2, editor.TokenOperator)
			addINIValue(line, start+2, add)
		} else {
			add(len(line), editor.TokenText)
		}
		return tokens, 0
	}

	assign := strings.IndexAny(line[start:], "=:")
	if assign < 0 {
		add(len(line), editor.TokenText)
		return tokens, 0
	}
	assign += start
	keyEnd := assign
	for keyEnd > start && (line[keyEnd-1] == ' ' || line[keyEnd-1] == '\t') {
		keyEnd--
	}
	add(keyEnd, editor.TokenProperty)
	add(assign, editor.TokenText)
	add(assign+1, editor.TokenOperator)
	addINIValue(line, assign+1, add)
	return tokens, 0
}

// addINIValue colors a value and the comment that may end it: a comment
// character counts only after whitespace, as LexProps has it, so
// "url=https://example" keeps its slashes and "a=1;2" keeps its semicolon.
func addINIValue(line string, from int, add func(int, editor.TokenKind)) {
	if from >= len(line) {
		return
	}
	for i := from; i < len(line); i++ {
		if line[i] != '#' && line[i] != ';' && line[i] != '!' {
			continue
		}
		if i > 0 && (line[i-1] == ' ' || line[i-1] == '\t') {
			add(i, editor.TokenText)
			add(len(line), editor.TokenComment)
			return
		}
	}
	add(len(line), editor.TokenText)
}
