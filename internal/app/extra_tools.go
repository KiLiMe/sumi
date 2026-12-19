package app

import (
	"unicode/utf8"

	"github.com/vivaui/viva/text"

	"sumi/internal/i18n"
	"sumi/internal/tools"
)

var extraTools = map[string]func(*App){
	"searchBrowser":       (*App).searchBrowser,
	"openSelectionFolder": (*App).openSelectionFolder,
	"runCommand":          (*App).promptCommand,
	"base64Encode":        convertText("base64Encode"),
	"base64Decode":        convertText("base64Decode"),
	"urlEncode":           convertText("urlEncode"),
	"urlDecode":           convertText("urlDecode"),
	"htmlEscape":          convertText("htmlEscape"),
	"htmlUnescape":        convertText("htmlUnescape"),
	"toBinary":            convertText("toBinary"),
	"toOctal":             convertText("toOctal"),
	"toDecimal":           convertText("toDecimal"),
	"toHex":               convertText("toHex"),
	"toFullWidth":         convertText("toFullWidth"),
	"toHalfWidth":         convertText("toHalfWidth"),
	"toSimplified":        convertText("toSimplified"),
	"toTraditional":       convertText("toTraditional"),
	"jsonFormat":          convertText("jsonFormat"),
	"jsonCompact":         convertText("jsonCompact"),
	"calculateExpression": convertText("calculateExpression"),
}

func (a *App) extraEnabled(id string) bool {
	if a.dialog.active || extraTools[id] == nil {
		return false
	}
	if id == "runCommand" {
		return true
	}
	t := a.current()
	if t == nil || t.loading || t.doc == nil {
		return false
	}
	if id == "searchBrowser" || id == "openSelectionFolder" {
		s := t.doc.Selection()
		return s.Start != s.End
	}
	return !t.isReadOnly()
}

func convertText(id string) func(*App) {
	return func(a *App) {
		a.edit(func(t *tab) {
			d := t.doc
			sel := d.Selection()
			target := sel
			if sel.Start == sel.End {
				target = text.Range{End: d.RuneCount()}
			}
			if target.Start == target.End {
				return
			}
			// Keep synchronous dictionary lookup and expanding encodings bounded.
			if d.ByteOffset(target.End)-d.ByteOffset(target.Start) > 4<<20 {
				a.sayError(i18n.T("transformTooLarge"))
				return
			}
			before := selectedText(d, target)
			result, err := tools.Convert(id, before)
			if err != nil {
				a.sayError(i18n.T("toolInvalid"))
				return
			}
			if result == before {
				return
			}
			after := text.Range{Start: target.Start, End: target.Start + utf8.RuneCountInString(result)}
			if sel.Start == sel.End {
				after.Start = min(sel.Start, after.End)
				after.End = after.Start
			} else if d.Caret() == sel.Start {
				after.Start, after.End = after.End, after.Start
			}
			if err := d.ReplaceRangesWith([]text.Replacement{{Range: target, Text: result}}, text.ReplaceRangesOptions{AfterSelection: &after, RequireUndo: true}); err != nil {
				a.transformError(err)
			}
		})
	}
}
