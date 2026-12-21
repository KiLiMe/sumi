package ui

import (
	"strings"

	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
	"sumi/internal/languages"
)

type SyntaxDialog struct {
	choiceTree
	Styles        *SyntaxStyleDialog
	Auto, Default bool
}

func NewSyntaxDialog(current string, common []string, auto bool, recent ...string) *SyntaxDialog {
	d := &SyntaxDialog{Auto: auto}
	d.choiceTree = choiceTree{
		groupLabel: func(key string) string {
			if key == "syntaxCommon" || key == "syntaxRecent" {
				return i18n.T(key)
			}
			return key
		},
		searchLabel: "syntaxSearch", empty: "syntaxEmpty",
		apply: "syntaxApply", cancel: "syntaxCancel",
		label: languageLabel, search: searchSyntax,
		expanded: map[string]bool{"syntaxCommon": true, "syntaxRecent": true},
		groups:   []choiceGroup{{"", []string{""}}},
	}
	for _, g := range []choiceGroup{{"syntaxCommon", common}, {"syntaxRecent", recent}} {
		if len(g.names) > 0 {
			d.groups = append(d.groups, g)
		}
	}
	for _, l := range languages.All() {
		key := l.Name[:1]
		if d.groups[len(d.groups)-1].key != key {
			d.groups = append(d.groups, choiceGroup{key: key})
		}
		g := &d.groups[len(d.groups)-1]
		g.names = append(g.names, l.Name)
	}
	d.init(current)
	return d
}

func searchSyntax(q string) []string {
	names := languages.Search(q)
	if strings.Contains(strings.ToLower(languageLabel("")), strings.ToLower(q)) || strings.EqualFold(strings.TrimPrefix(q, "."), "txt") {
		return append([]string{""}, names...)
	}
	return names
}

func (d *SyntaxDialog) Draw(acts Actions) {
	if d.Styles != nil {
		d.Styles.draw(acts)
		return
	}
	d.draw(acts, func() {
		ui.Checkbox(&d.Default, i18n.T("syntaxDefault"))
		ui.Checkbox(&d.Auto, i18n.T("syntaxAuto"))
	})
}
