package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"

	"sumi/internal/codec"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

func BenchmarkWorkspace(b *testing.B) {
	for _, mb := range []int{1, 10, 50} {
		s := strings.Repeat("abc def 1234567\n", mb<<16)
		b.Run(fmt.Sprintf("Save%d", mb), func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "text")
			for b.Loop() {
				if err := sys.WriteText(path, s, codec.UTF8); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("Edit%d", mb), func(b *testing.B) {
			d := newEditor(s)
			d.MoveTo(len(s)/2, false)
			for b.Loop() {
				d.Insert("x")
				_ = d.String()
			}
		})
		b.Run(fmt.Sprintf("Count%d", mb), func(b *testing.B) {
			for b.Loop() {
				uiw.CountText(s)
			}
		})
	}
	for _, n := range []int{50, 200} {
		b.Run(fmt.Sprintf("Tabs%d", n), func(b *testing.B) {
			a := testApp(b)
			for range n {
				a.NewFile()
			}
			a.state()
			for b.Loop() {
				a.state()
			}
		})
	}
	b.Run("Tree10000", func(b *testing.B) {
		a := testApp(b)
		a.NewFile()
		a.revealSide()
		a.side.root = "/work"
		entries := make([]sys.DirEntry, 10000)
		for i := range entries {
			entries[i].Name = fmt.Sprintf("file%d.txt", i)
		}
		a.side.dirs = map[string][]sys.DirEntry{a.side.root: entries}
		d := openTest(b, a)
		d.Paint()
		for b.Loop() {
			d.Paint()
		}
	})
}

func TestTreeVirtualScroll(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.revealSide()
	a.side.root = t.TempDir()
	entries := make([]sys.DirEntry, 10000)
	for i := range entries {
		entries[i].Name = fmt.Sprintf("file%d.txt", i)
	}
	a.side.dirs = map[string][]sys.DirEntry{a.side.root: entries}
	d := openTest(t, a)
	d.Paint()
	d.Paint()
	if _, ok := findHit(d, "file0.txt"); !ok {
		t.Fatal("missing first row")
	}
	if _, ok := findHit(d, "file45.txt"); ok {
		t.Fatal("offscreen item rendered")
	}
	if err := d.Scroll(gfx.ScrollEvent{X: 80, Y: 190, DeltaY: 1000}); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	d.Paint()
	if _, ok := findHit(d, "file45.txt"); !ok {
		t.Fatal("missing scrolled row")
	}
	a.RefreshSide()
	if len(a.side.rows("")) != 0 {
		t.Fatal("stale rows after refresh")
	}
}

func TestCountInvalidation(t *testing.T) {
	a := testApp(t)
	// Counting runs on a timer, which needs a window delivery to reach.
	a.setDelivery(new(vapp.Delivery))
	a.NewFile()
	tb := a.current()
	s := strings.Repeat("word\n", 30000)
	a.setDoc(tb, newEditor(s))
	tb.stats = uiw.CountText(s)
	tb.statsVer = tb.doc.TrackEdits()
	tb.doc.Insert("x")
	a.countStats()
	defer tb.cancelCount()
	if tb.stats != nil || tb.countTimer == nil {
		t.Fatal("old index survived edit")
	}
	timer := tb.countTimer
	a.countStats()
	if tb.countTimer != timer {
		t.Fatal("redraw restarted timer")
	}
	a.setDoc(tb, newEditor("short"))
	if tb.countTimer != nil || tb.stats != nil {
		t.Fatal("replacement retained pending statistics")
	}
}
