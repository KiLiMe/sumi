package app

import (
	"strings"
	"testing"
	"time"

	"sumi/internal/codec"
	uiw "sumi/internal/ui"
)

func BenchmarkResize(b *testing.B) {
	for _, tc := range []struct {
		name  string
		lines int
		wrap  bool
	}{{"Empty", 0, false}, {"Small", 2400, false}, {"Large", 100000, false}, {"Wrap", 100000, true}} {
		b.Run(tc.name, func(b *testing.B) {
			a := testApp(b)
			a.settings.Wrap = tc.wrap
			tab := a.place("example.go", codec.Decoded{Text: strings.Repeat("func Hello() { println(\"你好，世界！\") }\n", tc.lines)})
			// Keep background counting out of the resize measurement.
			if len(tab.doc.String()) > uiw.CountLimit {
				tab.stats = uiw.CountText(tab.doc.String())
				tab.statsVer = tab.doc.TrackEdits()
			}
			d := openTest(b, a)
			i := 0
			for b.Loop() {
				i++
				if err := d.Resize(900+i%160, 600+i%90); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestResizeSettlesAtFinalWidth(t *testing.T) {
	a := testApp(t)
	a.settings.Wrap = true
	tab := a.place("sample.txt", codec.Decoded{Text: strings.Repeat(strings.Repeat("a", 96)+"\n", 2000)})
	defer tab.cancelCount()
	d := openTest(t, a)
	before := tab.view.Code.MaxScrollY()
	for _, w := range []int{840, 700, 520} {
		if err := d.Resize(w, 600); err != nil {
			t.Fatal(err)
		}
		if err := d.Advance(30 * time.Millisecond); err != nil {
			t.Fatal(err)
		}
	}
	if got := tab.view.Code.MaxScrollY(); got != before {
		t.Fatalf("unexpected reflow during resize: %v -> %v", before, got)
	}
	if err := d.Advance(70 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if got := tab.view.Code.MaxScrollY(); got <= before {
		t.Fatalf("missing final reflow: %v -> %v", before, got)
	}
	if err := d.Resize(900, 600); err != nil {
		t.Fatal(err)
	}
	if err := d.Advance(100 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if got := tab.view.Code.MaxScrollY(); got != before {
		t.Fatalf("wrong restored layout: %v, want %v", got, before)
	}
}

func TestRestoreUnwrappedEditorUsesLiveWidth(t *testing.T) {
	a := testApp(t)
	a.settings.Wrap = false
	row := `{"message":"` + strings.Repeat("x", 1024) + `"}` + "\n"
	tab := a.place("events.jsonl", codec.Decoded{Text: strings.Repeat(row, 203)})
	defer tab.cancelCount()
	d := openTest(t, a)
	resize := func(w, h int) {
		t.Helper()
		if err := d.Resize(w, h); err != nil {
			t.Fatal(err)
		}
	}
	resize(1920, 1040)
	if err := d.Advance(100 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	code := &tab.view.Code
	code.SetScrollY(2700)
	if err := d.Paint(); err != nil {
		t.Fatal(err)
	}
	y, wide := code.ScrollY(), code.MaxScrollX()
	resize(1100, 760)
	if delta := code.MaxScrollX() - wide; delta != 820 {
		t.Fatalf("first restored frame: horizontal range grew by %v, want 820", delta)
	}
	if y == 0 || code.ScrollY() != y {
		t.Fatalf("scroll changed from %v to %v", y, code.ScrollY())
	}
	rows := 0
	for _, label := range d.Snapshot().Labels {
		if len(label.Runs) > 0 && len(label.Value) > 20 && label.Bounds.Y > 100 && label.Bounds.Y < 700 {
			rows++
		}
	}
	if rows < 15 {
		t.Fatalf("only %d body rows after restore", rows)
	}
}
