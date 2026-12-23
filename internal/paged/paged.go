// Package paged reads a large text file through a bounded page cache and a
// sparse background line index. It holds no full copy of the file: the viewer
// asks for one window of lines at a time, and search walks the file through
// the same reader interface.
package paged

import (
	"bytes"
	"container/list"
	"context"
	"errors"
	"io"
	"sort"
	"sync"
	"time"
	"unicode/utf8"

	"sumi/internal/search"
)

const (
	// PageSize and CachePages bound resident file bytes to 4 MiB.
	PageSize   = 128 << 10
	CachePages = 32
	// LineStride is how often a line start is recorded; between checkpoints a
	// line position is found by scanning at most this many lines.
	LineStride = 1024
	// MaxLineBytes is how much of one line the viewer materializes.
	MaxLineBytes = 4096
	// MaxWindow is the most lines one window request answers.
	MaxWindow = 400
	// maxSearchLine bounds the text one line contributes to a search match.
	maxSearchLine = 4 << 20
)

var ErrClosed = errors.New("paged file is closed")

type Progress struct {
	Size         int64
	IndexedBytes int64
	Lines        int
	Done         bool
	Err          error
}

type Line struct {
	Number        int // 0-based
	Offset        int64
	EndOffset     int64 // excludes the line ending
	DisplayOffset int64
	Text          string
	Clipped       bool
}

type Match struct {
	Line      int
	LineStart int64
	Start     int64 // absolute byte offset
	End       int64
	Column    int // byte offset within the line
}

type checkpoint struct {
	line   int
	offset int64
}

type cachedPage struct {
	offset int64
	data   []byte
}

type Document struct {
	src  io.ReaderAt
	size int64
	wake func()

	mu          sync.RWMutex
	gen         uint64
	progress    Progress
	checkpoints []checkpoint

	ctx    context.Context
	cancel context.CancelFunc

	cacheMu sync.Mutex
	pages   map[int64]*list.Element
	lru     list.List
}

func New(src io.ReaderAt, size int64, wake func()) *Document {
	d := &Document{
		src: src, size: size, wake: wake,
		progress:    Progress{Size: size, Lines: 1},
		checkpoints: []checkpoint{{line: 0, offset: 0}},
		pages:       make(map[int64]*list.Element),
	}
	d.startIndex(0, 0, size)
	return d
}

func (d *Document) Close() {
	d.mu.Lock()
	if d.cancel != nil {
		d.cancel()
	}
	d.gen++
	d.mu.Unlock()
}

func (d *Document) Progress() Progress {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.progress
}

// CacheBytes reports the resident page cache, bounded by CachePages*PageSize.
func (d *Document) CacheBytes() int {
	d.cacheMu.Lock()
	defer d.cacheMu.Unlock()
	return len(d.pages) * PageSize
}

func (d *Document) currentSize() int64 {
	d.mu.RLock()
	size := d.size
	d.mu.RUnlock()
	return size
}

func (d *Document) startIndex(start int64, lineNumber int, size int64) {
	d.mu.Lock()
	d.gen++
	gen := d.gen
	if d.cancel != nil {
		d.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.ctx, d.cancel = ctx, cancel
	d.mu.Unlock()
	go d.index(ctx, gen, start, lineNumber, size)
}

// Reset drops the index and cache and starts over, for a file that shrank or
// was replaced rather than appended to.
func (d *Document) Reset(size int64) {
	d.mu.Lock()
	d.size = size
	d.progress = Progress{Size: size, Lines: 1}
	d.checkpoints = []checkpoint{{line: 0, offset: 0}}
	d.mu.Unlock()
	d.clearCache()
	d.startIndex(0, 0, size)
}

// Extend keeps the existing index and resumes it at the previous end when the
// file only grew, as a followed log does. Any other change resets it.
func (d *Document) Sync(newSize int64) {
	d.mu.RLock()
	progress := d.progress
	d.mu.RUnlock()
	if newSize == progress.Size {
		return
	}
	if newSize > progress.Size && progress.Done && progress.Err == nil {
		d.mu.Lock()
		d.size = newSize
		d.progress.Size = newSize
		d.progress.Done = false
		lines := progress.Lines
		d.mu.Unlock()
		d.clearCache()
		d.startIndex(progress.Size, lines-1, newSize)
		return
	}
	d.Reset(newSize)
}

func (d *Document) clearCache() {
	d.cacheMu.Lock()
	clear(d.pages)
	d.lru.Init()
	d.cacheMu.Unlock()
}

func (d *Document) index(ctx context.Context, gen uint64, start int64, lineNumber int, size int64) {
	buffer := make([]byte, PageSize)
	offset := start
	lastWake := time.Time{}
	for offset < size {
		if ctx.Err() != nil {
			return
		}
		length := int(min(int64(len(buffer)), size-offset))
		n, err := d.src.ReadAt(buffer[:length], offset)
		if n > 0 {
			for pos := 0; pos < n; {
				at := bytes.IndexByte(buffer[pos:n], '\n')
				if at < 0 {
					break
				}
				lineNumber++
				newline := offset + int64(pos+at)
				if lineNumber%LineStride == 0 {
					d.mu.Lock()
					if d.gen == gen {
						d.checkpoints = append(d.checkpoints, checkpoint{line: lineNumber, offset: newline + 1})
					}
					d.mu.Unlock()
				}
				pos += at + 1
			}
			offset += int64(n)
			d.mu.Lock()
			if d.gen == gen {
				d.progress.IndexedBytes = offset
				d.progress.Lines = lineNumber + 1
			}
			d.mu.Unlock()
			if d.wake != nil && time.Since(lastWake) >= 50*time.Millisecond {
				lastWake = time.Now()
				d.wake()
			}
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			d.mu.Lock()
			if d.gen == gen {
				d.progress.Err = err
				d.progress.Done = true
			}
			d.mu.Unlock()
			if d.wake != nil {
				d.wake()
			}
			return
		}
		if n == 0 {
			break
		}
	}
	d.mu.Lock()
	if d.gen == gen {
		d.progress.Size = size
		d.progress.IndexedBytes = size
		d.progress.Lines = lineNumber + 1
		d.progress.Done = true
	}
	d.mu.Unlock()
	if d.wake != nil {
		d.wake()
	}
}

func (d *Document) page(offset int64) ([]byte, error) {
	base := offset / PageSize * PageSize
	d.cacheMu.Lock()
	defer d.cacheMu.Unlock()
	if hit := d.pages[base]; hit != nil {
		d.lru.MoveToFront(hit)
		data := hit.Value.(cachedPage).data
		start := offset - base
		if start >= int64(len(data)) {
			return nil, io.ErrUnexpectedEOF
		}
		return data[start:], nil
	}
	size := d.currentSize()
	if base >= size {
		return nil, io.EOF
	}
	length := int(min(int64(PageSize), size-base))
	data := make([]byte, length)
	n, err := d.src.ReadAt(data, base)
	if err != nil && err != io.EOF {
		return nil, err
	}
	data = data[:n]
	if len(d.pages) >= CachePages {
		oldest := d.lru.Back()
		page := oldest.Value.(cachedPage)
		delete(d.pages, page.offset)
		d.lru.Remove(oldest)
	}
	d.pages[base] = d.lru.PushFront(cachedPage{offset: base, data: data})
	start := offset - base
	if start >= int64(len(data)) {
		return nil, io.ErrUnexpectedEOF
	}
	return data[start:], nil
}

func (d *Document) readRange(offset, length int64) ([]byte, error) {
	if length <= 0 {
		return nil, nil
	}
	out := make([]byte, 0, length)
	for int64(len(out)) < length {
		chunk, err := d.page(offset + int64(len(out)))
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		want := min(length-int64(len(out)), int64(len(chunk)))
		out = append(out, chunk[:want]...)
	}
	return out, nil
}

func (d *Document) byteAt(offset int64) (byte, error) {
	chunk, err := d.page(offset)
	if err != nil {
		return 0, err
	}
	return chunk[0], nil
}

// lineBounds finds the content end and the next line start from start.
func (d *Document) lineBounds(start int64) (end, next int64, err error) {
	size := d.currentSize()
	pos := start
	for pos < size {
		chunk, err := d.page(pos)
		if err != nil {
			if err == io.EOF {
				break
			}
			return 0, 0, err
		}
		if at := bytes.IndexByte(chunk, '\n'); at >= 0 {
			end = pos + int64(at)
			next = end + 1
			if end > start {
				if b, err := d.byteAt(end - 1); err == nil && b == '\r' {
					end--
				}
			}
			return end, next, nil
		}
		pos += int64(len(chunk))
	}
	return size, size, nil
}

func (d *Document) lineStart(line int) (int64, bool) {
	if line < 0 {
		return 0, false
	}
	if line == 0 {
		return 0, true
	}
	d.mu.RLock()
	progress := d.progress
	points := d.checkpoints
	d.mu.RUnlock()
	if line >= progress.Lines {
		return 0, false
	}
	index := sort.Search(len(points), func(i int) bool { return points[i].line > line }) - 1
	if index < 0 {
		index = 0
	}
	start := points[index].offset
	current := points[index].line
	for current < line {
		end, next, err := d.lineBounds(start)
		if err != nil || next <= end {
			return 0, false
		}
		start = next
		current++
	}
	return start, true
}

// LineStart returns the byte offset where a 0-based line starts.
func (d *Document) LineStart(line int) (int64, bool) { return d.lineStart(line) }

// Window returns up to count lines starting at first. A long line is clipped
// to MaxLineBytes around focusOffset when it is the focused line.
func (d *Document) Window(first, count, focusLine int, focusOffset int64) ([]Line, error) {
	progress := d.Progress()
	if count <= 0 || first < 0 || first > 0 && first >= progress.Lines {
		return nil, progress.Err
	}
	count = min(count, MaxWindow)
	start, ok := d.lineStart(first)
	if !ok {
		return nil, nil
	}
	lines := make([]Line, 0, count)
	size := d.currentSize()
	for line := first; line < first+count && start <= size; line++ {
		end, next, err := d.lineBounds(start)
		if err != nil {
			return nil, err
		}
		shown, length := start, min(int64(MaxLineBytes), end-start)
		if line == focusLine && focusOffset > start && focusOffset < end && end-start > MaxLineBytes {
			shown = min(max(start, focusOffset-MaxLineBytes/2), end-length)
		}
		value := []byte(nil)
		if length > 0 {
			value, err = d.readRange(shown, length)
			if err != nil {
				return nil, err
			}
			for len(value) > 0 && !utf8.RuneStart(value[0]) {
				shown++
				value = value[1:]
			}
			for tail := max(0, len(value)-utf8.UTFMax+1); tail < len(value); {
				if !utf8.FullRune(value[tail:]) {
					value = value[:tail]
					break
				}
				_, width := utf8.DecodeRune(value[tail:])
				tail += width
			}
		}
		lines = append(lines, Line{
			Number: line, Offset: start, EndOffset: end, DisplayOffset: shown,
			Text: string(value), Clipped: shown != start || shown+int64(len(value)) < end,
		})
		if next <= end {
			break
		}
		start = next
	}
	return lines, nil
}

// LineColAt maps an absolute byte offset to a 0-based line and 1-based column.
func (d *Document) LineColAt(offset int64) (line, column int, lineStart int64) {
	size := d.currentSize()
	offset = max(0, min(offset, size))
	d.mu.RLock()
	points := d.checkpoints
	d.mu.RUnlock()
	index := sort.Search(len(points), func(i int) bool { return points[i].offset > offset }) - 1
	if index < 0 {
		index = 0
	}
	start, line := points[index].offset, points[index].line
	pos := start
	for pos < offset {
		chunk, err := d.page(pos)
		if err != nil {
			break
		}
		limit := min(int64(len(chunk)), offset-pos)
		if at := bytes.IndexByte(chunk[:limit], '\n'); at >= 0 {
			line++
			pos += int64(at + 1)
			start = pos
			continue
		}
		pos += limit
	}
	length := offset - start
	var runes int
	if length > 0 {
		if data, err := d.readRange(start, length); err == nil {
			runes = utf8.RuneCount(data)
		}
	}
	return line, runes + 1, start
}

// OffsetAtLineColumn resolves a 0-based line and 1-based column to a byte
// offset, clamping the column to the line's end.
func (d *Document) OffsetAtLineColumn(line, column int) (int64, int, bool) {
	start, ok := d.lineStart(line)
	if !ok {
		return 0, 0, false
	}
	end, _, err := d.lineBounds(start)
	if err != nil {
		return 0, 0, false
	}
	length := min(end-start, maxSearchLine)
	data, err := d.readRange(start, length)
	if err != nil {
		return 0, 0, false
	}
	col := 1
	pos := 0
	for pos < len(data) && col < max(column, 1) {
		_, size := utf8.DecodeRune(data[pos:])
		if size <= 0 {
			break
		}
		pos += size
		col++
	}
	return start + int64(pos), col, true
}

// Search walks lines through the reader, never materializing the file, and
// returns the next match in the requested direction. A pattern matches within
// one line; multiline matches are not part of the paged viewer's contract.
func (d *Document) Search(ctx context.Context, query *search.Query, start int64, forward, wrap bool) (Match, bool, bool, error) {
	if query == nil || query.Empty() {
		return Match{}, false, false, nil
	}
	size := d.currentSize()
	start = max(0, min(start, size))
	if forward {
		match, ok, err := d.searchForward(ctx, query, start, size)
		if err != nil || ok {
			return match, ok, false, err
		}
		if wrap && start > 0 {
			match, ok, err = d.searchForward(ctx, query, 0, start)
			return match, ok, ok, err
		}
		return Match{}, false, false, nil
	}
	match, ok, err := d.searchBackward(ctx, query, start)
	if err != nil || ok {
		return match, ok, false, err
	}
	if wrap && start < size {
		match, ok, err = d.searchLast(ctx, query)
		return match, ok, ok, err
	}
	return Match{}, false, false, nil
}

func (d *Document) searchForward(ctx context.Context, query *search.Query, from, limit int64) (Match, bool, error) {
	line, _, lineStart := d.LineColAt(from)
	for {
		if err := ctx.Err(); err != nil {
			return Match{}, false, ErrClosed
		}
		end, next, err := d.lineBounds(lineStart)
		if err != nil {
			return Match{}, false, err
		}
		if lineStart >= limit {
			return Match{}, false, nil
		}
		textEnd := min(end, limit)
		length := min(textEnd-lineStart, maxSearchLine)
		data, err := d.readRange(lineStart, length)
		if err != nil {
			return Match{}, false, err
		}
		textValue := string(data)
		scopeStart := 0
		if from > lineStart {
			scopeStart = int(min(from-lineStart, int64(len(textValue))))
		}
		if scopeStart < len(textValue) || scopeStart == 0 {
			matches, _ := query.MatchesInRange(nil, textValue, search.Match{Start: scopeStart, End: len(textValue)}, 1)
			for _, m := range matches {
				absolute := lineStart + int64(m.Start)
				if absolute >= from && absolute < limit {
					return Match{Line: line, LineStart: lineStart, Start: absolute, End: absolute + int64(m.End-m.Start), Column: m.Start}, true, nil
				}
			}
		}
		if next <= end || next >= limit {
			return Match{}, false, nil
		}
		lineStart = next
		line++
	}
}

func (d *Document) searchBackward(ctx context.Context, query *search.Query, from int64) (Match, bool, error) {
	if from <= 0 {
		return Match{}, false, nil
	}
	line, _, _ := d.LineColAt(from - 1)
	for line >= 0 {
		if err := ctx.Err(); err != nil {
			return Match{}, false, ErrClosed
		}
		d.mu.RLock()
		points := d.checkpoints
		d.mu.RUnlock()
		index := sort.Search(len(points), func(i int) bool { return points[i].line > line }) - 1
		if index < 0 {
			index = 0
		}
		cp := points[index]
		start := cp.offset
		current := cp.line
		var last Match
		found := false
		for current <= line {
			end, next, err := d.lineBounds(start)
			if err != nil {
				return Match{}, false, err
			}
			if start >= from {
				break
			}
			textEnd := min(end, from)
			length := min(textEnd-start, maxSearchLine)
			if length > 0 {
				data, err := d.readRange(start, length)
				if err != nil {
					return Match{}, false, err
				}
				textValue := string(data)
				matches, _ := query.Matches(nil, textValue, 0)
				for _, m := range matches {
					absolute := start + int64(m.Start)
					if absolute < from {
						last = Match{Line: current, LineStart: start, Start: absolute, End: absolute + int64(m.End-m.Start), Column: m.Start}
						found = true
					}
				}
			}
			if next <= end {
				break
			}
			start = next
			current++
		}
		if found {
			return last, true, nil
		}
		if cp.line == 0 {
			break
		}
		line = cp.line - 1
	}
	return Match{}, false, nil
}

func (d *Document) searchLast(ctx context.Context, query *search.Query) (Match, bool, error) {
	size := d.currentSize()
	var last Match
	found := false
	line, _, lineStart := d.LineColAt(0)
	for lineStart < size {
		if err := ctx.Err(); err != nil {
			return Match{}, false, ErrClosed
		}
		end, next, err := d.lineBounds(lineStart)
		if err != nil {
			return Match{}, false, err
		}
		length := min(end-lineStart, maxSearchLine)
		if length > 0 {
			data, err := d.readRange(lineStart, length)
			if err != nil {
				return Match{}, false, err
			}
			if matches, _ := query.Matches(nil, string(data), 0); len(matches) > 0 {
				m := matches[len(matches)-1]
				absolute := lineStart + int64(m.Start)
				last = Match{Line: line, LineStart: lineStart, Start: absolute, End: absolute + int64(m.End-m.Start), Column: m.Start}
				found = true
			}
		}
		if next <= end {
			break
		}
		lineStart = next
		line++
	}
	return last, found, nil
}
