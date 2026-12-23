package languages

import (
	"path"
	"strings"
)

// The sniffers below follow Notepad4's Styles.cpp order and heuristics:
// extension/filename first, then markup, shebang, file mode and finally a
// small content auto-detection pass. They are deliberately simple: the goal
// is to cover extensionless and ambiguous files, not to parse a grammar.

const (
	markupSniffBytes = 255
	autoSniffBytes   = 3999
	fileVarsBytes    = 511
)

// ForText returns the language of a file by its name, else by its content.
func ForText(filename, text string) *Language {
	if l, decided := forTextFile(filename, text); decided {
		return l
	}
	if l := sniffMarkup(text); l != nil {
		return l
	}
	if l := sniffShebang(text); l != nil {
		return l
	}
	if l := sniffMode(text); l != nil {
		return l
	}
	return autoDetect(text, isDotFile(filename))
}

// forTextFile handles the cases Notepad4 decides inside its extension lookup:
// .m is Objective-C/C++ or Matlab, .r can be Rebol, and .in strips the suffix.
func forTextFile(filename, text string) (*Language, bool) {
	base := path.Base(strings.ReplaceAll(filename, "\\", "/"))
	ext := strings.ToLower(path.Ext(base))
	switch ext {
	case ".m":
		switch detectObjCAndMatlab(text) {
		case objCMatlabObjectiveC:
			return Named("C++"), true
		default:
			// Matlab and Mathematica have no sumi scheme; plain text is closer
			// than highlighting them as C++.
			return nil, true
		}
	case ".r":
		if rebolPrefix(text) {
			// Notepad4 selects its Rebol lexer; sumi has no Rebol scheme.
			return nil, true
		}
	}
	if l := For(filename); l != nil {
		return l, true
	}
	return nil, false
}

func isDotFile(filename string) bool {
	base := path.Base(strings.ReplaceAll(filename, "\\", "/"))
	return base != "." && base != ".." && strings.HasPrefix(base, ".")
}

// sniffMarkup mirrors Notepad4's XML/HTML/PHP probe of the first 255 bytes.
func sniffMarkup(text string) *Language {
	sample := text
	if len(sample) > markupSniffBytes {
		sample = sample[:markupSniffBytes]
	}
	p := 0
	for p < len(sample) && isASpace(sample[p]) {
		p++
	}
	if p >= len(sample) || sample[p] != '<' {
		return nil
	}
	rest := sample[p:]
	var l *Language
	switch {
	case strings.HasPrefix(rest, "<?xml"):
		l = Named("XML")
	case strings.HasPrefix(rest, "<?php"):
		l = Named("PHP")
	case hasPrefixFold(rest, "<!DOCTYPE"):
		l = Named("XML")
	case hasPrefixFold(rest, "<html"):
		l = Named("HTML")
	default:
		if indexFold(rest, "<html") >= 0 {
			l = Named("HTML")
		} else {
			var start byte
			if len(rest) > 1 {
				start = rest[1]
			}
			if start >= 0x80 || start == '!' || start == '?' || isHTMLTagChar(start) || start == '/' {
				l = Named("XML")
			}
		}
	}
	if l != nil && (l.Name == "HTML" || l.Name == "XML") && doctypeIsHTML(text) {
		l = Named("HTML")
	}
	return l
}

func doctypeIsHTML(text string) bool {
	sample := text
	if len(sample) > autoSniffBytes {
		sample = sample[:autoSniffBytes]
	}
	at := indexFold(sample, "<!DOCTYPE")
	if at < 0 {
		return false
	}
	p := at + len("<!DOCTYPE")
	for p < len(sample) && isASpace(sample[p]) {
		p++
	}
	return hasPrefixFold(sample[p:], "html")
}

func isHTMLTagChar(ch byte) bool {
	return isAlphaNumeric(ch) || ch == ':' || ch == '_' || ch == '-' || ch == '.'
}

// sniffShebang mirrors Notepad4's Style_SniffShebang: it understands the
// interpreter after /usr/bin/env, takes the last path component and matches
// the interpreter prefix.
func sniffShebang(text string) *Language {
	if !strings.HasPrefix(text, "#!") {
		return nil
	}
	s := text[2:]
	p := 0
	for p < len(s) && (s[p] == ' ' || s[p] == '\t') {
		p++
	}
	name, end := shebangToken(s, p)
	if end < len(s) && isASpace(s[end]) && len(name) >= 3 && (strings.HasPrefix(name, "env") || strings.HasPrefix(name, "winpty")) {
		p = end
		for p < len(s) && (s[p] == ' ' || s[p] == '\t') {
			p++
		}
		name, _ = shebangToken(s, p)
	}
	if name == "" {
		return nil
	}
	token := strings.ToLower(name)
	for i := 0; i < len(token); i++ {
		if token[i] < 'a' || token[i] > 'z' {
			token = token[:i]
			break
		}
	}
	if l := shebangLanguage(token); l != nil {
		return l
	}
	// Keep the interpreters sumi already knew beyond Notepad4's list.
	for _, l := range registry() {
		for _, i := range l.Interpreters {
			if token == i || strings.HasPrefix(token, i) {
				return l
			}
		}
	}
	return nil
}

func shebangToken(s string, p int) (name string, end int) {
	start := p
	for p < len(s) && !isASpace(s[p]) {
		if s[p] == '\\' || s[p] == '/' {
			start = p + 1
		}
		p++
	}
	return s[start:p], p
}

func shebangLanguage(token string) *Language {
	switch {
	case len(token) >= 5 && strings.HasPrefix(token, "python"):
		return Named("Python")
	case len(token) >= 5 && strings.HasPrefix(token, "scala"):
		return Named("Scala")
	case len(token) >= 5 && strings.HasPrefix(token, "rscript"):
		return Named("R")
	case len(token) >= 5 && (strings.HasPrefix(token, "groovy") || strings.HasPrefix(token, "escript")):
		return nil
	case len(token) >= 4 && (strings.HasPrefix(token, "bash") || strings.HasPrefix(token, "dash") || strings.HasPrefix(token, "tcsh")):
		return Named("Shell")
	case len(token) >= 4 && strings.HasPrefix(token, "ruby"):
		return Named("Ruby")
	case len(token) >= 4 && strings.HasPrefix(token, "node"):
		return Named("JavaScript")
	case len(token) >= 4 && strings.HasPrefix(token, "wlua"):
		return Named("Lua")
	case len(token) >= 4 && (strings.HasPrefix(token, "perl") || strings.HasPrefix(token, "gawk") || strings.HasPrefix(token, "nawk") || strings.HasPrefix(token, "wish")):
		return nil
	case len(token) >= 3 && strings.HasPrefix(token, "lua"):
		return Named("Lua")
	case len(token) >= 3 && strings.HasPrefix(token, "php"):
		return Named("PHP")
	case len(token) >= 3 && (strings.HasPrefix(token, "ash") || strings.HasPrefix(token, "zsh") || strings.HasPrefix(token, "ksh") || strings.HasPrefix(token, "csh")):
		return Named("Shell")
	case len(token) >= 3 && strings.HasPrefix(token, "ipy"):
		return Named("Python")
	case len(token) >= 3 && (strings.HasPrefix(token, "awk") || strings.HasPrefix(token, "tcl")):
		return nil
	case len(token) >= 2 && strings.HasPrefix(token, "sh"):
		return Named("Shell")
	case len(token) >= 2 && strings.HasPrefix(token, "py"):
		return Named("Python")
	}
	return nil
}

// sniffMode mirrors Notepad4's Emacs/Vim file variables: look for "mode:" or
// "mode=" in the first and last 511 bytes. The tail is only consulted when the
// head held no mode variable, matching EditFileVars::Init.
func sniffMode(text string) *Language {
	if l, found := sniffModeIn(text[:min(len(text), fileVarsBytes)]); found {
		return l
	}
	if len(text) > fileVarsBytes {
		l, _ := sniffModeIn(text[len(text)-fileVarsBytes:])
		return l
	}
	return nil
}

func sniffModeIn(chunk string) (*Language, bool) {
	for from := 0; from < len(chunk); {
		at := strings.Index(chunk[from:], "mode")
		if at < 0 {
			return nil, false
		}
		pos := from + at
		var prev byte
		if pos > 0 {
			prev = chunk[pos-1]
		}
		after := pos + len("mode")
		if !(isAlphaNumeric(prev) || prev == '-' || prev == '_' || prev == '.') {
			p := after
			for p < len(chunk) && (chunk[p] == ' ' || chunk[p] == '\t') {
				p++
			}
			if p < len(chunk) && (chunk[p] == ':' || chunk[p] == '=') {
				quoted := false
				for p < len(chunk) && (chunk[p] == ':' || chunk[p] == '=' || chunk[p] == '"' || chunk[p] == '\'' || chunk[p] == ' ' || chunk[p] == '\t') {
					if chunk[p] == '"' || chunk[p] == '\'' {
						quoted = true
					}
					p++
				}
				end := p
				for end < len(chunk) && (isAlphaNumeric(chunk[end]) || chunk[end] == '+' || chunk[end] == '-' || chunk[end] == '/' || chunk[end] == '_' || chunk[end] == '#' || (quoted && chunk[end] == ' ')) {
					end++
				}
				value := strings.Trim(chunk[p:end], ":=\"' \t")
				return matchMode(value), true
			}
		}
		from = after
	}
	return nil, false
}

func matchMode(value string) *Language {
	if l := Named(value); l != nil {
		return l
	}
	bare := strings.ToLower(strings.TrimPrefix(value, "."))
	for _, l := range registry() {
		for _, ext := range l.Extensions {
			if strings.TrimPrefix(strings.ToLower(ext), ".") == bare {
				return l
			}
		}
	}
	if len(value) >= 3 {
		lower := strings.ToLower(value)
		for _, l := range registry() {
			if strings.HasPrefix(strings.ToLower(l.Name), lower) {
				return l
			}
		}
	}
	return nil
}

// autoDetect is a direct port of Notepad4's Style_AutoDetect. It scans the
// first 3999 bytes line by line and uses only line-leading markers, so it
// stays cheap and predictable.
func autoDetect(text string, dotFile bool) *Language {
	sample := text
	if len(sample) > autoSniffBytes {
		sample = sample[:autoSniffBytes]
	}
	shebang := len(sample) >= 2 && sample[0] == '#' && sample[1] == '!'
	cppCount, sharpCount := 0, 0
	maybeIni, maybeJSON, notJSON := false, false, false
	shellWord := 0
	for p := 0; p < len(sample); {
		switch {
		case sample[p] == '[':
			// A bracket at the very beginning of a line is Notepad4's INI hint.
			maybeIni = true
		case p+3 < len(sample) && sample[p] == '-' && sample[p+1] == '-' && sample[p+2] == '-' && isASpace(sample[p+3]):
			p += 3
			for p < len(sample) && (sample[p] == ' ' || sample[p] == '\t') {
				p++
			}
			if p < len(sample) && (isASpace(sample[p]) || sample[p] == '#' || sample[p] == '%') {
				return Named("YAML")
			}
		default:
			for p < len(sample) && (sample[p] == ' ' || sample[p] == '\t') {
				p++
			}
			if p < len(sample) {
				switch sample[p] {
				case '#':
					if !(p == 0 && shebang) {
						p++
						for p < len(sample) && (sample[p] == ' ' || sample[p] == '\t') {
							p++
						}
						if matchCPPKeyword(sample[p:], cppPreprocessor) {
							cppCount++
						} else {
							sharpCount++
						}
					}
				case '/':
					p++
					if p < len(sample) && (sample[p] == '/' || sample[p] == '*') {
						cppCount++
						if sharpCount == 0 {
							return Named("C++")
						}
					}
				case '{', '}', '[':
					maybeJSON = true
				case '"':
					if maybeIni {
						maybeJSON = true
					}
				default:
					notJSON = true
					if shellWord != 3 {
						rest := sample[p:]
						if strings.HasPrefix(rest, "if") || strings.HasPrefix(rest, "fi") || strings.HasPrefix(rest, "do") {
							if len(rest) <= 2 || rest[2] <= ' ' {
								if rest[0] == 'f' {
									shellWord |= 2
								} else {
									shellWord |= 1
								}
							} else if strings.HasPrefix(rest, "done") && (len(rest) <= 4 || rest[4] <= ' ') {
								shellWord |= 2
							}
						}
					}
				}
			}
		}
		for p < len(sample) && sample[p] != '\r' && sample[p] != '\n' {
			p++
		}
		for p < len(sample) && (sample[p] == '\r' || sample[p] == '\n') {
			p++
		}
	}
	switch {
	case cppCount > sharpCount && !(shebang || dotFile):
		return Named("C++")
	case sharpCount > 0:
		if shebang || shellWord == 3 {
			return Named("Shell")
		}
		return Named("INI")
	case maybeJSON && !notJSON:
		return Named("JSON")
	case maybeIni:
		return Named("INI")
	case dotFile:
		return Named("INI")
	case maybeJSON:
		return Named("C++")
	}
	return nil
}

func isASpace(ch byte) bool {
	return ch == ' ' || (ch >= 0x09 && ch <= 0x0d)
}

func isAlphaNumeric(ch byte) bool {
	return ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
}

func matchCPPKeyword(s string, set map[string]bool) bool {
	if len(s) == 0 || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	n := 0
	for n < len(s) && n < 30 && (s[n] == '_' || s[n] >= 'a' && s[n] <= 'z') {
		n++
	}
	if n == 30 || n < len(s) && isAlphaNumeric(s[n]) {
		return false
	}
	return set[s[:n]]
}

var cppPreprocessor = keywordSet("if elif else endif ifdef elifdef ifndef elifndef define undef embed include include_next import using pragma line error warning warn message region endregion sccs ident assert unassert")

var cppDirective = keywordSet("interface private protected public package property end protocol optional required implementation synthesize try throw catch finally autoreleasepool synchronized dynamic class selector encode compatibility_alias import available")

func keywordSet(words string) map[string]bool {
	set := make(map[string]bool)
	for _, word := range strings.Fields(words) {
		set[word] = true
	}
	return set
}

type objCKind uint8

const (
	objCMatlabNone objCKind = iota
	objCMatlabObjectiveC
	objCMatlabMatlab
	objCMatlabMathematica
)

// detectObjCAndMatlab mirrors Notepad4's Style_DetectObjCAndMatlab for .m.
func detectObjCAndMatlab(text string) objCKind {
	sample := text
	if len(sample) > autoSniffBytes {
		sample = sample[:autoSniffBytes]
	}
	for p := 0; p < len(sample); {
		for p < len(sample) && isASpace(sample[p]) {
			p++
		}
		if p >= len(sample) {
			break
		}
		switch sample[p] {
		case '#':
			if !(p == 0 && p+1 < len(sample) && sample[p+1] == '!') {
				p++
				for p < len(sample) && (sample[p] == ' ' || sample[p] == '\t') {
					p++
				}
				if matchCPPKeyword(sample[p:], cppPreprocessor) {
					return objCMatlabObjectiveC
				}
				return objCMatlabMatlab
			}
		case '(':
			p++
			if p < len(sample) && sample[p] == '*' {
				return objCMatlabMathematica
			}
		case '@':
			p++
			if matchCPPKeyword(sample[p:], cppDirective) {
				return objCMatlabObjectiveC
			}
			return objCMatlabMatlab
		case '/':
			p++
			if p < len(sample) && (sample[p] == '/' || sample[p] == '*') {
				return objCMatlabObjectiveC
			}
		case 'f':
			rest := sample[p:]
			if strings.HasPrefix(rest, "function") && len(rest) > len("function") && (isASpace(rest[len("function")]) || rest[len("function")] == '[') {
				return objCMatlabMatlab
			}
		case 'c':
			rest := sample[p:]
			if strings.HasPrefix(rest, "classdef") && len(rest) > len("classdef") && isASpace(rest[len("classdef")]) {
				return objCMatlabMatlab
			}
		case '%':
			return objCMatlabMatlab
		}
		for p < len(sample) && sample[p] != '\r' && sample[p] != '\n' {
			p++
		}
	}
	return objCMatlabNone
}

func rebolPrefix(text string) bool {
	if len(text) < 6 || !hasPrefixFold(text, "rebol") {
		return false
	}
	switch text[5] {
	case ' ', '\t', '[':
		return true
	}
	return false
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

func indexFold(s, sub string) int {
	if len(sub) == 0 {
		return 0
	}
	lower := strings.ToLower(s)
	at := strings.Index(lower, strings.ToLower(sub))
	if at < 0 {
		return -1
	}
	return at
}
