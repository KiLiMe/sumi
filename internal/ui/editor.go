package ui

import (
	"time"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/codeeditor"
	"github.com/vivaui/viva/window"

	"sumi/internal/folding"
	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/search"
)

// editorView declares the editor of the tab in front: its text, selection,
// caret, options and syntax colors come from the tab the app keeps.
func editorView(m *Model, s State, tab Tab, acts Actions) {
	if tab.Paged != nil && tab.PagedSurface != nil {
		pagedEditorView(m, s, tab, acts)
		return
	}
	if tab.View == nil || tab.Doc == nil {
		return
	}
	tab.View.Document = tab.Doc
	snap := &tab.View.Snapshot
	tab.Surface.suggestion = tab.Suggestion
	snap.Wrap = tab.Wrap
	snap.LineNumbers = tab.LineNumbers
	snap.FoldedLines = tab.FoldedLines
	snap.FoldMarkers = tab.FoldMarkers
	tab.Surface.foldLines = tab.FoldLines
	configureGutter(snap)
	tab.Surface.bookmarks = tab.Bookmarks
	tab.Surface.setGuides(tab.Guides, tab.Ending)
	snap.ShowWhitespace = tab.ShowWhitespace
	snap.FontSize = tab.FontSize
	snap.TabWidth = tab.TabSize
	snap.Language = tab.Language
	if tab.Unlit {
		snap.Language = ""
	}
	tab.Surface.setINISections(snap.Language, tab.Doc.String())
	if tab.FontFamily != "" {
		snap.MonoFace = gfx.MonoFamily(tab.FontFamily)
	} else {
		snap.MonoFace = gfx.MonoSystem
	}
	snap.ReadOnly = tab.ReadOnly
	// EditorSurface replaces these placeholders with the control's own part
	// identities; zero leaves CodeEditor's scrollbars disabled.
	snap.ScrollbarID = gfx.Item(1)
	snap.HorizontalScrollbarID = gfx.Item(2)
	snap.ShowCaret = true
	snap.CurrentLine = true
	snap.MatchBrackets = true
	snap.Highlight = m.highlight
	if s.SyntaxStyles != nil {
		snap.Highlight = s.SyntaxStyles.highlight
	}
	snap.CurrentMark = search.Match{}
	snap.Marks = nil
	if tab.Find != nil && tab.Find.Open {
		snap.Marks = tab.Find.Session.Matches()
		sel := tab.Doc.Selection()
		start, end := tab.Doc.ByteOffset(sel.Start), tab.Doc.ByteOffset(sel.End)
		if index := search.Index(snap.Marks, start, end); index >= 0 {
			snap.CurrentMark = snap.Marks[index]
		}
	} else if !s.HideOccurrences {
		snap.Marks = tab.Surface.occurrences.matches(tab.Doc)
	}

	view := tab.Surface.Box().Fill().Grow(1)
	if s.FocusToken != m.lastFocusToken || !m.hasFocusToken || m.focusPending {
		view = view.RequestFocus()
		m.lastFocusToken = s.FocusToken
		m.hasFocusToken = true
		m.focusPending = false
	}
	ui.ContextMenu(view, func(menu *ui.MenuItems) {
		item := func(id string) {
			it := menu.Item(i18n.T(id))
			if !enabled(s, id) {
				it = it.Disabled(true)
			}
			if it.Clicked() {
				acts.Do(id)
			}
		}
		item("undo")
		item("redo")
		menu.Separator()
		item("cut")
		item("copy")
		item("paste")
		menu.Separator()
		item("selectAll")
		menu.Separator()
		item("find")
		item("replace")
		item("goToLine")
	})
}

// pagedEditorView declares the read-only paged viewer of a large file.
func pagedEditorView(m *Model, s State, tab Tab, acts Actions) {
	surface := tab.PagedSurface
	surface.view = tab.Paged
	surface.Act = acts.Do
	view := surface.Box().Fill().Grow(1)
	if s.FocusToken != m.lastFocusToken || !m.hasFocusToken || m.focusPending {
		view = view.RequestFocus()
		m.lastFocusToken = s.FocusToken
		m.hasFocusToken = true
		m.focusPending = false
	}
	ui.ContextMenu(view, func(menu *ui.MenuItems) {
		item := func(id string) {
			it := menu.Item(i18n.T(id))
			if !enabled(s, id) {
				it = it.Disabled(true)
			}
			if it.Clicked() {
				acts.Do(id)
			}
		}
		item("find")
		item("findNext")
		item("goToLine")
		menu.Separator()
		item("reloadFile")
		item("copyPath")
		item("revealFile")
	})
}

// EditorSurface declares a code editor as one control whose text hit carries
// the editor's own geometry. codeeditor.View wraps the same identity in an
// outer control hit without Placement or HideNativeOverlays; the framework's
// text-service lookup takes the first hit of that identity, which leaves the
// platform's one-line editor over the multi-line view and lets its pointer
// drag overwrite the editor's selection. Leaving the wrapper out of the
// text-field role lets the editor's own hit be the one the text service sees.
type EditorSurface struct {
	decorations                        components.CodeEditorDecorations
	guideFirst, guideLast, guideColumn int
	suggestion                         string
	OnScroll                           func(gfx.ScrollEvent)
	view                               *codeeditor.Editor
	handlers                           ui.Handlers
	drawFn                             func(*ui.DrawContext)
	wired                              bool
	pendingScroll                      *gfx.Point
	resize                             editorResize
	status                             statusCache
	occurrences                        occurrenceCache
	bookmarks                          []int
	gutter                             gutterLayout
	foldLines                          []folding.Line
	iniSections                        []languages.INISection
	spans                              []text.Span
	extraCarets                        []components.CodeEditorCaret
}

// NewEditorSurface wraps view with handlers that forward to the editor.
func NewEditorSurface(view *codeeditor.Editor) *EditorSurface {
	return &EditorSurface{view: view}
}

func (s *EditorSurface) prepare() {
	if s.wired {
		return
	}
	s.wired = true
	s.handlers.Key = func(ev gfx.KeyEvent) gfx.EventResult {
		if s.view.Key == nil {
			return gfx.EventResult{}
		}
		return s.view.Key(ev)
	}
	s.handlers.Pointer = func(ev gfx.PointerEvent) gfx.EventResult {
		if result := s.view.Code.Pointer(ev); result.Handled {
			return result
		}
		if s.view.Pointer == nil {
			return gfx.EventResult{}
		}
		return s.view.Pointer(ev)
	}
	s.handlers.Scroll = func(ev gfx.ScrollEvent) gfx.EventResult {
		if result := s.view.Code.Scroll(ev); result.Handled {
			if s.OnScroll != nil {
				s.OnScroll(ev)
			}
			return result
		}
		if s.view.Scroll == nil {
			return gfx.EventResult{}
		}
		return s.view.Scroll(ev)
	}
	s.handlers.Text = func(ctx window.TextInputContext) *window.TextInput {
		if s.view.Text == nil {
			return nil
		}
		return s.view.Text(ctx)
	}
	s.drawFn = s.draw
}

const (
	foldPartBase      = 1_000_000
	foldBadgePartBase = 2_000_000
	gutterLanePart    = 3_000_000
	foldLanePart      = gutterLanePart
	bookmarkLanePart  = gutterLanePart + 1
)

// declareEditorMarkerIDs gives gutter controls parts of the editor surface.
// Parts are dispatched to the surface handler, while Viva uses their hit
// regions to expose a hand pointer without changing the text-field hit.
func (s *EditorSurface) declareEditorMarkerIDs(snapshot *components.CodeEditorSnapshot) {
	parts := s.handlers.Parts()
	for i := range snapshot.FoldMarkers {
		marker := &snapshot.FoldMarkers[i]
		marker.ID = parts.At(foldPartBase + marker.Line)
		marker.PlaceholderID = parts.At(foldBadgePartBase + marker.Line)
	}
}

// declareGutterLaneHit gives a full editor gutter lane the same cursor as its
// marker buttons. The surface handler still decides whether that point acts.
func (s *EditorSurface) declareGutterLaneHit(d *ui.DrawContext, part int, x, width float32, label string) {
	height := max(0, d.Rect.Height-16)
	if width <= 0 || height == 0 {
		return
	}
	d.Canvas.HitWithOptions(s.handlers.Parts().At(part), gfx.Rect{
		X: x, Y: d.Rect.Y + 8, Width: width, Height: height,
	}, label, gfx.HitOptions{Role: gfx.RoleButton, Cursor: gfx.PointerCursorHand, SkipFocus: true})
}

// declareBookmarkLaneHit keeps the cursor consistent with BookmarkAt, which
// accepts the whole bookmark lane while the code editor marks only existing dots.
func (s *EditorSurface) declareBookmarkLaneHit(d *ui.DrawContext) {
	lane := s.gutter.bookmark
	s.declareGutterLaneHit(d, bookmarkLanePart, lane.left, lane.right-lane.left, "Bookmark lane")
}

// declareFoldLaneHit keeps the cursor consistent with FoldAt, which accepts
// the whole fold lane while the code editor's marker hit covers only the icon.
func (s *EditorSurface) declareFoldLaneHit(d *ui.DrawContext, snapshot *components.CodeEditorSnapshot) {
	if !hasFoldLane(snapshot) {
		return
	}
	s.declareGutterLaneHit(d, foldLanePart, s.gutter.fold.left, s.gutter.fold.right-s.gutter.fold.left, "Fold gutter")
}

// An inactive tab may be saved again before its first paint.
func (s *EditorSurface) ScrollPosition() (float32, float32) {
	if p := s.pendingScroll; p != nil {
		return p.X, p.Y
	}
	return s.view.Code.ScrollX(), s.view.Code.ScrollY()
}

func (s *EditorSurface) RestoreScroll(x, y float32) { s.pendingScroll = &gfx.Point{X: x, Y: y} }
func (s *EditorSurface) CancelRestore()             { s.pendingScroll = nil }

// Box declares the control, sized by the caller.
func (s *EditorSurface) Box() ui.Box {
	s.prepare()
	return ui.Control("Editor", &s.handlers).Draw(s.drawFn)
}

func (s *EditorSurface) draw(d *ui.DrawContext) {
	editor := s.view
	snapshot := editor.Snapshot
	if editor.Document != nil {
		snapshot.Value = editor.Document.String()
		snapshot.Caret = editor.Document.ByteOffset(editor.Document.Caret())
		selection := editor.Document.Selection()
		snapshot.SelectionStart = editor.Document.ByteOffset(selection.Start)
		snapshot.SelectionEnd = editor.Document.ByteOffset(selection.End)
		if editor.Document.SelectionCount() > 1 {
			s.spans = editor.Document.SelectionSpansInto(s.spans)
			s.extraCarets = s.extraCarets[:0]
			for _, span := range s.spans {
				if span.Start == snapshot.SelectionStart && span.End == snapshot.SelectionEnd {
					continue
				}
				offset := span.End
				if snapshot.Caret < snapshot.SelectionEnd {
					offset = span.Start
				}
				s.extraCarets = append(s.extraCarets, components.CodeEditorCaret{Offset: offset})
			}
			snapshot.SelectionRanges = s.spans
			snapshot.ExtraCarets = s.extraCarets
		}
		snapshot.CompositionStart, snapshot.CompositionEnd = 0, 0
		if composition, ok := editor.Document.Composition(); ok {
			snapshot.CompositionStart = editor.Document.ByteOffset(composition.Start)
			snapshot.CompositionEnd = editor.Document.ByteOffset(composition.End)
		}
	}
	snapshot.ID = d.Node.ID
	snapshot.Label = d.Label
	s.declareEditorMarkerIDs(&snapshot)
	parts := s.handlers.Parts()
	if !snapshot.ScrollbarID.IsZero() {
		snapshot.ScrollbarID = parts.At(0)
	}
	if !snapshot.HorizontalScrollbarID.IsZero() {
		snapshot.HorizontalScrollbarID = parts.At(1)
	}
	textStart := len(d.Canvas.Texts())
	bounds := d.Rect
	if snapshot.Wrap && len(snapshot.Value) > wrapLiveBytes {
		width, wait := s.resize.layoutWidth(bounds.Width, bounds.Height, d.Canvas.Now(), len(snapshot.Value))
		if wait > 0 {
			d.Canvas.RequestFrameIn(wait)
			d.Canvas.Clip(d.Rect)
			defer d.Canvas.Unclip()
			bounds.Width = width
		}
	} else {
		s.resize = editorResize{}
	}
	editor.Code.Paint(d.Canvas, *d.Theme, bounds, snapshot)
	s.layoutGutter(d, textStart)
	s.declareFoldLaneHit(d, &snapshot)
	s.drawGutter(d, &snapshot)
	s.drawINISectionTail(d, &snapshot, bounds)
	s.declareBookmarkLaneHit(d)
	s.drawGuide(d)
	if caret, ok := editor.Code.CaretBounds(); ok && s.suggestion != "" {
		caret.X += caret.Width
		caret.Width = max(0, bounds.X+bounds.Width-caret.X-14)
		d.Canvas.Clip(caret)
		d.Canvas.Label(s.suggestion, caret, gfx.TextStyle{Mono: true, MonoFace: snapshot.MonoFace, Size: snapshot.FontSize, Color: d.Theme.MutedForeground})
		d.Canvas.Unclip()
	}
	// Viva clamps offsets using the last painted document's dimensions.
	if p := s.pendingScroll; p != nil {
		s.pendingScroll = nil
		editor.Code.SetScrollX(p.X)
		editor.Code.SetScrollY(p.Y)
		d.Canvas.RequestFrame()
	}
	// Viva's Linux text rasterizer lays a grid run out one glyph at a time
	// unless the run asks to be shaped as a whole. Each printable ASCII run
	// fits its cells, so shaping it once is equivalent and avoids a Pango
	// layout for every character while scrolling large text.
	shapeASCIIRuns(d.Canvas, textStart)
}

// shapeASCIIRuns marks the printable ASCII runs of the texts painted since
// textStart as fitted runs, leaving runs that hold other characters alone.
func shapeASCIIRuns(canvas *gfx.Canvas, textStart int) {
	texts, runs := canvas.Texts(), canvas.AllTextRuns()
	for _, t := range texts[textStart:] {
		offset := 0
		for i := int(t.RunFirst); i < int(t.RunFirst+t.RunCount); i++ {
			run := &runs[i]
			size := int(run.Bytes)
			if size <= 0 || offset+size > len(t.Value) {
				break
			}
			if size > 1 && int(run.Cells) == size && printableASCII(t.Value[offset:offset+size]) {
				run.Ligatures = true
			}
			offset += size
		}
	}
}

// printableASCII reports whether s holds only printable ASCII.
func printableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] >= 0x7f {
			return false
		}
	}
	return len(s) > 0
}

const (
	wrapLiveBytes     = 256 << 10
	wrapThrottleBytes = 1 << 20
	wrapInterval      = 50 * time.Millisecond
	wrapSettle        = 180 * time.Millisecond
)

type editorResize struct {
	fitted, requested, height float32
	deadline                  time.Duration
	deferred                  bool
}

func (r *editorResize) layoutWidth(width, height float32, now time.Duration, size int) (float32, time.Duration) {
	deferred := size > wrapThrottleBytes
	if r.fitted == 0 || r.deferred != deferred {
		*r = editorResize{fitted: width, requested: width, height: height, deferred: deferred}
	}
	if !deferred {
		// Keep a fixed deadline so a continuous drag cannot starve reflow.
		if width == r.fitted {
			return width, 0
		}
		if now < r.deadline {
			return r.fitted, r.deadline - now
		}
		r.fitted, r.deadline = width, now+wrapInterval
		return width, 0
	}
	// While a large document is waiting for reflow, a diagonal drag may
	// continue vertically. Timer paints alone must not extend the deadline.
	if width != r.requested || height != r.height {
		r.requested, r.height = width, height
		r.deadline = now + wrapSettle
	}
	if width != r.fitted && now < r.deadline {
		return r.fitted, r.deadline - now
	}
	r.fitted = width
	return width, 0
}
