package app

import (
	"strings"
	"testing"
	"time"

	"sumi/internal/codec"
	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

// TestMaybeCountWaitsForALargeText: a text small enough is counted as the bar
// draws, so its tab keeps no count; a larger one is counted off the thread
// that draws, once, per version of the text.
func TestMaybeCountWaitsForALargeText(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	small := a.newTab("", "small", codec.Decoded{Text: "one two\n"})
	big := a.newTab("", "big", codec.Decoded{Text: strings.Repeat("word word\n", uiw.CountLimit/10)})
	a.tabs = []*tab{small, big}

	a.maybeCount(small)
	if small.stats != nil || small.counting != 0 {
		t.Error("a small text was counted in the background")
	}
	a.maybeCount(big)
	if big.counting != big.buf.Version() {
		t.Fatalf("the count is of version %d, want %d", big.counting, big.buf.Version())
	}
	// Asking again while the same text waits starts no second count.
	ver := big.counting
	a.maybeCount(big)
	if big.counting != ver {
		t.Errorf("the count of the same text was started again (%d)", big.counting)
	}
}

// TestCountedStatsReachTheBar: the numbers of the count are handed to the view
// with the tab, and the count of a text that moved on is not shown as if it
// were the text's.
func TestCountedStatsReachTheBar(t *testing.T) {
	noRealSettings(t)
	a := &App{settings: store.Default()}
	lines := uiw.CountLimit/8 + 100 // past the size the bar counts itself
	t0 := a.newTab("", "big", codec.Decoded{Text: strings.Repeat("one two\n", lines)})
	a.tabs = []*tab{t0}
	t0.stats = uiw.CountText(t0.buf.String())
	t0.statsVer = t0.buf.Version()

	s := a.state()
	if s.Tabs[0].Stats == nil {
		t.Fatal("the view was handed no count")
	}
	if got, want := s.Tabs[0].Stats.Words, lines*2; got != want {
		t.Errorf("the count says %d words, want %d", got, want)
	}
}

// TestCountDelayGrowsWithTheText: a walk of a large text waits longer, since
// it costs more and would come back between keystrokes.
func TestCountDelayGrowsWithTheText(t *testing.T) {
	cases := []struct {
		size int
		want time.Duration
	}{
		{0, 250 * time.Millisecond},
		{4 << 20, 250 * time.Millisecond},
		{8 << 20, 750 * time.Millisecond},
		{20 << 20, 250*time.Millisecond + 4*500*time.Millisecond},
		{400 << 20, 3 * time.Second},
	}
	for _, c := range cases {
		if got := countDelayFor(c.size); got != c.want {
			t.Errorf("a text of %d bytes waits %v, want %v", c.size, got, c.want)
		}
	}
}
