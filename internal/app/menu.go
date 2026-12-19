package app

import (
	"maps"
	"path/filepath"
	"time"

	"github.com/vivaui/viva/text"

	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/languages"
	"sumi/internal/palette"
	"sumi/internal/store"
	"sumi/internal/sys"
)

func init() {
	maps.Copy(actions, extraTools)
	maps.Copy(actions, map[string]func(*App){
		"toggleMenu":        togglePreference(func(s *store.Settings) { s.HideMenu = !s.HideMenu }),
		"toggleStatus":      togglePreference(func(s *store.Settings) { s.HideStatus = !s.HideStatus }),
		"toggleToolbar":     togglePreference(func(s *store.Settings) { s.Toolbar.Visible = !s.Toolbar.Visible }),
		"toggleOccurrences": togglePreference(func(s *store.Settings) { s.HideOccurrences = !s.HideOccurrences }),
		"customizeToolbar":  (*App).customizeToolbar,
		"customizeApply":    (*App).applyCustomize,
		"customizeCancel":   (*App).closeCustomize,
		"printFile":         (*App).printFile,
		"launchFile":        (*App).launchFile,
		"alwaysOnTop":       (*App).toggleAlwaysOnTop,
		"newWindow":         (*App).newWindow,
		"fileProperties":    (*App).fileProperties,
		"customizeSyntax":   (*App).customizeSyntax,
		"syntaxPlain":       func(a *App) { a.SetLanguage("") },
		"syntaxAuto": func(a *App) {
			t := a.current()
			t.langChosen = false
			a.setTabLanguage(t, languages.ForText(t.path, t.doc.String()))
			a.redraw()
		},
		"goToSymbol": func(a *App) { a.listCommands("goToSymbol", a.symbolItems()) },
		"shortcuts":  (*App).showShortcuts,
		"userGuide":  projectLink("/blob/main/docs/使用说明.md"),
		"issues":     projectLink("/issues"),
		"delete":     func(a *App) { a.edit(func(t *tab) { t.doc.DeleteForward() }) },
		"clearDocument": func(a *App) {
			a.edit(func(t *tab) {
				if err := t.doc.ReplaceRangesWith([]text.Replacement{{Range: text.Range{End: t.doc.RuneCount()}}}, text.ReplaceRangesOptions{RequireUndo: true}); err != nil {
					a.transformError(err)
				}
			})
		},
		"copyDirectory": func(a *App) { a.copyPathText(filepath.Dir(a.current().path)) },
		"copyAll": func(a *App) {
			if err := clipboardWrite(a.current().doc.String()); err != nil {
				a.sayError(err.Error())
			}
		},
		"copyAppend": func(a *App) {
			value, err := clipboardRead()
			if err == nil {
				err = clipboardWrite(value + selectionClipboard(a.current().doc))
			}
			if err != nil {
				a.sayError(err.Error())
			}
		},
		"selectLine": selectAtCaret(text.LineRange),
		"selectWord": selectAtCaret(text.WordRange),
		"rectangle": func(a *App) {
			t := a.current()
			r := t.doc.Selection()
			selectRectangle(t.doc, r.Start, r.End, t.tabWidth(a.settings))
			a.redraw()
		},
	})
}

func selectAtCaret(span func(string, int) text.Range) func(*App) {
	return func(a *App) { d := a.current().doc; d.SetSelection(span(d.String(), d.Caret())); a.redraw() }
}

func projectLink(path string) func(*App) {
	return func(a *App) {
		if err := openExternalURL(projectHomeURL + path); err != nil {
			a.sayError(err.Error())
		}
	}
}

func (a *App) fileProperties() {
	path := a.current().path
	st, err := sys.Stat(path)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	a.showDialog(i18n.T("fileProperties"), i18n.F("fileDetails", map[string]any{"path": path, "size": st.Size, "time": time.Unix(0, st.Written).Local().Format(time.DateTime)}), []dialogButton{{label: i18n.T("ok"), primary: true}})
}

func (a *App) showShortcuts() {
	var items []palette.Item
	for _, cmd := range action.All {
		if key := cmd.Shortcut(); key != "" {
			items = append(items, palette.Item{ID: cmd.ID, Title: i18n.T(cmd.ID), Detail: key})
		}
	}
	a.listCommands("shortcuts", items)
}

func (a *App) listCommands(title string, items []palette.Item) {
	a.palette = paletteState{open: true, title: title, all: items}
	a.filterPalette("")
	a.redraw()
}
