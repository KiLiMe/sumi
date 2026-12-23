package ui

import (
	"testing"

	"sumi/internal/folding"
)

func TestFoldMarksFollowNotepad4(t *testing.T) {
	json := []folding.Line{
		{Level: 0, Header: true},
		{Level: 1, Header: true},
		{Level: 2},
		{Level: 2},
		{Level: 1},
		{Level: 0},
	}
	want := []foldMark{
		foldMarkBoxMinus,
		foldMarkBoxMinusConnected,
		foldMarkVLine,
		foldMarkTCorner,
		foldMarkLCorner,
		foldMarkNone,
	}
	for line, mark := range want {
		if got := foldMarkAt(json, line, false); got != mark {
			t.Fatalf("JSON line %d mark = %v, want %v", line, got, mark)
		}
	}
	if got := foldMarkAt(json, 1, true); got != foldMarkBoxPlusConnected {
		t.Fatalf("collapsed nested JSON header mark = %v, want %v", got, foldMarkBoxPlusConnected)
	}
	ini := []folding.Line{
		{Level: 0, Header: true},
		{Level: 1, Header: true},
		{Level: 2},
		{Level: 1},
		{Level: 1},
	}
	iniWant := []foldMark{
		foldMarkBoxMinus,
		foldMarkBoxMinusConnected,
		foldMarkTCorner,
		foldMarkVLine,
		foldMarkLCorner,
	}
	for line, mark := range iniWant {
		if got := foldMarkAt(ini, line, false); got != mark {
			t.Fatalf("INI line %d mark = %v, want %v", line, got, mark)
		}
	}
}

func TestGutterLayoutSharesRowHitBounds(t *testing.T) {
	layout := gutterLayout{rows: []gutterRow{{line: 2, top: 10, bottom: 25}, {line: 5, top: 40, bottom: 55}}}
	for _, tc := range []struct {
		y    float32
		line int
		ok   bool
	}{{9, 0, false}, {10, 2, true}, {24, 2, true}, {25, 0, false}, {35, 0, false}, {40, 5, true}, {55, 0, false}} {
		line, ok := layout.lineAt(tc.y)
		if line != tc.line || ok != tc.ok {
			t.Errorf("hit at %v = (%d, %v), want (%d, %v)", tc.y, line, ok, tc.line, tc.ok)
		}
	}
}
