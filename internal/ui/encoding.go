package ui

import (
	"github.com/vivaui/viva/ui"

	"sumi/internal/codec"
	"sumi/internal/i18n"
)

type EncodingDialog struct {
	choiceTree
	ForNewFiles bool
	Reopen      bool
	canReopen   bool
	reopenOnly  bool
}

func NewEncodingDialog(current codec.Encoding, uses map[string]int, canReopen bool) *EncodingDialog {
	d := &EncodingDialog{canReopen: canReopen}
	d.choiceTree = choiceTree{
		groupLabel: i18n.T, searchLabel: "encodingSearch", empty: "encodingEmpty",
		apply: "encodingApply", cancel: "encodingCancel",
		label:  func(name string) string { return codec.Encoding(name).Label() },
		search: codec.Search, expanded: map[string]bool{"encCommon": true, "encUnicode": true},
	}
	for _, g := range codec.Groups(uses) {
		d.groups = append(d.groups, choiceGroup{g.Key, g.Names})
	}
	d.init(string(current))
	return d
}

func (d *EncodingDialog) ReopenOnly() { d.Reopen = true; d.reopenOnly = true }

func (d *EncodingDialog) Draw(acts Actions) {
	d.draw(acts, func() {
		if d.ForNewFiles {
			ui.Text(i18n.T("defaultEncodingHint")).FontSize(12)
			return
		}
		ui.Row().FillWidth().Children(func() { ui.Radio(&d.Reopen, true, i18n.T("encodingReopen")).Disabled(!d.canReopen) })
		ui.Row().FillWidth().Children(func() { ui.Radio(&d.Reopen, false, i18n.T("encodingConvert")).Disabled(d.reopenOnly) })
	})
}
