package app

import (
	"errors"
	"io/fs"
	"log"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui/codeeditor"
	"github.com/vivaui/viva/window"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/paged"
	"sumi/internal/session"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// tab is one file the window shows: where it is, what it is called, the
// text, and the editor state over it.
type tab struct {
	changes      changeHistory
	completion   completion
	key          string
	lastVisit    uint64
	path         string
	title        string
	doc          *text.Editor
	view         *codeeditor.Editor
	surface      *uiw.EditorSurface
	pagedSurface *uiw.PagedSurface
	paged        *paged.Document
	pagedFile    *sys.RandomFile
	pagedState   pagedTabState
	folds        tabFolds
	readOnly     bool // Required by the loader or document format.
	locked       bool // A user lock keeps navigation and draft recovery available.
	indent       indentStyle
	preview      bool
	bookmarks    bookmarkSet
	// drag is the primary-button selection gesture in the editor.
	drag           editorDrag
	reloading      bool
	monitor        bool
	follow         bool
	autoReload     bool
	pendingSession *session.File

	// enc is the encoding the file is read and written in.
	enc codec.Encoding
	// langChosen marks a scheme the user picked: saving the tab under another
	// name then keeps it instead of reading the new extension.
	langChosen bool
	// lang is the scheme the tab is read with, "" for plain text.
	lang string
	// unlit marks a text whose longest line is too long to color.
	unlit bool
	// zoom is how large the text of this tab is drawn, in percent of the
	// settings: 0 and 100 are that size itself.
	zoom int
	// encDirty marks a change that is not in the text: the encoding the file
	// is written with.
	encDirty bool
	savedEnc codec.Encoding
	// ending is the line ending saving writes and savedEnding the one the
	// file on disk has; the text is kept with \n breaks.
	ending      string
	savedEnding string
	// loading marks a tab whose file is being read in the background.
	loading bool
	// stamp is what the file looked like when this tab last read or wrote
	// it; notified suppresses duplicate prompts.
	stamp    sys.Stamp
	notified sys.Stamp
	missing  bool
	// stats is the count of the text made off the thread that draws, for a
	// text too big for the bar to walk; statsVer is the edit version it
	// counts, and countTimer/countVer schedule the next count.
	stats      *uiw.TextStats
	statsVer   uint64
	countTimer *time.Timer
	countVer   uint64

	// savedText is the text the file holds while it is small enough to keep
	// a copy of, and trackText says a large text tracks edits in the journal
	// instead.
	savedText    string
	savedJournal uint64
	trackText    bool
	// A recovered buffer has no shared edit journal with the previous document.
	recovered bool
	saving    bool
	saveJob   *saveJob

	// find is the tab's find, replace and go-to-line bars.
	find uiw.FindState

	// draftID names the recovery copy of the unsaved text of this tab, ""
	// while it has none. draftCopy is the version of the text the copy holds,
	// draftSeen the last one looked at, and draftIdleAt/draftFirstAt when the
	// text last changed and when this run of changes began.
	draftID       string
	draftCopy     uint64
	draftEncoding codec.Encoding
	draftSeen     uint64
	draftIdleAt   time.Time
	draftFirstAt  time.Time
}

func (t *tab) isReadOnly() bool { return t.readOnly || t.locked }

// modified tells whether the tab differs from its file, in the text or in
// the way it is written.
func (t *tab) modified() bool {
	if t.paged != nil {
		return false
	}
	if t.recovered || t.encDirty || t.ending != t.savedEnding {
		return true
	}
	if t.trackText {
		return t.doc.TrackEdits() != t.savedJournal
	}
	return t.doc.String() != t.savedText
}

// markSaved records the text the file now holds as the clean one.
func (t *tab) markSaved() {
	if t.changes.lines != nil {
		t.syncChanges()
		t.changes.clean()
	}
	textValue := t.doc.String()
	t.savedEnding = t.ending
	t.recovered = false
	t.savedEnc = t.enc
	t.encDirty = false
	t.trackText = len(textValue) > uiw.CountLimit
	if t.trackText {
		t.savedText = ""
		t.savedJournal = t.doc.TrackEdits()
	} else {
		t.savedText = textValue
	}
}

// OpenFile asks which file to open.
func (a *App) OpenFile() {
	paths, err := openFileDialog(vapp.OpenFileOptions{
		Title:         i18n.T("openFile"),
		AllowMultiple: true,
	})
	if err != nil {
		if !errors.Is(err, vapp.ErrCanceled) {
			a.say(err.Error())
		}
		return
	}
	for _, path := range paths {
		a.open(path)
	}
}

// open reads path into a tab: the tab it already has, or a new one in place
// of an empty untitled tab. A file too big to be worth opening is refused, a
// binary one is asked about, and one big enough to take a moment is read off
// the thread that draws.
func (a *App) open(path string) {
	info, statErr := sys.Inspect(path)
	a.openInspected(path, info, statErr, openOptions{})
}

type openOptions struct {
	preferred codec.Encoding
	restoring bool
}

// Session restoration already inspected the path and needs the tab index
// immediately. A deferred read already has a placeholder tab.
func (a *App) openInspected(path string, info fs.FileInfo, statErr error, options openOptions) int {
	if statErr == nil && info.IsDir() {
		a.say(i18n.F("droppedFolder", map[string]any{"path": path}))
		return -1
	}
	for i, t := range a.tabs {
		if t.path != "" && samePath(t.path, path) {
			if !options.restoring && !t.loading && !t.preview {
				a.rememberFile(path)
			}
			a.activate(i)
			a.redraw()
			return i
		}
	}
	if statErr != nil || !info.Mode().IsRegular() {
		a.say(i18n.F("openFailed", map[string]any{"path": path}))
		return -1
	}
	if info.Size() > pagedOpenBytes {
		head, err := sys.ReadHead(path, codec.SniffBytes)
		if err != nil {
			a.say(i18n.F("openFailed", map[string]any{"path": path}))
			return -1
		}
		if !codec.BinaryInput(head, options.preferred) {
			a.message = ""
			return a.openPaged(path, info, options)
		}
		if !options.restoring {
			a.offerBinaryPreview(path, head)
		}
		return -1
	}
	data, large, ok := a.prepareRead(path, info.Size())
	if !ok {
		return -1
	}
	if large {
		// Only the sample is resident here. Check it before creating a loading tab.
		if !codec.BinaryInput(data, options.preferred) {
			a.openLater(path, options)
			return a.active
		}
	} else if doc, err := decodeFile(data, options.preferred, false); err == nil {
		a.message = ""
		a.place(path, doc)
		if !options.restoring {
			a.rememberFile(path)
		}
		a.redraw()
		return a.active
	}
	if !options.restoring {
		a.offerBinaryPreview(path, data)
	}
	return -1
}

// place puts a tab of doc in front, in place of the empty untitled tab when
// there is one, and returns it.
func (a *App) place(path string, doc codec.Decoded) *tab {
	return a.placeTab(a.newTab(path, filepath.Base(path), doc))
}

func (a *App) placeTab(t *tab) *tab {
	if t.path != "" {
		a.closedPaths = slices.DeleteFunc(a.closedPaths, func(p string) bool { return samePath(p, t.path) })
		a.stamp(t)
	}
	if len(a.tabs) == 1 && a.tabs[0].path == "" && !a.tabs[0].modified() {
		a.tabs[0] = t
		a.activate(0)
	} else {
		a.tabs = append(a.tabs, t)
		a.activate(len(a.tabs) - 1)
	}
	a.followSide(t)
	a.takeFocus()
	return t
}

// newEditor makes the text of a tab with edit tracking on.
func newEditor(textValue string) *text.Editor {
	d := text.NewEditor(textValue)
	// Undo may replay a batch created before the first bookmark was set.
	d.TrackLineEdits()
	d.SetSelection(text.Range{})
	return d
}

// setDoc gives the tab a new text and keeps its editor view over it.
func (a *App) setDoc(t *tab, d *text.Editor) {
	t.cancelCount()
	t.folds.cancel()
	t.stats = nil
	t.bookmarks = bookmarkSet{}
	t.changes = changeHistory{}
	t.completion = completion{}
	t.doc = d
	if t.view == nil {
		t.view = a.makeEditorView(t)
	} else {
		t.surface.CancelRestore()
		t.view.Document = d
	}
}

// newTab makes a tab of a text, with the options of the settings.
func (a *App) newTab(path, title string, doc codec.Decoded) *tab {
	if doc.Encoding == "" && path == "" {
		doc.Encoding = codec.Encoding(a.settings.DefaultEncoding)
	}
	if doc.Encoding == "" {
		doc.Encoding = codec.UTF8
	}
	textValue, ending := normalizeText(doc.Text)
	if path == "" {
		switch a.settings.DefaultLineEnding {
		case "crlf":
			ending = "\r\n"
		case "lf":
			ending = "\n"
		default:
			if runtime.GOOS == "windows" {
				ending = "\r\n"
			}
		}
	}
	t := &tab{
		key: a.newKey(), path: path, title: title,
		enc: doc.Encoding, ending: ending, savedEnding: ending,
	}
	t.find.QueryField.Bind(&t.find.Session.Query)
	t.find.ReplacementField.Bind(&t.find.Session.Replacement)
	t.find.Session.Clipboard = clipboardRead
	a.setDoc(t, newEditor(textValue))
	t.surface = uiw.NewEditorSurface(t.view)
	t.surface.OnScroll = t.dragScrolled
	a.longLine(t, textValue)
	t.markSaved()
	return t
}

// editorKey is what the application does with the keys of a code editor: the
// editing commands, then the movements that depend on how the rows are laid
// out. Typing and Backspace/Delete come from the platform text service.
func (a *App) editorKey(t *tab) func(gfx.KeyEvent) gfx.EventResult {
	return func(ev gfx.KeyEvent) gfx.EventResult {
		if ev.Key == gfx.KeyEscape && !ev.Release && t.find.Open {
			a.closeFindDialog(t)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if t.readOnly || ev.Release {
			return gfx.EventResult{}
		}
		if a.settings.AutoComplete && t.completionKey(ev) {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if ev.Key == gfx.KeyEscape && t.doc.ClearSecondarySelections() {
			t.drag = editorDrag{}
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if command, ok := components.CodeEditorCommandForKey(ev); !t.locked && ok && command.Apply(t.doc) {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if !t.locked && ev.Key == gfx.KeyEnter && ev.Modifiers&(gfx.ModifierControl|gfx.ModifierMeta|gfx.ModifierAlt) == 0 {
			options, _ := t.doc.Code()
			if t.doc.SelectionCount() > 1 {
				options.AutoIndent = false
			}
			t.doc.InsertNewlineCode(options)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		movement, extend := components.TextareaMovementForKey(ev.Key, ev.Modifiers)
		if movement == components.TextareaMoveNone {
			return gfx.EventResult{}
		}
		value := t.doc.String()
		to := t.view.Code.Move(value, t.doc.ByteOffset(t.doc.Caret()), movement)
		t.doc.MoveTo(runeCount(value[:to]), extend)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
}

// makeEditorView makes the view control over the tab's document and wires
// the text service, the keys and the pointer to the app.
func (a *App) makeEditorView(t *tab) *codeeditor.Editor {
	v := codeeditor.New(t.doc)
	indentSuspended := false
	v.Text = func(window.TextInputContext) *window.TextInput {
		if t.isReadOnly() || t.drag.active {
			return nil
		}
		// Native Enter bypasses editorKey. Viva's auto-indent edits only the
		// primary range, while a plain newline goes to every selection.
		if options, ok := t.doc.Code(); ok {
			multi := t.doc.SelectionCount() > 1
			if multi && options.AutoIndent || !multi && indentSuspended {
				indentSuspended = multi
				options.AutoIndent = !multi
				t.doc.SetCode(options)
			}
		}
		return &window.TextInput{Editor: t.doc, HideNativeOverlays: true}
	}
	v.Key = a.editorKey(t)
	v.Pointer = a.editorPointer(t)
	return v
}

// SaveFile writes the tab in front to its file, asking where when it has
// none yet.
func (a *App) SaveFile() {
	t := a.current()
	if t == nil || t.paged != nil {
		return
	}
	if t.path == "" {
		a.saveAs(t, nil)
		return
	}
	a.saveAsync(t, t.path, nil)
}

// SaveFileAs asks where to write the tab in front, and writes it there.
func (a *App) SaveFileAs() { a.saveAs(a.current(), nil) }

// suggestedName is the name the save dialog starts with.
func suggestedName(t *tab) string {
	if t == nil {
		return ""
	}
	if t.path != "" {
		return filepath.Base(t.path)
	}
	return t.title
}

// saveAs asks where to write the tab and writes it there. The file chosen is
// a new name, so there is no stamp to conflict with. done hears whether the
// write happened, after an asynchronous large-file save or immediately.
func (a *App) saveAs(t *tab, done func(bool)) {
	if t == nil || t.loading || t.preview || t.saving {
		if done != nil {
			done(false)
		}
		return
	}
	path, err := saveFileDialog(vapp.SaveFileOptions{
		Title:         i18n.T("saveFileAs"),
		SuggestedName: suggestedName(t),
	})
	if err != nil {
		if !errors.Is(err, vapp.ErrCanceled) {
			a.say(err.Error())
		}
		if done != nil {
			done(false)
		}
		return
	}
	if path == "" {
		if done != nil {
			done(false)
		}
		return
	}
	a.saveTabAsync(t, path, true, done)
}

// saveAsync writes the tab to path. A file another program changed since
// this window read it is written over only after a yes; done hears whether
// the write happened, and is not called when the user says no.
func (a *App) saveAsync(t *tab, path string, done func(bool)) {
	if t == nil || t.loading || t.saving {
		if done != nil {
			done(false)
		}
		return
	}
	write := func() {
		a.saveTabAsync(t, path, false, done)
	}
	if path == t.path && a.fileMoved(t) {
		a.ask("overwriteTitle", "overwriteAsk", "overwrite", true,
			map[string]any{"name": t.title}, write)
		return
	}
	write()
}

// writeTab writes the text of t to path, and says what went wrong when it
// could not.
func (a *App) writeTab(t *tab, path string) bool {
	if t.preview || t.paged != nil {
		return false
	}
	clean, edits, options, ok := a.planTabSave(t)
	if !ok {
		return false
	}
	value := withEnding(clean, t.ending)
	config := a.settingsFile != "" && samePath(path, a.settingsFile)
	var next store.Settings
	if config {
		if t.enc != codec.UTF8 && t.enc != codec.UTF8BOM {
			a.sayError(i18n.T("configEncoding"))
			return false
		}
		var err error
		next, err = store.ParseConfig([]byte(value), a.settings)
		if err != nil {
			a.sayError(err.Error())
			return false
		}
	}
	a.backUp(path)
	if err := sys.WriteText(path, value, t.enc); err != nil {
		detail := err
		// A failed atomic rename may contain the temporary filename.
		for cause := errors.Unwrap(err); cause != nil; cause = errors.Unwrap(cause) {
			detail = cause
		}
		a.sayError(i18n.F("saveFailed", map[string]any{"path": path}) + " — " + detail.Error())
		return false
	}
	// The synchronous write leaves the validated editor state unchanged.
	if err := t.doc.ReplaceRangesWith(edits, options); err != nil {
		a.transformError(err)
		return false
	}
	if a.settings.ChangeHistory {
		t.syncChanges()
	}
	t.markSaved()
	a.forgetDraft(t)
	if path == t.path {
		a.stamp(t)
	}
	a.message = ""
	a.confirm(i18n.T("saved") + " · " + filepath.Base(path))
	if config {
		data, _ := codec.Encode(value, t.enc)
		a.acceptConfig(data, next)
	}
	return true
}

// backupSuffix is the name a save keeps the file it is about to write under,
// when the settings ask for it.
const backupSuffix = ".bak"

// backUp copies the file of a save to <path>.bak before the save writes over
// it.
func (a *App) backUp(path string) {
	if !a.settings.BackupOnSave {
		return
	}
	if st, err := sys.Stat(path); err != nil || !st.Known() {
		return
	}
	if err := sys.CopyFile(path, path+backupSuffix); err != nil {
		log.Print(err.Error())
	}
}

// stamp records what the file of t looks like now.
func (a *App) stamp(t *tab) {
	t.stamp, _ = sys.Stat(t.path)
	t.notified = sys.Stamp{}
	t.missing = false
}

// withEnding returns text, kept with \n breaks, written with ending.
func withEnding(text, ending string) string {
	if ending == "" || ending == "\n" {
		return text
	}
	return strings.ReplaceAll(text, "\n", ending)
}

// normalizeText keeps the text with \n breaks and reports the ending the
// file spelled them with: CR+LF when it had any, LF otherwise.
func normalizeText(text string) (string, string) {
	ending := "\n"
	if strings.Contains(text, "\r\n") {
		ending = "\r\n"
	}
	if strings.ContainsRune(text, '\r') {
		text = strings.ReplaceAll(text, "\r\n", "\n")
		text = strings.ReplaceAll(text, "\r", "\n")
	}
	return text, ending
}

// CloseTab closes the tab at index. A tab with changes asks first.
func (a *App) CloseTab(index int) {
	if index < 0 || index >= len(a.tabs) {
		return
	}
	t := a.tabs[index]
	a.confirmClose(t, func() { a.removeTab(t) })
}

// confirmClose asks about the changes of t before it closes: save, discard
// or keep it open.
func (a *App) confirmClose(t *tab, then func()) {
	if !t.modified() {
		then()
		return
	}
	a.showDialog(i18n.T("closeTab"), i18n.F("closeTabAsk", map[string]any{"name": t.title}), []dialogButton{
		{label: i18n.T("discard"), run: then},
		{label: i18n.T("cancel")},
		{label: i18n.T("saveFile"), primary: true, run: func() {
			if t.path == "" {
				a.saveAs(t, func(ok bool) {
					if ok && !t.modified() {
						then()
					}
				})
				return
			}
			a.saveAsync(t, t.path, func(ok bool) {
				if ok && !t.modified() {
					then()
				}
			})
		}},
	})
}

// removeTab takes the tab out of the row and puts the front where it was.
func (a *App) removeTab(t *tab) {
	i := slices.Index(a.tabs, t)
	if i < 0 {
		return
	}
	if a.encodingTarget == t {
		a.closeEncoding()
	}
	if a.syntaxTarget == t {
		a.closeSyntax()
	}
	t.cancelCount()
	t.folds.cancel()
	t.closePaged()
	a.forgetDraft(t)
	a.rememberClosed(t)
	a.tabs = slices.Delete(a.tabs, i, i+1)
	if t.monitor {
		a.syncMonitor()
	}
	if i < a.active {
		a.active--
	}
	a.activate(min(a.active, len(a.tabs)-1))
	a.takeFocus()
	a.redraw()
}

// CloseOtherTabs, CloseTabsLeft, CloseTabsRight and CloseAllTabs close the
// tabs around the one in front.
func (a *App) CloseOtherTabs() { a.closeWhere(func(i int) bool { return i == a.active }) }
func (a *App) CloseTabsLeft()  { a.closeWhere(func(i int) bool { return i >= a.active }) }
func (a *App) CloseTabsRight() { a.closeWhere(func(i int) bool { return i <= a.active }) }
func (a *App) CloseAllTabs()   { a.closeWhere(func(int) bool { return false }) }

// closeWhere closes every tab keep turns down, asking about each one that
// has changes before it goes.
func (a *App) closeWhere(keep func(i int) bool) {
	var closing []*tab
	for i, t := range a.tabs {
		if !keep(i) {
			closing = append(closing, t)
		}
	}
	var next func(list []*tab)
	next = func(list []*tab) {
		if len(list) == 0 {
			a.redraw()
			return
		}
		t := list[0]
		a.confirmClose(t, func() {
			a.removeTab(t)
			next(list[1:])
		})
	}
	next(closing)
}

// FirstTab and LastTab bring the ends of the row to the front.
func (a *App) FirstTab() { a.SelectTab(0) }
func (a *App) LastTab()  { a.SelectTab(len(a.tabs) - 1) }

// SaveAllFiles writes every tab that has changes, asking where a tab with no
// file yet goes.
func (a *App) SaveAllFiles() { a.saveTabs(slices.Clone(a.tabs), a.redraw) }

// Keep the selection stable across save pickers and overwrite questions.
// Only the final successful save may approve closing the window.
func (a *App) saveTabs(tabs []*tab, then func()) {
	original := slices.Clone(tabs)
	var next func()
	next = func() {
		for len(tabs) > 0 {
			t := tabs[0]
			tabs = tabs[1:]
			if !t.modified() {
				continue
			}
			if t.path == "" {
				a.SelectTab(slices.Index(a.tabs, t))
				a.saveAs(t, func(ok bool) {
					if ok {
						next()
					}
				})
				return
			}
			a.saveAsync(t, t.path, func(ok bool) {
				if ok {
					next()
				}
			})
			return
		}
		for _, t := range original {
			if t.modified() {
				// An edit landed while an earlier save was writing; keep the
				// window/tab open so it is not discarded.
				a.redraw()
				return
			}
		}
		then()
	}
	next()
}

// MoveTab moves the tab at from to the place of the tab at to.
func (a *App) MoveTab(from, to int) {
	if from == to || from < 0 || from >= len(a.tabs) || to < 0 || to >= len(a.tabs) {
		return
	}
	moving := a.tabs[from]
	front := a.current()
	a.tabs = slices.Delete(a.tabs, from, from+1)
	a.tabs = slices.Insert(a.tabs, to, moving)
	a.active = slices.Index(a.tabs, front)
	a.redraw()
}

// SelectTab brings the tab at index to the front.
func (a *App) SelectTab(index int) {
	if index >= 0 && index < len(a.tabs) {
		a.activate(index)
		a.takeFocus()
		a.redraw()
	}
}

// NextTab and PreviousTab walk the tabs, wrapping around.
func (a *App) NextTab()     { a.stepTab(1) }
func (a *App) PreviousTab() { a.stepTab(-1) }

func (a *App) stepTab(delta int) {
	if len(a.tabs) == 0 {
		return
	}
	a.activate((a.active + delta + len(a.tabs)) % len(a.tabs))
	a.takeFocus()
	a.redraw()
}

// current is the tab in front, nil when there is none.
func (a *App) current() *tab {
	if a.active < 0 || a.active >= len(a.tabs) {
		return nil
	}
	return a.tabs[a.active]
}

// isOpen tells whether the tab is still one of the window's.
func (a *App) isOpen(t *tab) bool { return slices.Contains(a.tabs, t) }

// samePath tells whether two paths name the same file.
func samePath(a, b string) bool {
	pa, errA := filepath.Abs(a)
	pb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return a == b
	}
	return pa == pb
}

// distinguishTabs adds the folder name to duplicate tab names, so the row
// says which file is which.
func distinguishTabs(tabs []uiw.Tab) {
	counts := make(map[string]int, len(tabs))
	for _, t := range tabs {
		counts[t.Title]++
	}
	for i, t := range tabs {
		if counts[t.Title] < 2 || t.Path == "" {
			continue
		}
		dir := filepath.Dir(t.Path)
		suffix := filepath.Base(dir)
		for {
			unique := true
			for j, other := range tabs {
				if i == j || other.Path == "" || filepath.Base(other.Path) != t.Title {
					continue
				}
				d := filepath.Dir(other.Path)
				if d == suffix || strings.HasSuffix(d, string(filepath.Separator)+suffix) {
					unique = false
					break
				}
			}
			if unique {
				break
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
			suffix = filepath.Join(filepath.Base(dir), suffix)
		}
		tabs[i].Title = t.Title + " — " + suffix
	}
}

// ReloadFile reads the file of the tab in front again, by hand.
func (a *App) ReloadFile() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	if t.path == "" {
		a.say(i18n.T("reloadNoFile"))
		return
	}
	if t.modified() {
		a.ask("reloadTitle", "reloadUnsaved", "reload", true,
			map[string]any{"name": t.title}, func() { a.reloadSaid(t) })
		return
	}
	a.reloadSaid(t)
}

// reloadSaid reads the file of t again and says so in the bar.
func (a *App) reloadSaid(t *tab) {
	if a.reload(t) {
		a.say(i18n.F("reloaded", map[string]any{"path": t.path}))
	}
}

// reload reads the file of t again and puts it in the tab. The caller has
// asked about unsaved changes first.
func (a *App) reload(t *tab) bool { return a.reloadAs(t, t.savedEnc.Preferred(), false) }
func (a *App) reloadAs(t *tab, as codec.Encoding, explicit bool) bool {
	return a.readReload(t, as, explicit, false)
}

func (a *App) readReload(t *tab, as codec.Encoding, explicit, automatic bool) bool {
	if t.path == "" || t.loading || t.reloading || !a.isOpen(t) {
		return false
	}
	if t.paged != nil {
		return a.reloadPaged(t, automatic)
	}
	st, err := sys.Stat(t.path)
	if err != nil {
		a.say(i18n.F("openFailed", map[string]any{"path": t.path}))
		return false
	}
	data, large, ok := a.prepareRead(t.path, st.Size)
	if !ok || !a.isOpen(t) {
		return false
	}
	if codec.BinaryInput(data, as) {
		a.binaryError(t.path)
		return false
	}
	version := t.doc.TrackEdits()
	if large {
		t.reloading = true
		a.queueRead(pendingRead{
			tab: t, path: t.path, version: version, reload: true, as: as, explicit: explicit,
			disk: st, original: t.stamp, enc: t.enc, ending: t.ending, automatic: automatic,
		})
		return false
	}
	doc, err := codec.DecodeDocument(data, as)
	if err == codec.ErrBinary {
		a.binaryError(t.path)
		return false
	}
	if err != nil {
		a.encodingError(as)
		return false
	}
	if current, err := sys.Stat(t.path); err != nil || current != st {
		a.say(i18n.F("openFailed", map[string]any{"path": t.path}))
		return false
	}
	a.putReload(t, doc, prepareLoaded(&doc), st, automatic)
	if a.settingsFile != "" && samePath(t.path, a.settingsFile) {
		next, err := store.ParseConfig(data, a.settings)
		if err != nil {
			a.configError = err
			a.sayError(err.Error())
			return false
		}
		a.acceptConfig(data, next)
	}

	a.redraw()
	return true
}

// fileMoved says whether another program wrote the file of t since this
// window read or saved it.
func (a *App) fileMoved(t *tab) bool {
	if t.path == "" || !t.stamp.Known() {
		return false
	}
	st, err := sys.Stat(t.path)
	return err == nil && st != t.stamp
}

// rememberClosed keeps the path of a closed file for Reopen Closed File.
func (a *App) rememberClosed(t *tab) {
	a.forgetDraft(t)
	if t.path == "" || t.loading {
		return
	}
	const limit = 20
	if len(a.closedPaths) == limit {
		a.closedPaths = a.closedPaths[1:]
	}
	a.closedPaths = append(a.closedPaths, t.path)
}

// reopenTab opens the most recently closed file again.
func (a *App) reopenTab() {
	if len(a.closedPaths) == 0 {
		return
	}
	i := len(a.closedPaths) - 1
	path := a.closedPaths[i]
	a.closedPaths = a.closedPaths[:i]
	a.open(path)
	a.redraw()
}
