package app

import (
	"slices"
	"strings"
	"testing"
	"time"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/headless"
	vui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	uiw "sumi/internal/ui"
)

func BenchmarkResize(b *testing.B) {
	for _, tc := range []struct {
		name  string
		lines int
		wrap  bool
	}{{"Empty", 0, false}, {"Small", 2400, false}, {"Large", 100000, false}, {"WrapMedium", 2400, true}, {"Wrap", 100000, true}} {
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

func openResizeSession(t *testing.T, a *App, scale float64) *headless.Session {
	t.Helper()
	a.theme = uiw.Theme(a.settings.Theme, false)
	a.invalid = new(vapp.Invalidator)
	page := vui.NewPage(vui.PageConfig{View: a.page, Theme: &a.theme})
	cfg := a.mainWindowConfig()
	cfg.Width, cfg.Height = 900, 600
	s, err := headless.Open(desktop.Configure(page, cfg), nil, headless.Options{Scale: scale})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestMediumWrapResizeBurst(t *testing.T) {
	a := testApp(t)
	a.settings.Wrap = true
	tab := a.place("medium.txt", codec.Decoded{Text: strings.Repeat(strings.Repeat("a", 180)+"\n", 600)})
	defer tab.cancelCount()
	d := openResizeSession(t, a, 1)
	resize := func(w int) {
		t.Helper()
		if err := d.Resize(w, 600); err != nil {
			t.Fatal(err)
		}
	}
	advance := func(ms int) {
		t.Helper()
		if err := d.Advance(time.Duration(ms) * time.Millisecond); err != nil {
			t.Fatal(err)
		}
	}
	code := &tab.view.Code
	initial := code.MaxScrollY()
	resize(600)
	first := code.MaxScrollY()
	if first <= initial {
		t.Fatalf("single resize did not reflow: %v -> %v", initial, first)
	}
	for _, w := range []int{560, 500, 440, 380} {
		advance(25)
		resize(w)
		if got := code.MaxScrollY(); got != first {
			t.Fatalf("reflow at width %d during drag: %v -> %v", w, first, got)
		}
	}
	advance(90)
	if got := code.MaxScrollY(); got <= first {
		t.Fatalf("missing final reflow: %v -> %v", first, got)
	}
	resize(900)
	if got := code.MaxScrollY(); got != initial {
		t.Fatalf("restored layout: %v, want %v", got, initial)
	}
}

func TestToolbarResizeReusesBitmaps(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	s := openResizeSession(t, a, 1.25)
	ids := func(resized bool) []uint64 {
		var ids []uint64
		for _, l := range s.Snapshot().Labels {
			if l.BitmapID != 0 {
				if resized && l.BitmapUpload {
					t.Fatalf("unchanged bitmap %d requested upload", l.BitmapID)
				}
				ids = append(ids, l.BitmapID)
			}
		}
		return ids
	}
	before := ids(false)
	if len(before) == 0 {
		t.Fatal("no toolbar bitmaps")
	}
	for _, w := range []int{720, 840, 900} {
		if err := s.Resize(w, 600); err != nil {
			t.Fatal(err)
		}
		if after := ids(true); !slices.Equal(before, after) {
			t.Fatalf("bitmap identities changed on resize: %v -> %v", before, after)
		}
	}
	for _, hit := range s.Snapshot().Hits {
		if strings.HasPrefix(hit.Label, i18n.T("newFile")) {
			b := hit.Bounds
			if err := s.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
				t.Fatal(err)
			}
			if len(a.tabs) != 2 {
				t.Fatalf("new file produced %d tabs", len(a.tabs))
			}
			return
		}
	}
	t.Fatal("missing toolbar button")
}
