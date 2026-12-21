package ui

import (
	"testing"

	"github.com/vivaui/viva/components"
)

func TestGutterFoldGuidesKeepExistingExpandedRanges(t *testing.T) {
	snapshot := components.CodeEditorSnapshot{
		Language: "Go", Value: "head\nbody\nend\n",
		FoldMarkers: []components.CodeEditorFoldMarker{{Line: 0, LastLine: 2}},
	}
	if got := foldLastLine(&snapshot, 0); got != 0 {
		t.Fatalf("expanded Go guide ends at %d, want header only", got)
	}
	snapshot.Language = "INI"
	snapshot.FoldMarkers = append(snapshot.FoldMarkers, components.CodeEditorFoldMarker{Line: 2, LastLine: 2})
	if got := foldLastLine(&snapshot, 0); got != 1 {
		t.Fatalf("INI guide ends at %d, want line before the next section", got)
	}
	if got := foldLastLine(&snapshot, 2); got != 3 {
		t.Fatalf("last expanded INI guide ends at %d, want document end", got)
	}
	snapshot.FoldedLines = []components.CodeEditorFoldRange{{Header: 2, LastLine: 2}}
	if got := foldLastLine(&snapshot, 2); got != 2 {
		t.Fatalf("collapsed INI guide ends at %d, want collapsed range end", got)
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
