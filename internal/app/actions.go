package app

import (
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
	"sumi/internal/fault"
	"sumi/internal/languages"
	"sumi/internal/store"
)

// Do runs the action of id.
func (a *App) Do(id string) {
	prefix, arg, ok := strings.Cut(id, ":")
	if !a.enabled(prefix) {
		return
	}
	if !ok {
		if kind := transformKind(id); kind != 0 {
			a.runTransform(id, kind)
			a.restoreEditorFocus()
		} else if run, ok := actions[id]; ok {
			run(a)
			a.restoreEditorFocus()
		}
		return
	}
	switch prefix {
	case "pagedScroll", "pagedTop", "pagedClick", "pagedKey":
		a.pagedAction(prefix, arg)
	case "dialog":
		if arg == "keepDrafts" && a.dialog.active && a.dialog.keepDrafts != nil {
			a.finishDialog(a.dialog.keepDrafts)
			return
		}
		if n, err := strconv.Atoi(arg); err == nil {
			a.answerDialog(n)
		}
	case "encoding":
		a.SetEncoding(codec.Encoding(arg))
	case "language":
		a.SelectSyntax(arg)
	case "sideCopyName", "sideCopyPath", "sideCopyRelative", "sideReveal", "sideShowFolder":
		a.sideAction(prefix, arg)
	case "sideRow":
		a.SideRow(arg)
	case "theme", "interfaceLanguage":
		next := a.settings
		if prefix == "theme" {
			next.Theme = arg
		} else {
			next.Language = arg
		}
		a.commitPreferences(next)
	case "zoom", "paletteMove", "palettePick":
		n, err := strconv.Atoi(arg)
		if err != nil {
			return
		}
		switch prefix {
		case "zoom":
			a.SetZoom(n)
		case "paletteMove":
			a.MovePalette(n)
		case "palettePick":
			a.PickPalette(n)
		}
	case "findHistory":
		which, raw, ok := strings.Cut(arg, ":")
		if !ok {
			return
		}
		if n, err := strconv.Atoi(raw); err == nil {
			a.useFindHistory(which, n)
		}
	case "findClearHistory":
		a.clearFindHistory(arg)
	}
}

// actions is what the window does by id: the menus, the shortcuts and the
// command palette all run through this table.
var actions = map[string]func(*App){
	"fontApply": (*App).applyFont, "fontClose": (*App).closeFont,
	"chooseFont":             (*App).openFont,
	"settingDefaultEncoding": (*App).openDefaultEncoding,
	"settingHardTabs":        func(a *App) { next := a.settings; next.HardTabs = !next.HardTabs; a.commitPreferences(next) },
	"settingDetectIndent":    func(a *App) { next := a.settings; next.DetectIndent = !next.DetectIndent; a.commitPreferences(next) },
	"settingTrimTrailing": func(a *App) {
		next := a.settings
		next.TrimTrailingWhitespace = !next.TrimTrailingWhitespace
		a.commitPreferences(next)
	},
	"settingFinalNewline": func(a *App) {
		next := a.settings
		next.InsertFinalNewline = !next.InsertFinalNewline
		a.commitPreferences(next)
	},
	"defaultEndingSystem": func(a *App) { a.setDefaultEnding("system") },
	"defaultEndingLF":     func(a *App) { a.setDefaultEnding("lf") },
	"defaultEndingCRLF":   func(a *App) { a.setDefaultEnding("crlf") },
	"settingResume":       func(a *App) { next := a.settings; next.ResumeSession = !next.ResumeSession; a.commitPreferences(next) },
	"settingBackup":       func(a *App) { next := a.settings; next.BackupOnSave = !next.BackupOnSave; a.commitPreferences(next) },
	"settingKeepUnsaved":  (*App).toggleRecovery,
	"reloadConfig":        (*App).reloadPreferences,
	"resetConfig":         (*App).resetPreferences,
	"openConfigDir": func(a *App) {
		if a.settingsFile != "" {
			if err := openPathInShell(filepath.Dir(a.settingsFile)); err != nil {
				a.sayError(err.Error())
			}
		}
	},
	"dismissMessage": func(a *App) {
		a.message = ""
		a.redraw()
	},

	// File
	"openNewWindow":    (*App).openNewWindow,
	"saveCopy":         (*App).saveCopy,
	"toggleMonitor":    (*App).toggleMonitor,
	"toggleAutoReload": (*App).toggleAutoReload,
	"toggleFollow":     (*App).toggleFollow,
	"toggleFavorite":   (*App).toggleFavorite,
	"removeListedFile": (*App).removeListedFile,
	"recentFiles":      func(a *App) { a.filePalette("recentFiles") },
	"favoriteFiles":    func(a *App) { a.filePalette("favoriteFiles") },
	"clearRecentFiles": func(a *App) { a.settings.RecentFiles = nil; a.saveHistory() },
	"toggleReadOnly": func(a *App) {
		t := a.current()
		if a.encodingTarget == t {
			a.closeEncoding()
		}
		t.locked = !t.locked
		a.redraw()
	},
	"newFile":      (*App).NewFile,
	"openFile":     (*App).OpenFile,
	"openFolder":   (*App).OpenFolder,
	"openSession":  (*App).OpenSession,
	"saveSession":  (*App).SaveSession,
	"saveFile":     (*App).SaveFile,
	"saveFileAs":   (*App).SaveFileAs,
	"saveAllFiles": (*App).SaveAllFiles,
	"reloadFile":   (*App).ReloadFile,
	"quit":         (*App).Close,

	// Edit
	"openSelection":        (*App).openSelection,
	"selectNextOccurrence": (*App).selectNextOccurrence,
	"completeWord":         (*App).completeWord,
	"autoComplete":         func(a *App) { next := a.settings; next.AutoComplete = !next.AutoComplete; a.commitPreferences(next) },
	"undo":                 func(a *App) { a.edit(func(t *tab) { t.doc.Undo() }) },
	"redo":                 func(a *App) { a.edit(func(t *tab) { t.doc.Redo() }) },
	"cut":                  func(a *App) { a.edit(func(t *tab) { a.cutText(t) }) },
	"copy":                 (*App).copyText,
	"paste":                func(a *App) { a.edit(func(t *tab) { a.pasteText(t) }) },
	"selectAll":            (*App).selectAll,
	"preferences":          (*App).OpenSettings,
	"encoding":             (*App).openEncoding,
	"encodingCancel":       (*App).closeEncoding,
	"encodingApply":        (*App).applyEncoding,
	"language":             (*App).openSyntax,
	"syntaxCancel":         (*App).closeSyntax,
	"syntaxApply":          (*App).applySyntax,

	// Search
	"jumpBracket":            (*App).jumpBracket,
	"selectBracket":          (*App).selectBracket,
	"toggleBookmark":         (*App).toggleBookmark,
	"nextBookmark":           func(a *App) { a.gotoBookmark(false) },
	"previousBookmark":       func(a *App) { a.gotoBookmark(true) },
	"clearBookmarks":         (*App).clearBookmarks,
	"find":                   (*App).Find,
	"replace":                (*App).Replace,
	"findNext":               (*App).FindNext,
	"findPrevious":           (*App).FindPrevious,
	"findClose":              (*App).FindClose,
	"findAll":                (*App).FindAll,
	"findReplace":            (*App).FindReplace,
	"findReplaceAll":         (*App).FindReplaceAll,
	"findReplaceInSelection": (*App).FindReplaceInSelection,
	"replaceNext":            (*App).ReplaceNext,
	"saveFindText":           (*App).SaveFindText,
	"findNextSelection":      (*App).FindNextSelection,
	"findPreviousSelection":  (*App).FindPreviousSelection,
	"goToLine":               (*App).GoToLine,
	"goToLineApply":          (*App).GoToLineApply,
	"goToLineClose":          (*App).GoToLineClose,

	// Tabs
	"closeTab":       func(a *App) { a.CloseTab(a.active) },
	"reopenTab":      (*App).reopenTab,
	"recentTab":      (*App).recentTab,
	"closeOtherTabs": (*App).CloseOtherTabs,
	"closeTabsLeft":  (*App).CloseTabsLeft,
	"closeTabsRight": (*App).CloseTabsRight,
	"closeAllTabs":   (*App).CloseAllTabs,
	"nextTab":        (*App).NextTab,
	"previousTab":    (*App).PreviousTab,
	"firstTab":       (*App).FirstTab,
	"lastTab":        (*App).LastTab,
	"copyName": func(a *App) {
		if t := a.current(); t != nil && t.path != "" {
			a.copyPathText(filepath.Base(t.path))
		}
	},
	"copyPath": func(a *App) {
		if t := a.current(); t != nil && t.path != "" {
			a.copyPathText(t.path)
		}
	},
	"revealFile": func(a *App) {
		if t := a.current(); t != nil && t.path != "" {
			a.revealFile(t.path)
		}
	},
	// View
	"toggleFold":          (*App).toggleFold,
	"foldAll":             (*App).foldAll,
	"unfoldAll":           (*App).unfoldAll,
	"toggleIndentGuides":  func(a *App) { next := a.settings; next.IndentGuides = !next.IndentGuides; a.commitPreferences(next) },
	"toggleEOL":           func(a *App) { next := a.settings; next.ShowEOL = !next.ShowEOL; a.commitPreferences(next) },
	"toggleWrapSymbols":   func(a *App) { next := a.settings; next.WrapSymbols = !next.WrapSymbols; a.commitPreferences(next) },
	"toggleColumnGuide":   func(a *App) { next := a.settings; next.ColumnGuide = !next.ColumnGuide; a.commitPreferences(next) },
	"toggleChangeHistory": func(a *App) { next := a.settings; next.ChangeHistory = !next.ChangeHistory; a.commitPreferences(next) },
	"toggleWrap":          (*App).ToggleWrap,
	"toggleLineNumbers":   (*App).ToggleLineNumbers,
	"toggleWhitespace":    (*App).ToggleWhitespace,
	"toggleSide":          (*App).ToggleSide,
	"collapseSide":        (*App).collapseSide,
	"refreshSide":         (*App).RefreshSide,
	"toggleFullScreen":    (*App).ToggleFullScreen,
	"commandPalette":      (*App).TogglePalette,
	"zoomIn":              (*App).ZoomIn,
	"zoomOut":             (*App).ZoomOut,
	"zoomReset":           (*App).ResetZoom,
	"paletteClose":        (*App).ClosePalette,

	// Format
	"toggleBlockComment": (*App).toggleBlockComment,
	"moveLineUp":         func(a *App) { a.edit(func(t *tab) { t.doc.MoveLines(true) }) },
	"moveLineDown":       func(a *App) { a.edit(func(t *tab) { t.doc.MoveLines(false) }) },
	"duplicateLine":      func(a *App) { a.edit(func(t *tab) { t.doc.DuplicateLines(false) }) },
	"toggleComment":      func(a *App) { a.edit(func(t *tab) { a.toggleComment(t) }) },
	"lineEndingCrLf":     func(a *App) { a.SetLineEnding("\r\n") },
	"lineEndingLf":       func(a *App) { a.SetLineEnding("\n") },

	// Help
	"projectHome": (*App).openProjectHome,
	"aboutApp":    (*App).showAbout,
}

// restoreEditorFocus gives the keyboard back to the editor after an action a
// menu or toolbar button ran, unless a modal still owns the keyboard.
func (a *App) restoreEditorFocus() {
	if a.dialog.active || a.palette.open {
		return
	}
	t := a.current()
	if t == nil || t.loading {
		return
	}

	if t.find.GotoOpen {
		t.find.FocusGoto = true
		a.redraw()
		return
	}
	a.takeFocus()
}

// edit runs an editor command on the tab in front when it can be edited.
func (a *App) edit(fn func(t *tab)) {
	t := a.current()
	if t == nil || t.loading || t.isReadOnly() {
		return
	}
	fn(t)
	a.redraw()
}

func (a *App) toggleComment(t *tab) {
	if options, ok := t.doc.Code(); ok {
		t.doc.ToggleLineComment(options)
	}
}

func selectedText(doc *text.Editor, sel text.Range) string {
	s := doc.String()
	start, end := doc.ByteOffset(sel.Start), doc.ByteOffset(sel.End)
	if start > end {
		start, end = end, start
	}
	if start < 0 {
		start = 0
	}
	if end > len(s) {
		end = len(s)
	}
	return s[start:end]
}

func (a *App) cutText(t *tab) {
	value := selectionClipboard(t.doc)
	if value == "" || clipboardWrite(value) != nil {
		return
	}
	if t.doc.SelectionCount() > 1 {
		t.doc.Insert("")
	} else {
		t.doc.ReplaceRange(t.doc.Selection(), "")
	}
}

func (a *App) copyText() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	if value := selectionClipboard(t.doc); value != "" {
		_ = clipboardWrite(value)
	}
}

func (a *App) pasteText(t *tab) {
	value, err := clipboardRead()
	if err != nil || value == "" {
		return
	}
	if t.doc.SelectionCount() > 1 && pasteSelectionLines(t.doc, value) {
		return
	}
	t.doc.Paste(value)
}

func (a *App) selectAll() {
	t := a.current()
	if t == nil || t.loading {
		return
	}
	t.doc.SetSelection(text.Range{Start: 0, End: t.doc.RuneCount()})
	a.redraw()
}

// View toggles apply to all tabs and persist even when preferences are closed.
func (a *App) ToggleWrap() { next := a.settings; next.Wrap = !next.Wrap; a.commitPreferences(next) }
func (a *App) ToggleLineNumbers() {
	next := a.settings
	next.LineNumbers = !next.LineNumbers
	a.commitPreferences(next)
}
func (a *App) ToggleWhitespace() {
	next := a.settings
	next.ShowWhitespace = !next.ShowWhitespace
	a.commitPreferences(next)
}

func (a *App) toggleRecovery() {
	toggle := func() { next := a.settings; next.KeepUnsaved = !next.KeepUnsaved; a.commitPreferences(next) }
	if a.settings.KeepUnsaved {
		a.ask("settingKeepUnsaved", "disableDraftsAsk", "disableDrafts", true, nil, toggle)
		return
	}
	toggle()
}

// ToggleFullScreen takes the window to full screen, or back.
func (a *App) ToggleFullScreen() {
	if a.win == nil {
		return
	}
	_ = a.win.SetFullscreen(!a.win.Fullscreen())
	a.redraw()
}

// openProjectHome opens the project's page in the browser.
func (a *App) openProjectHome() {
	if err := openExternalURL(projectHomeURL); err != nil {
		a.say(fault.Line(fault.OpenURL, err.Error()))
	}
}

// SetLineEnding writes the tab in front with ending, CR+LF or LF.
func (a *App) SetLineEnding(ending string) {
	t := a.current()
	if t == nil || t.loading || t.isReadOnly() || t.ending == ending {
		return
	}
	t.ending = ending
	a.redraw()
}

// SetLanguage reads the tab in front with the scheme name, "" for plain
// text. The choice is the tab's own.
func (a *App) SetLanguage(name string) {
	t := a.current()
	if t == nil {
		return
	}
	a.setTabLanguage(t, languages.Named(name))
	t.langChosen = true
	a.redraw()
}

// projectHomeURL is the repository the Help menu opens.
const projectHomeURL = "https://github.com/KiLiMe/sumi"

const zoomStep = 10

func (a *App) ZoomIn()    { a.SetZoom(a.current().zoomOf() + zoomStep) }
func (a *App) ZoomOut()   { a.SetZoom(a.current().zoomOf() - zoomStep) }
func (a *App) ResetZoom() { a.SetZoom(100) }

func (a *App) SetZoom(percent int) {
	t := a.current()
	if t == nil {
		return
	}
	percent = clampZoom(percent, a.settings.FontSize)
	if percent == t.zoomOf() {
		return
	}
	t.zoom = percent
	a.redraw()
}

// clampZoom keeps the size a percent of base names within what the window
// can show, and gives back the percent that says that size.
func clampZoom(percent int, base float32) int {
	lo := int(math.Floor(float64(store.MinFontSize) / float64(base) * 100))
	hi := int(math.Ceil(float64(store.MaxFontSize) / float64(base) * 100))
	return min(max(percent, lo), hi)
}

// zoomOf is the zoom of the tab as the status bar says it.
func (t *tab) zoomOf() int {
	if t.zoom <= 0 {
		return 100
	}
	return t.zoom
}

// fontSize is the size the text of the tab is drawn at.
func (t *tab) fontSize(s store.Settings) float32 {
	size := s.FontSize * float32(t.zoomOf()) / 100
	return min(max(size, store.MinFontSize), store.MaxFontSize)
}

// activate brings the tab at index to the front.
func (a *App) activate(index int) {
	defer a.followFindTarget()
	defer func() {
		if a.encodingTarget != nil && a.current() != a.encodingTarget {
			a.closeEncoding()
		}
		if a.syntaxTarget != nil && a.current() != a.syntaxTarget {
			a.closeSyntax()
		}
	}()
	if len(a.tabs) == 0 {
		a.active = -1
		return
	}
	a.active = index
	a.visit++
	a.tabs[index].lastVisit = a.visit
}

// recentTab brings the tab used before the one in front back.
func (a *App) recentTab() {
	best := -1
	for i, t := range a.tabs {
		if i != a.active && (best < 0 || t.lastVisit > a.tabs[best].lastVisit) {
			best = i
		}
	}
	a.SelectTab(best)
}

// enabled says whether an action makes sense in the window as it is.
func (a *App) enabled(id string) bool {
	t := a.current()
	ready := t != nil && !t.loading
	editable := ready && !t.isReadOnly()
	if extraTools[id] != nil {
		return a.extraEnabled(id)
	}
	if transformKind(id) != 0 {
		return editable && !a.dialog.active
	}
	switch id {
	case "delete", "clearDocument":
		return editable && t.doc.RuneCount() > 0
	case "selectWord", "selectLine", "goToSymbol", "copyAll", "syntaxAuto", "syntaxPlain", "customizeSyntax":
		return ready
	case "rectangle", "copyAppend":
		return ready && t.doc.Selection().Start != t.doc.Selection().End
	case "toggleMonitor", "toggleFollow", "toggleAutoReload":
		return a.monitorTarget() != nil
	case "saveCopy", "printFile":
		return ready && !t.preview && !t.reloading && t.paged == nil
	case "openNewWindow", "toggleFavorite", "launchFile", "fileProperties", "copyDirectory":
		return ready && t.path != "" && !t.preview
	case "openSelection":
		return ready && t.doc.Selection().Start != t.doc.Selection().End
	case "selectNextOccurrence":
		return ready && !t.readOnly
	case "completeWord":
		return t.canComplete()
	case "toggleFold", "foldAll", "unfoldAll":
		return ready && !t.preview && t.paged == nil
	case "clearRecentFiles":
		return len(a.settings.RecentFiles) > 0
	case "toggleReadOnly":
		return ready && !t.readOnly && !t.reloading
	case "toggleBlockComment":
		return canBlockComment(t)
	case "jumpBracket", "selectBracket", "toggleBookmark":
		return ready && t.paged == nil
	case "clearBookmarks", "nextBookmark", "previousBookmark":
		return ready && len(t.bookmarkLines()) != 0
	case "undo":
		return editable && t.doc.CanUndo()
	case "redo":
		return editable && t.doc.CanRedo()
	case "replace":
		return ready && t.paged == nil
	case "cut", "paste", "moveLineUp", "moveLineDown", "duplicateLine", "toggleComment", "lineEndingCrLf", "lineEndingLf":
		return editable
	case "saveFile", "saveFileAs":
		return ready && !t.preview && t.paged == nil
	case "copy", "selectAll":
		return ready && t.paged == nil
	case "zoomIn", "zoomOut", "zoomReset", "language", "find", "findNext", "findPrevious", "goToLine",
		"replaceNext", "saveFindText", "findNextSelection", "findPreviousSelection":
		return ready
	case "encoding":
		return editable || ready && t.preview
	case "reloadFile":
		return ready && t.path != ""
	case "copyName", "copyPath", "revealFile":
		return t != nil && t.path != ""
	case "saveAllFiles", "closeAllTabs", "closeTab":
		return t != nil
	case "reopenTab":
		return len(a.closedPaths) > 0
	case "closeOtherTabs", "recentTab", "nextTab", "previousTab":
		return len(a.tabs) > 1
	case "closeTabsLeft", "firstTab":
		return t != nil && a.active > 0
	case "closeTabsRight", "lastTab":
		return t != nil && a.active < len(a.tabs)-1

	}
	return true
}

func (a *App) setDefaultEnding(ending string) {
	next := a.settings
	next.DefaultLineEnding = ending
	a.commitPreferences(next)
}
