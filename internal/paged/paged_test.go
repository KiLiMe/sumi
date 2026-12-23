package paged

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"sumi/internal/search"
)

func waitIndex(t *testing.T, doc *Document) Progress {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		p := doc.Progress()
		if p.Done {
			return p
		}
		if time.Now().After(deadline) {
			t.Fatal("index did not finish")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestWindowIndexAndLongLine(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 3000; i++ {
		b.WriteString("line ")
		b.WriteString(strings.Repeat("x", i%40))
		b.WriteByte('\n')
	}
	data := []byte(b.String())
	doc := New(bytes.NewReader(data), int64(len(data)), nil)
	defer doc.Close()
	progress := waitIndex(t, doc)
	if progress.Lines != 3001 || progress.IndexedBytes != int64(len(data)) {
		t.Fatalf("progress %+v", progress)
	}
	lines, err := doc.Window(0, 5, 0, 0)
	if err != nil || len(lines) != 5 || lines[0].Text != "line " {
		t.Fatalf("window %+v err %v", lines, err)
	}
	lines, err = doc.Window(2995, 10, 0, 0)
	if err != nil || len(lines) != 6 || lines[5].Number != 3000 || lines[5].Text != "" {
		t.Fatalf("tail window %+v err %v", lines, err)
	}
	// A long line is clipped around the focused offset.
	long := "start " + strings.Repeat("a", 10000) + " needle " + strings.Repeat("b", 10000) + " end\n"
	doc2 := New(bytes.NewReader([]byte(long)), int64(len(long)), nil)
	defer doc2.Close()
	waitIndex(t, doc2)
	focus := int64(10020)
	lines, err = doc2.Window(0, 1, 0, focus)
	if err != nil || len(lines) != 1 || !lines[0].Clipped || !strings.Contains(lines[0].Text, "needle") || len(lines[0].Text) > MaxLineBytes+4 {
		t.Fatalf("long line %+v err %v", lines, err)
	}
	empty := New(bytes.NewReader(nil), 0, nil)
	defer empty.Close()
	waitIndex(t, empty)
	lines, err = empty.Window(0, 10, 0, 0)
	if err != nil || len(lines) != 1 || lines[0].Number != 0 || lines[0].Text != "" {
		t.Fatalf("empty window %+v err %v", lines, err)
	}
}

func TestPageCacheIsBounded(t *testing.T) {
	line := strings.Repeat("a", 1000) + "\n"
	data := []byte(strings.Repeat(line, 5000))
	doc := New(bytes.NewReader(data), int64(len(data)), nil)
	defer doc.Close()
	waitIndex(t, doc)
	for first := 0; first < 5000; first += 100 {
		if _, err := doc.Window(first, 100, 0, 0); err != nil {
			t.Fatal(err)
		}
		if got := doc.CacheBytes(); got > CachePages*PageSize {
			t.Fatalf("page cache %d exceeds bound", got)
		}
	}
	if doc.CacheBytes() == 0 {
		t.Fatal("window did not use the page cache")
	}
}

func TestLineColAndOffset(t *testing.T) {
	data := []byte("first\n第二行\nthird\n")
	doc := New(bytes.NewReader(data), int64(len(data)), nil)
	defer doc.Close()
	waitIndex(t, doc)
	line, col, start := doc.LineColAt(int64(len("first\n第二")))
	if line != 1 || col != 3 || start != 6 {
		t.Fatalf("line col = %d %d start %d", line, col, start)
	}
	off, gotCol, ok := doc.OffsetAtLineColumn(1, 2)
	if !ok || off != 9 || gotCol != 2 {
		t.Fatalf("offset = %d col %d ok %v", off, gotCol, ok)
	}
}

func TestSearchStreaming(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 5000; i++ {
		b.WriteString("line ")
		if i == 10 || i == 4000 {
			b.WriteString("needle")
		} else {
			b.WriteString("other")
		}
		b.WriteByte('\n')
	}
	data := []byte(b.String())
	doc := New(bytes.NewReader(data), int64(len(data)), nil)
	defer doc.Close()
	waitIndex(t, doc)
	query, err := search.Compile("needle", search.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	m, ok, wrapped, err := doc.Search(ctx, query, 0, true, true)
	if err != nil || !ok || wrapped || m.Line != 10 {
		t.Fatalf("first %+v ok=%v wrapped=%v err=%v", m, ok, wrapped, err)
	}
	m2, ok, wrapped, err := doc.Search(ctx, query, m.End, true, true)
	if err != nil || !ok || wrapped || m2.Line != 4000 {
		t.Fatalf("second %+v ok=%v wrapped=%v err=%v", m2, ok, wrapped, err)
	}
	m3, ok, wrapped, err := doc.Search(ctx, query, m2.End, true, true)
	if err != nil || !ok || !wrapped || m3.Line != 10 {
		t.Fatalf("wrap %+v ok=%v wrapped=%v err=%v", m3, ok, wrapped, err)
	}
	m4, ok, wrapped, err := doc.Search(ctx, query, m2.Start, false, true)
	if err != nil || !ok || wrapped || m4.Line != 10 {
		t.Fatalf("back %+v ok=%v wrapped=%v err=%v", m4, ok, wrapped, err)
	}
}

type memFile struct {
	mu   sync.RWMutex
	data []byte
}

func (f *memFile) ReadAt(p []byte, off int64) (int, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	if off >= int64(len(f.data)) {
		return 0, io.EOF
	}
	n := copy(p, f.data[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (f *memFile) resize(size int, fill func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if size > len(f.data) {
		old := len(f.data)
		f.data = append(f.data, make([]byte, size-old)...)
		if fill != nil {
			fill()
		}
	} else {
		f.data = f.data[:size]
	}
}

func TestSyncAppendAndReset(t *testing.T) {
	src := &memFile{data: []byte("a\nb\n")}
	doc := New(src, int64(len(src.data)), nil)
	defer doc.Close()
	waitIndex(t, doc)
	src.resize(len(src.data)+len("c\n"), nil)
	copy(src.data[len("a\nb\n"):], "c\n")
	doc.Sync(int64(len(src.data)))
	progress := waitIndex(t, doc)
	if progress.Lines != 4 {
		t.Fatalf("appended lines %d", progress.Lines)
	}
	lines, err := doc.Window(2, 2, 0, 0)
	if err != nil || len(lines) != 2 || lines[0].Text != "c" {
		t.Fatalf("appended window %+v err %v", lines, err)
	}
	src.resize(len("x\n"), nil)
	copy(src.data, "x\n")
	doc.Sync(int64(len(src.data)))
	progress = waitIndex(t, doc)
	if progress.Lines != 2 || progress.Size != 2 {
		t.Fatalf("reset progress %+v", progress)
	}
	lines, err = doc.Window(0, 5, 0, 0)
	if err != nil || len(lines) == 0 || lines[0].Text != "x" {
		t.Fatalf("reset window %+v err %v", lines, err)
	}
}
