package app

import (
	"net/url"
	"path/filepath"
	"strings"
	"unicode"

	"sumi/internal/i18n"
	"sumi/internal/sys"
	"sumi/internal/tools"
	uiw "sumi/internal/ui"
)

func (a *App) searchBrowser() {
	t := a.current()
	query := strings.TrimSpace(selectedText(t.doc, t.doc.Selection()))
	if query == "" || len(query) > 8192 {
		a.sayError(i18n.T("toolInvalid"))
		return
	}
	if err := openExternalURL("https://www.google.com/search?q=" + url.QueryEscape(query)); err != nil {
		a.sayError(err.Error())
	}
}

func (a *App) openSelectionFolder() {
	t := a.current()
	value := strings.TrimSpace(selectedText(t.doc, t.doc.Selection()))
	if len(value) >= 2 && strings.ContainsRune("\"'`", rune(value[0])) && value[0] == value[len(value)-1] {
		value = value[1 : len(value)-1]
	}
	if value == "" || strings.IndexFunc(value, unicode.IsControl) >= 0 || strings.HasPrefix(value, "//") || strings.HasPrefix(value, `\\`) || strings.Contains(value, "://") {
		a.sayError(i18n.T("invalidSelectionTarget"))
		return
	}
	if !filepath.IsAbs(value) && t.path != "" {
		value = filepath.Join(filepath.Dir(t.path), value)
	}
	path, err := filepath.Abs(value)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	info, err := sys.Inspect(path)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	if !info.IsDir() {
		path = filepath.Dir(path)
	}
	a.revealSide()
	a.showSide(path)
}

var startToolProgram = sys.StartProgram

func (a *App) promptCommand() {
	fields := []uiw.DialogField{{Label: i18n.T("commandProgram")}, {Label: i18n.T("commandArgs"), Value: "[]"}}
	// Text field submission invokes button zero. Enter must never launch a program.
	a.showDialog(i18n.T("runCommand"), i18n.T("commandWarning"), []dialogButton{
		{label: i18n.T("cancel"), primary: true},
		{label: i18n.T("commandRun"), danger: true, run: func() {
			program, argv, err := tools.Command(fields[0].Value, fields[1].Value)
			if err != nil {
				a.sayError(i18n.T("toolInvalid"))
				return
			}
			if err := startToolProgram(program, argv); err != nil {
				a.sayError(err.Error())
			}
		}},
	})
	a.dialog.fields = fields
}
