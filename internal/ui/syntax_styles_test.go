package ui

import (
	"testing"

	"github.com/vivaui/viva/gfx"

	"sumi/internal/languages"
)

func TestSyntaxStyleRuns(t *testing.T) {
	var styles SyntaxStyles
	styles.Normalize(false)
	color := gfx.RGB(12, 34, 56)
	styles[languages.Keyword] = SyntaxStyle{color, true}
	runs := styles.highlight("Go", "package main // hello", nil)
	if len(runs) < 2 || runs[0].Color != color || !runs[0].Italic || runs[0].End != 7 || !runs[len(runs)-1].Italic {
		t.Fatal(runs)
	}
	styles.Defaults(false)
	if styles[languages.Keyword].Italic || styles[languages.Keyword].Color == color {
		t.Fatal("reset")
	}
}

func TestSyntaxOptionalGroups(t *testing.T) {
	d := NewSyntaxDialog("Go", nil, true, "JSON", "Go")
	if d.groups[1].key != "syntaxRecent" || d.rows[d.index].group != "syntaxRecent" {
		t.Fatal(d.rows)
	}
	d = NewSyntaxDialog("Go", nil, true)
	if d.rows[d.index].group != "G" {
		t.Fatal(d.rows)
	}
}
