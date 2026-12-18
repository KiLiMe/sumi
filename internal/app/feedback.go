package app

import (
	"log"
	"time"

	"sumi/internal/i18n"
)

// Confirmations expire independently, so a delayed repaint cannot dismiss
// a later failure. Only the window thread reads the message or deadline.
func (a *App) confirm(line string) {
	const duration = 2 * time.Second
	a.confirmation = line
	a.confirmationUntil = time.Now().Add(duration)
	if a.confirmationTimer != nil {
		a.confirmationTimer.Stop()
	}
	if a.invalid != nil {
		a.confirmationTimer = time.AfterFunc(duration, a.invalid.Invalidate)
	}
	a.redraw()
}

func (a *App) currentConfirmation() string {
	if a.message != "" || a.confirmation == "" || !time.Now().Before(a.confirmationUntil) {
		return ""
	}
	return a.confirmation
}

// say shows line in the status bar until the next message, and logs it: a
// line that went by too fast, or that a crash took away, is still there to
// read afterwards.
func (a *App) say(line string) {
	log.Print(line)
	a.confirmation = ""
	a.messageError = false
	a.message = line
	a.redraw()
}

func (a *App) sayError(line string) {
	a.say(line)
	a.messageError = true
}

func (a *App) copyPathText(value string) {
	if err := clipboardWrite(value); err != nil {
		a.sayError(err.Error())
		return
	}
	a.confirm(i18n.T("copied") + " · " + value)
}
