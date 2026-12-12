package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// The benchmarks here are what the plan's "大文件" item was checked against:
// they say a 20 MB text draws, types and counts like a 1 MB one, so the item
// is about the numbers being flat rather than about a slow path to fix. Run
// them with `go test ./internal/app -bench Large -benchtime 20x`.

// bigText is a text of about size bytes, one line per 60 characters: the
// shape of a log or a data dump, which is what a large file usually is.
func bigText(size int) string {
	var b strings.Builder
	b.Grow(size + 128)
	line := strings.Repeat("0123456789abcdef", 3) + "word\n"
	for b.Len() < size {
		b.WriteString(line)
	}
	return b.String()
}

// frameTester draws a frame of a view holding st, in memory.
func frameTester(st *editor.State) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			editor.View(c, st).Grow(1).FillWidth()
		})
	}, 1200, 800)
}

// BenchmarkLargeFrame is what a frame costs with a text of each size in it:
// flat, since only the lines in view are laid out (≈0.5 ms at 1200x800).
func BenchmarkLargeFrame(b *testing.B) {
	for _, mb := range []int{1, 10, 20} {
		b.Run(fmt.Sprintf("%dMB", mb), func(b *testing.B) {
			st := &editor.State{Buffer: editor.NewBuffer(bigText(mb << 20))}
			t := frameTester(st)
			t.Frame() // lays out the lines in view
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				t.Frame()
			}
		})
	}
}

// BenchmarkLargeEdit is a keystroke in the middle of a large text: the edit in
// the buffer plus the frame after it (≈1 ms, of which the frame is half).
func BenchmarkLargeEdit(b *testing.B) {
	for _, mb := range []int{1, 10, 20} {
		b.Run(fmt.Sprintf("%dMB", mb), func(b *testing.B) {
			text := bigText(mb << 20)
			st := &editor.State{Buffer: editor.NewBuffer(text)}
			t := frameTester(st)
			mid := len(text) / 2
			st.SetSelections(editor.Selection{Anchor: mid, Head: mid})
			t.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				st.Buffer.Edit(editor.Edit{Start: mid + i, End: mid + i, Text: "x"})
				t.Frame()
			}
		})
	}
}

// BenchmarkLargeScrollToEnd jumps to the last byte of a 20 MB text, as
// Ctrl+End does: the text is built, laid out, then jumped to.
func BenchmarkLargeScrollToEnd(b *testing.B) {
	text := bigText(20 << 20)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		st := &editor.State{Buffer: editor.NewBuffer(text)}
		t := frameTester(st)
		t.Frame()
		st.SetSelections(editor.Selection{Anchor: len(text), Head: len(text)})
		t.Frame()
	}
}

// BenchmarkLargeOpen is the way in of a large file: reading and decoding it
// (off the thread that draws, since it is past loadLimit) and then filling the
// tab, which is the one part on that thread (≈34 ms for 20 MB, two frames).
func BenchmarkLargeOpen(b *testing.B) {
	if testing.Short() {
		b.Skip("writes a 20 MB file")
	}
	path := filepath.Join(b.TempDir(), "big.log")
	for _, mb := range []int{10, 20} {
		b.Run(fmt.Sprintf("%dMB", mb), func(b *testing.B) {
			text := bigText(mb << 20)
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				b.Fatalf("WriteFile: %v", err)
			}
			b.Run("read", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if _, err := sys.ReadText(path); err != nil {
						b.Fatalf("ReadText: %v", err)
					}
				}
			})
			doc, err := sys.ReadText(path)
			if err != nil {
				b.Fatalf("ReadText: %v", err)
			}
			b.Run("fill", func(b *testing.B) {
				st := &editor.State{Buffer: editor.NewBuffer("")}
				for i := 0; i < b.N; i++ {
					st.Buffer.Reset(doc.Text)
					st.Buffer.SetLanguage(editor.LanguageForText(path, doc.Text))
					_ = st.Buffer.LineEnding()
				}
			})
			b.Run("count", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					uiw.CountText(doc.Text)
				}
			})
		})
	}
}

// BenchmarkLargeOneLine is the other bad shape: one 20 MB line, the minified
// script the long-line limits are about. No scheme is given to it, so a frame
// lays out only what is in view (≈0.5 ms) and a keystroke does not walk the
// line; longestLine is the one scan the open pays for the decision.
func BenchmarkLargeOneLine(b *testing.B) {
	text := strings.Repeat("a", 20<<20)
	b.Run("longestLine", func(b *testing.B) {
		buf := editor.NewBuffer(text)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			longestLine(buf)
		}
	})
	b.Run("frame", func(b *testing.B) {
		st := &editor.State{Buffer: editor.NewBuffer(text)}
		t := frameTester(st)
		t.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			t.Frame()
		}
	})
}
