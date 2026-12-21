package ui

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui/codeeditor"
)

func TestINISectionDecorationsReset(t *testing.T) {
	view := new(codeeditor.Editor)
	surface := NewEditorSurface(view)
	value := " \t[中文]\r\nkey=value\n[next]\n"
	for _, language := range []string{"INI", "properties", "iNi"} {
		surface.setINISections(language, value)
		if len(surface.iniSections) != 2 || len(view.Snapshot.MarkLayers) != 1 {
			t.Fatalf("language %q sections %+v layers %+v", language, surface.iniSections, view.Snapshot.MarkLayers)
		}
		layer := view.Snapshot.MarkLayers[0]
		want := []text.Span{{Start: 2, End: len(" \t[中文]\r")}, {Start: len(" \t[中文]\r\nkey=value\n"), End: len(value) - 1}}
		if layer.Color != iniSectionBackground() || !slices.Equal(layer.Spans, want) {
			t.Fatalf("language %q layer %+v, want spans %+v", language, layer, want)
		}
	}
	for _, tc := range []struct{ language, value string }{{"Go", value}, {"", value}, {"INI", "key=value\n"}} {
		surface.setINISections(tc.language, tc.value)
		if len(surface.iniSections) != 0 || len(view.Snapshot.MarkLayers) != 0 {
			t.Fatalf("stale decorations for %q: %+v", tc.language, view.Snapshot.MarkLayers)
		}
	}
}

func TestINIStylePreservesHeaderAndPropertyRuns(t *testing.T) {
	var styles SyntaxStyles
	styles.Defaults(false)
	for _, language := range []string{"INI", "properties", "iNi"} {
		header := " \t[中文]\r"
		want := []components.CodeEditorRun{{Start: 2, End: len(header), Color: gfx.RGB(20, 20, 20), Weight: gfx.WeightBold}}
		if got := styles.highlight(language, header, nil); !slices.Equal(got, want) {
			t.Fatalf("language %q header runs %+v", language, got)
		}
		runs := styles.highlight(language, "key=value", nil)
		if len(runs) == 0 || runs[0].Color != gfx.RGB(176, 96, 0) {
			t.Fatalf("language %q property runs %+v", language, runs)
		}
		for _, run := range runs[1:] {
			if run.Color != gfx.RGB(20, 20, 20) || run.Italic || run.Weight != 0 {
				t.Fatalf("language %q changed plain style %+v", language, run)
			}
		}
	}
}
