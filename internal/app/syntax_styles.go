package app

import (
	"encoding/json"
	"slices"

	vapp "github.com/vivaui/viva/app"

	"sumi/internal/languages"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

const syntaxFile = "syntax.json"

type syntaxPreferences struct {
	Light, Dark    uiw.SyntaxStyles
	Common, Recent bool
	History        []string
	loaded         bool
	readErr        error
}

func (p *syntaxPreferences) styles(dark bool) *uiw.SyntaxStyles {
	if dark {
		return &p.Dark
	}
	return &p.Light
}

func (p *syntaxPreferences) remember(name string) {
	if name == "" {
		return
	}
	names := []string{name}
	for _, n := range p.History {
		if n != name {
			names = append(names, n)
		}
		if len(names) == 6 {
			break
		}
	}
	p.History = names
}

func (a *App) syntaxPreferences() *syntaxPreferences {
	p := &a.syntaxPrefs
	if p.loaded {
		return p
	}
	*p = syntaxPreferences{Common: true, loaded: true}
	if a.settingsFile != "" {
		data, exists, err := sys.ReadConfig(a.configPath(syntaxFile))
		if err == nil && exists {
			next := *p
			if err = json.Unmarshal(data, &next); err == nil {
				*p = next
			}
		}
		p.readErr = err
	}
	p.Light.Normalize(false)
	p.Dark.Normalize(true)
	history := p.History
	p.History = nil
	for _, n := range history {
		if l := languages.Named(n); l != nil && !slices.Contains(p.History, l.Name) {
			p.History = append(p.History, l.Name)
		}
		if len(p.History) == 6 {
			break
		}
	}
	return p
}

func (a *App) syntaxStyles() *uiw.SyntaxStyles { return a.syntaxPreferences().styles(a.systemDark()) }

func (a *App) saveSyntax(next syntaxPreferences) bool {
	// A history update must never replace unreadable preferences.
	if next.readErr != nil {
		a.sayError(next.readErr.Error())
		return false
	}
	if err := a.writeRuntime(syntaxFile, next); err != nil {
		a.sayError(err.Error())
		return false
	}
	a.syntaxPrefs = next
	return true
}

func (a *App) customizeSyntax() {
	if a.syntaxDialog != nil && a.syntaxDialog.Styles == nil {
		a.closeSyntax()
	}
	if a.syntaxDialog != nil {
		a.syntaxWindow.raise()
		return
	}
	p := a.syntaxPreferences()
	dark := a.systemDark()
	a.syntaxDialog = &uiw.SyntaxDialog{Styles: &uiw.SyntaxStyleDialog{Styles: *p.styles(dark), Dark: dark, Common: p.Common, Recent: p.Recent}}
	config := vapp.Config{Title: toolTitle("customizeSyntax"), Width: 620, Height: 530, MinWidth: 580, MinHeight: 510}
	if !a.openTool(&a.syntaxWindow, store.WindowBounds{}, config, a.syntaxPage, a.closeSyntax) {
		a.syntaxDialog = nil
	}
}
