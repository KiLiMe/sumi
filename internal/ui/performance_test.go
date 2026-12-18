package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vivaui/viva/text"
)

func BenchmarkPosition(b *testing.B) {
	for _, mb := range []int{1, 10, 50} {
		for _, single := range []bool{false, true} {
			b.Run(fmt.Sprintf("%dMB/single=%t", mb, single), func(b *testing.B) {
				var s string
				if single {
					s = `{"data":"` + strings.Repeat("a", (mb<<20)-11) + `"}`
				} else {
					s = strings.Repeat("abc def 1234567\n", mb<<16)
				}
				d := text.NewEditor(s)
				d.MoveTo(len(s)-1, false)
				tab := Tab{Doc: d}
				for _, indexed := range []bool{false, true} {
					if indexed {
						tab.Stats = CountText(s)
					}
					b.Run(fmt.Sprintf("indexed=%t", indexed), func(b *testing.B) {
						for b.Loop() {
							position(tab, s, len(s)-1)
						}
					})
				}
			})
		}
	}
}

func TestIndexedPosition(t *testing.T) {
	s := "你好\n\n🙂a\n" + strings.Repeat("z", CountLimit)
	d := text.NewEditor(s)
	st := CountText(s)
	tab := Tab{Doc: d}
	for _, at := range []int{0, 1, 2, 3, 4, 5, 6, 7, d.RuneCount()} {
		d.SetSelection(text.Range{Start: 6, End: at})
		off := d.ByteOffset(at)
		tab.Stats = nil
		l, c, n := position(tab, s, off)
		tab.Stats = st
		line, col, lines := position(tab, s, off)
		if l != line || c != col || n != lines || n != 4 {
			t.Fatalf("at %d: %d,%d/%d vs %d,%d/%d", at, l, c, n, line, col, lines)
		}
		stats := caretStatsOf(tab, s, off)
		sel := d.Selection()
		start, end := d.ByteOffset(sel.Start), d.ByteOffset(sel.End)
		if stats.chars != st.CharsTo(s, end) || stats.selected != st.CharsBetween(s, start, end) {
			t.Fatalf("selection at %d: %+v", at, stats)
		}
	}
}
