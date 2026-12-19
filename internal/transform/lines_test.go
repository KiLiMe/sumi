package transform

import (
	"strings"
	"testing"
)

func TestLines(t *testing.T) {
	for _, tt := range []struct{ id, in, want string }{
		{"sortAsc", "中\nb\na\n\n", "\na\nb\n中\n"},
		{"sortDesc", "a\nb\na", "b\na\na"},
		{"sortIgnoreCase", "É\né\nÄ\nA\na\n", "A\na\nÄ\nÉ\né\n"},
		{"sortNatural", "图10\n图２\n图٠٢\n图0\n图2a11\n图2a3", "图0\n图２\n图٠٢\n图2a3\n图2a11\n图10"},
		{"uniqueLines", "甲\n\n甲\n乙\n\n甲\n", "甲\n\n乙\n"},
		{"removeRepeated", "b\na\na\nc\na", "b\nc"},
		{"removeRepeated", "a\na\n", ""},
		{"removeUnique", "b\na\nb\nc\na\n", "b\na\nb\na\n"},
		{"removeUnique", "a\nb\n", ""},
		{"removeBlank", "\n　\t\n a \n\n", " a \n"},
		{"removeBlank", "　\n\n", ""},
		{"mergeBlank", "\t\n　\nX\n\n\n", "\t\nX\n\n"},
		{"trimLeading", "　a \n\tb\n", "a \nb\n"},
		{"trimTrailing", " a　\nb\t", " a\nb"},
		{"compressSpaces", "  a\t　 b　\n\t\t中", " a b \n 中"},
		{"modifyLines", "中\n\nx\n", "【中】\n【】\n【x】\n"},
		{"modifyLines", "\n", "【】\n"},
		{"joinLines", "a\n\nb\n", "a  b\n"},
		{"splitLines", " a　中\n\t字 \n", "a\n中\n字\n"},
		{"splitLines", " \n\t\n", ""},
		{"unknown", "a\n", "a\n"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			if got := Lines(tt.in, tt.id, "【", "】"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if got := Lines("", tt.id, "【", "】"); got != "" {
				t.Errorf("empty input produced %q", got)
			}
		})
	}
}

func TestNaturalLongDigits(t *testing.T) {
	a := strings.Repeat("9", 100000)
	b := "1" + strings.Repeat("0", 100000)
	if Lines(b+"\n"+a, "sortNatural", "", "") != a+"\n"+b {
		t.Fatal("long numbers sorted incorrectly")
	}
}

func TestShuffle(t *testing.T) {
	const in = "a\nb\nb\nc\nd\ne\nf\ng\nh\n"
	got := Lines(in, "sortShuffle", "", "")
	if Lines(got, "sortAsc", "", "") != in {
		t.Fatalf("unexpected shuffle %q", got)
	}
}
