package app

import (
	"sumi/internal/i18n"
	uiw "sumi/internal/ui"
)

// dialogButton is one answer of a question over the window.
type dialogButton struct {
	label   string
	primary bool
	danger  bool
	run     func()
}

// dialogState is the question in front: its words and what each answer does.
// open is the pointer the drawing side closes when the modal is dismissed.
type dialogState struct {
	open       bool
	active     bool
	title      string
	message    string
	buttons    []dialogButton
	choices    []uiw.SaveChoice
	fields     []uiw.DialogField
	keepDrafts func()
}

// showDialog puts a question over the window. Only one is in front at a
// time: a second replaces the first, which is the answer a window wants when
// a new question arrives from a later action.
func (a *App) showDialog(title, message string, buttons []dialogButton) {
	a.dialog = dialogState{open: true, active: true, title: title, message: message, buttons: buttons}
	a.redraw()
}

// reconcileDialog notices a dismissal the drawing side made by setting the
// open pointer false: Escape or a press on the scrim is a cancel.
func (a *App) reconcileDialog() {
	if a.dialog.active && !a.dialog.open {
		a.finishDialog(nil)
	}
}

// answerDialog runs the answer at index and takes the question down.
func (a *App) answerDialog(index int) {
	if !a.dialog.active || index < 0 || index >= len(a.dialog.buttons) {
		return
	}
	a.finishDialog(a.dialog.buttons[index].run)
}

func (a *App) finishDialog(run func()) {
	a.dialog = dialogState{}
	if run != nil {
		run()
	}
	a.continueDiskChecks()
	a.continueDrop()
	a.restoreEditorFocus()
	a.redraw()
}

// ask asks a yes/no question before the window does something, in the words
// of titleKey and askKey: loss says the yes button throws work away, which
// marks it as the destructive choice and leaves the cursor on cancel.
func (a *App) ask(titleKey, askKey, yesKey string, loss bool, args map[string]any, onYes func()) {
	yes := dialogButton{label: i18n.T(yesKey), run: onYes, danger: loss, primary: !loss}
	cancel := dialogButton{label: i18n.T("cancel")}
	a.showDialog(i18n.T(titleKey), i18n.F(askKey, args), []dialogButton{yes, cancel})
}

// about opens the About dialog.
func (a *App) showAbout() {
	message := i18n.T("appName")
	if version != "" {
		message += "\n" + i18n.F("aboutVersion", map[string]any{"version": version})
	}
	a.showDialog(i18n.T("aboutApp"), message, []dialogButton{
		{label: i18n.T("ok"), primary: true},
	})
}

// checked reports whether a menu item carries a check mark.
func (a *App) checked(id string) bool {
	switch id {
	case "alwaysOnTop":
		return a.alwaysOnTop
	case "toggleMenu":
		return !a.settings.HideMenu
	case "toggleToolbar":
		return a.settings.Toolbar.Visible
	case "toggleStatus":
		return !a.settings.HideStatus
	case "toggleOccurrences":
		return !a.settings.HideOccurrences
	case "syntaxAuto":
		return a.current() != nil && !a.current().langChosen
	case "syntaxPlain":
		return a.current() != nil && a.current().langChosen && a.current().lang == ""
	case "toggleIndentGuides":
		return a.settings.IndentGuides
	case "toggleEOL":
		return a.settings.ShowEOL
	case "toggleWrapSymbols":
		return a.settings.WrapSymbols
	case "toggleColumnGuide":
		return a.settings.ColumnGuide
	case "toggleChangeHistory":
		return a.settings.ChangeHistory
	case "autoComplete":
		return a.settings.AutoComplete
	case "toggleFavorite":
		return a.isFavorite()
	case "toggleMonitor":
		t := a.current()
		return t != nil && t.monitor
	case "toggleAutoReload":
		t := a.current()
		return t != nil && t.autoReload
	case "toggleFollow":
		t := a.current()
		return t != nil && t.follow
	case "toggleReadOnly":
		t := a.current()
		return t != nil && t.isReadOnly()
	case "settingHardTabs":
		return a.settings.HardTabs
	case "settingDetectIndent":
		return a.settings.DetectIndent
	case "settingTrimTrailing":
		return a.settings.TrimTrailingWhitespace
	case "settingFinalNewline":
		return a.settings.InsertFinalNewline
	case "defaultEndingSystem":
		return a.settings.DefaultLineEnding == "system"
	case "defaultEndingLF":
		return a.settings.DefaultLineEnding == "lf"
	case "defaultEndingCRLF":
		return a.settings.DefaultLineEnding == "crlf"
	case "settingResume":
		return a.settings.ResumeSession
	case "settingBackup":
		return a.settings.BackupOnSave
	case "settingKeepUnsaved":
		return a.settings.KeepUnsaved
	case "toggleSide":
		return a.side.shown
	case "toggleWrap":
		return a.settings.Wrap
	case "toggleLineNumbers":
		return a.settings.LineNumbers
	case "toggleWhitespace":
		return a.settings.ShowWhitespace
	case "toggleFullScreen":
		return a.win != nil && a.win.Fullscreen()
	}
	return false
}
