// Package symbols lists the named things a text defines — the functions and
// types of a Go file, the headings of a Markdown one — so that the command
// palette can offer to jump to them. It reads text alone: no file, no
// window, and a parse that fails still yields the symbols before the error.
package symbols

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// Kind says what a symbol defines, as the palette shows it beside the name.
type Kind string

// The kinds of symbol this package finds.
const (
	Func  Kind = "func"
	Type  Kind = "type"
	Value Kind = "value"
	// Heading is a heading of a text laid out as Markdown.
	Heading Kind = "heading"
)

// Symbol is one named thing of a text.
type Symbol struct {
	// Name is the name as the text spells it: "Open", "App.Run", "一、概览".
	Name string
	Kind Kind
	// Line is the line it starts on, from 0, as editor.Pos counts.
	Line int
}

// SizeLimit is the size of text, in bytes, that is looked at: a bigger file
// is one to search in, not one to list. A Go file of a megabyte parses in
// some 30 ms, which is the sum the palette may add to the frame it opens in;
// a bigger one is not parsed as it opens.
const SizeLimit = 1 << 20

// Limit is how many symbols come out of one text. A file with more than this
// many is listed as far as this and no further: the palette is for jumping
// into what a reader knows, and a list that long is read by no one.
const Limit = 500

// Of lists the symbols of text read as language names it, as the editor's
// schemes do ("Go", "Markdown"); "" and the languages this package does not
// read list nothing.
func Of(language, text string) []Symbol {
	if len(text) > SizeLimit {
		return nil
	}
	var out []Symbol
	switch {
	case strings.EqualFold(language, "go"):
		out = goSymbols(text)
	case strings.EqualFold(language, "markdown"):
		out = markdownSymbols(text)
	}
	if len(out) > Limit {
		out = out[:Limit]
	}
	return out
}

// goSymbols lists the declarations of a Go file: functions and methods by
// their names, types, declared variables and constants. Names of a declaration
// that does not parse are kept as far as the parser gets: an editor's text is
// often half written.
func goSymbols(text string) []Symbol {
	// Skipping the object resolution leaves the file's own declarations,
	// which is all this needs, and makes the parse quick on a large file.
	fset := token.NewFileSet()
	f, _ := parser.ParseFile(fset, "text.go", text, parser.SkipObjectResolution)
	if f == nil {
		return nil
	}
	var out []Symbol
	add := func(name string, kind Kind, pos token.Pos) {
		if name == "" || name == "_" {
			return
		}
		out = append(out, Symbol{Name: name, Kind: kind, Line: fset.Position(pos).Line - 1})
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if r := receiverName(d.Recv); r != "" {
				name = r + "." + name
			}
			add(name, Func, d.Name.Pos())
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					add(spec.Name.Name, Type, spec.Name.Pos())
				case *ast.ValueSpec:
					for _, name := range spec.Names {
						add(name.Name, Value, name.Pos())
					}
				}
			}
		}
	}
	sortSymbols(out)
	return out
}

// receiverName is the type a method is declared on, without its star, or ""
// for a function.
func receiverName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}
	expr := recv.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.IndexExpr: // a generic type: List[T]
		if id, ok := expr.X.(*ast.Ident); ok {
			return id.Name
		}
	case *ast.IndexListExpr: // Map[K, V]
		if id, ok := expr.X.(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

// markdownSymbols lists the headings of a text laid out as Markdown: an ATX
// heading, # to ###### and a space, outside a fenced code block, where what
// looks like a heading is a comment.
func markdownSymbols(text string) []Symbol {
	var out []Symbol
	fence := ""
	comment := false
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimLeft(line, " \t")
		// What an HTML comment holds is not shown by a reader of the text,
		// so a heading in one is not a heading to jump to.
		if comment {
			if strings.Contains(trimmed, "-->") {
				comment = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "<!--") {
			comment = !strings.Contains(trimmed, "-->")
			continue
		}
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = trimmed[:3]
			continue
		}
		name, ok := headingText(trimmed)
		if !ok {
			continue
		}
		out = append(out, Symbol{Name: name, Kind: Heading, Line: i})
	}
	return out
}

// headingText is the title of an ATX heading line, and whether the line is
// one: # to ###### then a space, as Markdown's CommonMark spells it.
func headingText(line string) (string, bool) {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || n >= len(line) || line[n] != ' ' {
		return "", false
	}
	title := strings.TrimSpace(line[n:])
	// A closing run of space then # is the heading's end, not its title.
	if bare := strings.TrimRight(title, "#"); bare != title && strings.HasSuffix(bare, " ") {
		title = strings.TrimSpace(bare)
	}
	return title, title != ""
}

// sortSymbols puts the symbols in the order of the text: the list of the
// palette reads as the file reads.
func sortSymbols(out []Symbol) {
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
}
