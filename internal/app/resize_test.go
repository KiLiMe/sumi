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

func firstWrappedRowBytes(t *testing.T, s *headless.Session, line string) int {
	t.Helper()
	for _, label := range s.Snapshot().Labels {
		if len(label.Runs) > 0 && len(label.Value) > 12 && strings.HasPrefix(line, label.Value) {
			return len(label.Value)
		}
	}
	t.Fatal("no visible editor row")
	return 0
}

func TestOrdinaryWrapFollowsEveryResize(t *testing.T) {
	for _, unit := range []string{"a", "中文", "a中"} {
		t.Run(unit, func(t *testing.T) {
			a := testApp(t)
			a.settings.Wrap = true
			line := strings.Repeat(unit, 240) + "\n"
			const size = 256 << 10
			text := strings.Repeat(line, size/len(line)) + strings.Repeat("a", size%len(line))
			tab := a.place("ordinary.txt", codec.Decoded{Text: text})
			defer tab.cancelCount()
			s := openResizeSession(t, a, 1)
			last := 0
			for _, w := range []int{840, 760, 680, 600, 520} {
				if err := s.Resize(w, 600); err != nil {
					t.Fatal(err)
				}
				n := firstWrappedRowBytes(t, s, line)
				if last != 0 && n >= last {
					t.Fatalf("width %d: first row length %d after %d", w, n, last)
				}
				last = n
			}
		})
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
	for _, tc := range []struct {
		name string
		size int
	}{{"over256KiB", (256 << 10) + 1}, {"oneMiB", 1 << 20}} {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			a.settings.Wrap = true
			line := strings.Repeat("a", 300) + "\n"
			text := strings.Repeat(line, tc.size/len(line)) + strings.Repeat("a", tc.size%len(line))
			tab := a.place("medium.txt", codec.Decoded{Text: text})
			defer tab.cancelCount()
			s := openResizeSession(t, a, 1)
			resize := func(width int) int {
				t.Helper()
				if err := s.Resize(width, 600); err != nil {
					t.Fatal(err)
				}
				return firstWrappedRowBytes(t, s, line)
			}
			advance := func(ms int) {
				t.Helper()
				if err := s.Advance(time.Duration(ms) * time.Millisecond); err != nil {
					t.Fatal(err)
				}
			}
			first := resize(820)
			for _, width := range []int{760, 680, 600} {
				advance(15)
				if got := resize(width); got != first {
					t.Fatalf("early reflow at %d: %v -> %v", width, first, got)
				}
			}
			advance(6)
			second := firstWrappedRowBytes(t, s, line)
			if second >= first {
				t.Fatal("continuous resize starved reflow")
			}
			if got := resize(520); got != second {
				t.Fatal("second burst was not throttled")
			}
			advance(55)
			if firstWrappedRowBytes(t, s, line) >= second {
				t.Fatal("missing final reflow")
			}
		})
	}
}

func TestToolbarResizeReusesBitmaps(t *testing.T) {
	a := testApp(t)
	// The pre-rendered atlas covers 18px. Other sizes use vector paths.
	a.settings.Toolbar.IconSize = 18
	a.settings.Toolbar.Buttons = []string{"newFile", "openFile", "saveFile", "undo", "redo"}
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

func TestWrapReflowWaitsForVerticalDragToStop(t *testing.T) {
	a := testApp(t)
	a.settings.Wrap = true
	text := strings.Repeat(strings.Repeat("a", 96)+"\n", 12000)[:(1<<20)+1]
	tab := a.place("large.txt", codec.Decoded{Text: text})
	defer tab.cancelCount()
	s := openResizeSession(t, a, 1)
	initialScroll := tab.view.Code.MaxScrollY()
	for _, h := range []int{600, 580, 560, 600} {
		if err := s.Resize(520, h); err != nil {
			t.Fatal(err)
		}
		if err := s.Advance(100 * time.Millisecond); err != nil {
			t.Fatal(err)
		}
		if tab.view.Code.MaxScrollY() > initialScroll+100 {
			t.Fatal("reflow during vertical drag")
		}
	}
	if err := s.Advance(100 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if tab.view.Code.MaxScrollY() <= initialScroll+100 {
		t.Fatal("missing reflow after drag")
	}
}
