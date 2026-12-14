package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"

	"sumi/internal/codec"
	"sumi/internal/store"
	"sumi/internal/sys"
)

func TestDraftAmbiguousBytes(t *testing.T) {
	noRealSettings(t)
	a, tb := aChangedTab(t, t.TempDir())
	tb.enc = codec.GB18030
	tb.buf.Set("茅")
	a.writeDraft(tb)
	b := &App{settings: store.Default()}
	b.loadDrafts()
	if b.restoreDrafts() != 1 || b.current().buf.String() != "茅" {
		t.Fatalf("restored %q", b.current().buf.String())
	}
}

func TestReloadExternalReplacement(t *testing.T) {
	for _, kind := range []string{"binary", "large", "missing", "limit"} {
		t.Run(kind, func(t *testing.T) {
			noRealSettings(t)
			a, tb := aChangedTab(t, t.TempDir())
			text, stamp := tb.buf.String(), tb.stamp
			a.reading = true
			asked := false
			a.dialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
				asked = true
				return mygo.MessageResult{Button: 1}, nil
			}
			var err error
			switch kind {
			case "binary":
				err = os.WriteFile(tb.path, []byte("x\x00y"), 0600)
			case "missing":
				err = os.Remove(tb.path)
			case "large":
				err = os.WriteFile(tb.path, []byte(strings.Repeat("a\n", loadLimit/2+1)), 0600)
			case "limit":
				err = os.Truncate(tb.path, maxOpenBytes+1)
			}
			if err != nil {
				t.Fatal(err)
			}
			a.reload(tb)
			if tb.buf.String() != text || tb.stamp != stamp || !tb.modified() || asked != (kind == "binary") || (len(a.pending) == 1) != (kind == "large") {
				t.Fatal("reload lost changes or bypassed checks")
			}
		})
	}
}

func BenchmarkDraftBatch(b *testing.B) {
	for _, count := range []int{1, 8} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			b.Setenv("XDG_CONFIG_HOME", b.TempDir())
			b.Setenv("AppData", b.TempDir())
			a := &App{settings: store.Default()}
			for range count {
				a.NewFile()
				a.current().buf.Set(strings.Repeat("note\n", 20000))
			}
			for b.Loop() {
				for _, tb := range a.tabs {
					tb.draftCopy = 0
					tb.draftSeen = tb.buf.Version()
					tb.draftIdleAt = time.Now().Add(-draftIdle)
				}
				a.trackDrafts()
			}
		})
	}
}

func BenchmarkListMixed(b *testing.B) {
	dir := b.TempDir()
	for i := range 10000 {
		p := filepath.Join(dir, fmt.Sprintf("%s资料%d", []string{"Ab", "ab", "Z", "中"}[i%4], i))
		if err := os.WriteFile(p, nil, 0600); err != nil {
			b.Fatal(err)
		}
	}
	for b.Loop() {
		if _, err := sys.ListDir(dir); err != nil {
			b.Fatal(err)
		}
	}
}

func TestQueuedReloadResult(t *testing.T) {
	for _, action := range []string{"edit", "close", "error", "success", "replace"} {
		t.Run(action, func(t *testing.T) {
			noRealSettings(t)
			a, tb := aChangedTab(t, t.TempDir())
			stamp := tb.stamp
			text := tb.buf.String()
			a.reading = true
			if err := os.Truncate(tb.path, loadLimit+1); err != nil {
				t.Fatal(err)
			}
			a.dialog = func(mygo.MessageOptions) (mygo.MessageResult, error) { return mygo.MessageResult{Button: 0}, nil }
			a.reload(tb)
			a.reading = false
			r, ok := a.nextRead()
			if !ok || !r.reload {
				t.Fatal("no queued reload")
			}
			var err error
			switch action {
			case "edit":
				text = "later"
				tb.buf.Set(text)
			case "close":
				a.CloseTab(0)
			case "error":
				err = os.ErrNotExist
			case "replace":
				if err := os.Truncate(tb.path, 8); err != nil {
					t.Fatal(err)
				}
			}
			a.finishRead(r, codec.Decoded{Text: "new\r\n", Encoding: codec.GB18030}, err)
			if a.reading {
				t.Fatal("reader stuck")
			}
			if action == "success" {
				if tb.modified() || tb.stamp != r.disk || tb.ending != "\r\n" || tb.enc != codec.GB18030 {
					t.Fatal("reload metadata lost")
				}
				return
			}
			if action == "close" {
				if a.isOpen(tb) {
					t.Fatal("tab reopened")
				}
				return
			}
			if !a.isOpen(tb) || tb.reloading || tb.buf.String() != text || !tb.modified() || tb.stamp != stamp {
				t.Fatal("stale result replaced edits")
			}
		})
	}
}
