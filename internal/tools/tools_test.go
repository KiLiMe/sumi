package tools

import (
	"strings"
	"testing"
)

func TestConvert(t *testing.T) {
	for _, tc := range []struct{ id, in, want string }{
		{"base64Encode", "中", "5Lit"}, {"base64Decode", "5Lit", "中"},
		{"urlEncode", "a +&", "a%20%2B%26"}, {"urlDecode", "%2B+%26", "+ &"},
		{"htmlEscape", "<&", "&lt;&amp;"}, {"htmlUnescape", "&#20013;", "中"},
		{"toBinary", "0xF", "1111"}, {"toHex", "-255", "-FF"}, {"toDecimal", "0b101", "5"}, {"toOctal", "008", "10"},
		{"toFullWidth", "a 1!", "ａ　１！"}, {"toHalfWidth", "ａ　１！", "a 1!"},
		{"toSimplified", "漢語", "汉语"}, {"toTraditional", "汉语", "漢語"},
		{"jsonFormat", ` {"z":9007199254740993,"a":null} `, "{\n  \"z\": 9007199254740993,\n  \"a\": null\n}"},
		{"jsonCompact", ` [ "a b", 1 ] `, `["a b",1]`},
		{"calculateExpression", "-(2+3)*4/8 + 5%3", "-0.5"},
	} {
		if got, err := Convert(tc.id, tc.in); got != tc.want || err != nil {
			t.Errorf("%s got %q %v", tc.id, got, err)
		}
	}
}
func TestInvalid(t *testing.T) {
	for id, cases := range map[string][]string{"base64Decode": {"/w==", "!"}, "urlDecode": {"%FF", "%"}, "jsonFormat": {"{}{}", strings.Repeat("[", 4000) + strings.Repeat("]", 4000)}, "toHex": {"1.2"}, "calculateExpression": {"1/0", "3%0", "run()", "2+", "1/ (1/0)", "1//2"}} {
		for _, s := range cases {
			if _, err := Convert(id, s); err == nil {
				t.Errorf("%s accepted %.30q", id, s)
			}
		}
	}
}

func TestCommand(t *testing.T) {
	for _, raw := range []string{`null`, `[null]`, `["\u0000"]`, `[1]`, `x && echo`} {
		if _, _, err := Command("example", raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	for _, program := range []string{"  ", "bad\nname"} {
		if _, _, err := Command(program, `[]`); err == nil {
			t.Errorf("accepted %q", program)
		}
	}
	name, args, err := Command(`a b`, `["", "a & b", "$(test)"]`)
	if err != nil || name != "a b" || len(args) != 3 || args[0] != "" || args[1] != "a & b" || args[2] != "$(test)" {
		t.Fatal(name, args, err)
	}
}
