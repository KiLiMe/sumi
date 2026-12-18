package app

import (
	"strconv"

	"sumi/internal/i18n"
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
	open    bool
	active  bool
	title   string
	message string
	buttons []dialogButton
}

// showDialog puts a question over the window. Only one is in front at a
// time: a second replaces the first, which is the answer a window wants when
// a new question arrives from a later action.
func (a *App) showDialog(title, message string, buttons []dialogButton) {
	a.dialog = dialogState{open: true, active: true, title: title, message: message, buttons: buttons}
	a.redraw()
}

// closeDialog takes the question down without answering it.
func (a *App) closeDialog() {
	a.dialog = dialogState{}
}

// reconcileDialog notices a dismissal the drawing side made by setting the
// open pointer false: Escape or a press on the scrim is a cancel.
func (a *App) reconcileDialog() {
	if a.dialog.active && !a.dialog.open {
		a.dialog = dialogState{}
		a.restoreEditorFocus()
	}
}

// answerDialog runs the answer at index and takes the question down.
func (a *App) answerDialog(index int) {
	if !a.dialog.active || index < 0 || index >= len(a.dialog.buttons) {
		return
	}
	run := a.dialog.buttons[index].run
	a.dialog = dialogState{}
	if run != nil {
		run()
	}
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

// confirmChanges asks whether a tab with changes is saved, discarded or kept
// open, and runs save, discard or nothing on the answer.
func (a *App) confirmChanges(titleKey, questionKey, saveKey string, args map[string]any, save func() bool, discard func()) {
	a.showDialog(i18n.T(titleKey), i18n.F(questionKey, args), []dialogButton{
		{label: i18n.T("discard"), danger: true, run: discard},
		{label: i18n.T("cancel")},
		{label: i18n.T(saveKey), primary: true, run: func() {
			if save() && discard != nil {
				discard()
			}
		}},
	})
}

// checked reports whether a menu item carries a check mark.
func (a *App) checked(id string) bool {
	switch id {
	case "toggleWrap":
		return a.settings.Wrap
	case "toggleSide":
		return false
	case "toggleLineNumbers":
		return a.settings.LineNumbers
	case "toggleWhitespace":
		return a.settings.ShowWhitespace
	case "toggleFullScreen":
		return a.win != nil && a.win.Fullscreen()
	}
	return false
}

func itoa(n int) string { return strconv.Itoa(n) }
