package languages

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// kindAt is the kind of the token holding byte at of line, text for a byte
// no token covers.
func kindAt(tokens []editor.Token, at int) editor.TokenKind {
	for _, tok := range tokens {
		if at < tok.End {
			return tok.Kind
		}
	}
	return editor.TokenText
}

// TestTokenizeINI: INI's sections, comments, keys, assignments and
// trailing comments are colored as notepad4's properties lexer colors them.
func TestTokenizeINI(t *testing.T) {
	cases := []struct {
		line string
		at   int
		want editor.TokenKind
	}{
		{"[main]", 0, editor.TokenType},
		{"[main]", 5, editor.TokenType},
		{"  ; note", 2, editor.TokenComment},
		{"# note", 0, editor.TokenComment},
		{"! note", 0, editor.TokenComment},
		{"key=value", 0, editor.TokenProperty},
		{"key=value", 2, editor.TokenProperty},
		{"key=value", 3, editor.TokenOperator},
		{"key=value", 4, editor.TokenText},
		{"  key : value ; note", 2, editor.TokenProperty},
		{"  key : value ; note", 6, editor.TokenOperator},
		{"  key : value ; note", 8, editor.TokenText},
		{"  key : value ; note", 14, editor.TokenComment},
		{"url=https://example", 0, editor.TokenProperty},
		{"url=https://example", 3, editor.TokenOperator},
		{"url=https://example", 8, editor.TokenText},
		{"a=1;2", 3, editor.TokenText},
		{"key=value # note", 9, editor.TokenText},
		{"key=value # note", 10, editor.TokenComment},
		{"key=value#note", 9, editor.TokenText},
		{"@default=1", 0, editor.TokenConstant},
		{"@default=1", 8, editor.TokenText},
		{"@=1", 0, editor.TokenConstant},
		{"@=1", 1, editor.TokenOperator},
		{"@=1", 2, editor.TokenText},
		{"key value", 0, editor.TokenText},
	}
	for _, c := range cases {
		toks, state := tokenizeINI(c.line, 0, nil)
		if state != 0 {
			t.Errorf("%q ends in state %d, want 0", c.line, state)
		}
		if got := kindAt(toks, c.at); got != c.want {
			t.Errorf("%q at %d is %v, want %v (tokens %+v)", c.line, c.at, got, c.want, toks)
		}
		if len(c.line) > 0 && (len(toks) == 0 || toks[len(toks)-1].End != len(c.line)) {
			t.Errorf("%q: tokens %+v do not reach the end", c.line, toks)
		}
	}
}

// TestINIIsFoundBeforeMyGo: mygo aliases .ini to TOML; sumi's own language
// must win by both extension and name.
func TestINIIsFoundBeforeMyGo(t *testing.T) {
	for _, name := range []string{"a.ini", "A.INI", "a.inf", "a.reg", "a.properties", ".editorconfig", ".gitconfig"} {
		l := ForText(name, "")
		if l == nil || l.Name != "INI" {
			t.Errorf("%s is %v, want INI", name, l)
		}
	}
	if l := ForText("Cargo.toml", ""); l == nil || l.Name != "TOML" {
		t.Errorf("Cargo.toml is %v, want TOML", l)
	}
	if l := ForText("main.go", ""); l == nil || l.Name != "Go" {
		t.Errorf("main.go is %v, want Go", l)
	}
	for _, name := range []string{"ini", "INI", "Ini"} {
		if l := Named(name); l == nil || l.Name != "INI" {
			t.Errorf("Named(%q) is %v, want INI", name, l)
		}
	}
}

// TestAllPutsINIAfterTOML: the menus list INI beside TOML, and only once.
func TestAllPutsINIAfterTOML(t *testing.T) {
	all := All()
	toml, ini := -1, -1
	for i, l := range all {
		switch l.Name {
		case "TOML":
			toml = i
		case "INI":
			if ini >= 0 {
				t.Fatal("INI is listed twice")
			}
			ini = i
		}
	}
	if ini < 0 {
		t.Fatal("the languages have no INI")
	}
	if toml >= 0 && ini != toml+1 {
		t.Errorf("INI sits at %d, want it after TOML at %d", ini, toml)
	}
}
