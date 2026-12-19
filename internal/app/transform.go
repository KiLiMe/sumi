package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vivaui/viva/text"

	"sumi/internal/i18n"
	"sumi/internal/transform"
	uiw "sumi/internal/ui"
)

type editKind int

const (
	lineEdit editKind = iota + 1
	caseEdit
	tabEdit
	wrapEdit
	insertEdit
)

func transformKind(id string) editKind {
	switch id {
	case "sortAsc", "sortDesc", "sortNatural", "sortIgnoreCase", "sortShuffle", "uniqueLines", "removeRepeated", "removeUnique",
		"modifyLines", "removeBlank", "mergeBlank", "trimLeading", "trimTrailing", "compressSpaces", "joinLines", "splitLines":
		return lineEdit
	case "upperCase", "lowerCase", "invertCase", "titleCase", "sentenceCase":
		return caseEdit
	case "tabsToSpaces", "spacesToTabs":
		return tabEdit
	case "encloseSelection":
		return wrapEdit
	case "insertDate", "insertDateTime", "insertUTC", "insertUnix", "insertMillis", "insertMicros", "insertNanos", "insertGUID":
		return insertEdit
	}
	return 0
}

func (a *App) runTransform(id string, kind editKind) {
	doc := a.current().doc
	if id != "modifyLines" && kind != wrapEdit {
		a.applyTransform(id, kind, "", "")
		return
	}
	sel := doc.Selection()
	message := "transformSelected"
	if kind == wrapEdit {
		message = "transformEnclose"
	} else if sel.Start == sel.End {
		message = "transformWhole"
	}
	fields := []uiw.DialogField{{Label: i18n.T("transformPrefix")}, {Label: i18n.T("transformSuffix")}}
	a.showDialog(i18n.T(id), i18n.T(message), []dialogButton{
		{label: i18n.T("ok"), primary: true, run: func() {
			if t := a.current(); t != nil && t.doc == doc && doc.Selection() == sel {
				a.applyTransform(id, kind, fields[0].Value, fields[1].Value)
			}
		}}, {label: i18n.T("cancel")},
	})
	a.dialog.fields = fields
}

// An end at column zero belongs to the next line and must not include it.
func wholeLines(doc *text.Editor, sel text.Range) text.Range {
	s := doc.String()
	start, end := doc.ByteOffset(sel.Start), doc.ByteOffset(sel.End)
	start = strings.LastIndexByte(s[:start], '\n') + 1
	if end > 0 && s[end-1] != '\n' {
		if n := strings.IndexByte(s[end:], '\n'); n >= 0 {
			end += n + 1
		} else {
			end = len(s)
		}
	}
	return text.Range{Start: doc.RuneIndex(start), End: doc.RuneIndex(end)}
}

func (a *App) applyTransform(id string, kind editKind, prefix, suffix string) {
	a.edit(func(t *tab) {
		doc := t.doc
		sel := doc.Selection()
		target := sel
		empty := sel.Start == sel.End
		if empty && kind != wrapEdit && kind != insertEdit {
			target = text.Range{End: doc.RuneCount()}
		} else if kind == lineEdit {
			target = wholeLines(doc, sel)
		}
		// Undo must retain at least the removed text. Check that lower bound
		// before allocating a potentially much larger table of lines.
		if target.End-target.Start > 1<<20 {
			err := doc.ValidateReplaceRanges([]text.Replacement{{Range: target}}, text.ReplaceRangesOptions{RequireUndo: true})
			if err != nil {
				a.transformError(err)
				return
			}
		}
		before := selectedText(doc, target)
		var result string
		switch kind {
		case lineEdit:
			if id == "modifyLines" {
				rows := strings.Count(strings.TrimSuffix(before, "\n"), "\n") + 1
				if len(prefix)+len(suffix) > (maxOpenBytes-len(before))/rows {
					a.sayError(i18n.T("transformTooLarge"))
					return
				}
			}
			result = transform.Lines(before, id, prefix, suffix)
		case caseEdit:
			result = transform.ChangeCase(before, id)
		case tabEdit:
			left := doc.String()[:doc.ByteOffset(target.Start)]
			result = transform.Tabs(before, left[strings.LastIndexByte(left, '\n')+1:], t.tabWidth(a.settings), id == "tabsToSpaces")
		case wrapEdit:
			result = prefix + before + suffix
		case insertEdit:
			result = insertion(id, time.Now())
		}
		if result == before {
			return
		}
		after := text.Range{Start: target.Start, End: target.Start + utf8.RuneCountInString(result)}
		switch {
		case kind == insertEdit:
			after.Start = after.End
		case kind == wrapEdit:
			after.Start += utf8.RuneCountInString(prefix)
			after.End -= utf8.RuneCountInString(suffix)
		case empty:
			after.Start = min(sel.Start, after.End)
			after.End = after.Start
		}
		if !empty && doc.Caret() == sel.Start {
			after.Start, after.End = after.End, after.Start
		}
		err := doc.ReplaceRangesWith([]text.Replacement{{Range: target, Text: result}}, text.ReplaceRangesOptions{AfterSelection: &after, RequireUndo: true})
		if err != nil {
			a.transformError(err)
		}
	})
}

func (a *App) transformError(err error) {
	if errors.Is(err, text.ErrUndoBudget) {
		a.sayError(i18n.T("transformTooLarge"))
	} else {
		a.sayError(err.Error())
	}
}

func insertion(id string, now time.Time) string {
	switch id {
	case "insertDate":
		return now.Format(time.DateOnly)
	case "insertDateTime":
		return now.Format(time.DateTime)
	case "insertUTC":
		return now.UTC().Format(time.RFC3339)
	case "insertUnix":
		return strconv.FormatInt(now.Unix(), 10)
	case "insertMillis":
		return strconv.FormatInt(now.UnixMilli(), 10)
	case "insertMicros":
		return strconv.FormatInt(now.UnixMicro(), 10)
	case "insertNanos":
		return strconv.FormatInt(now.UnixNano(), 10)
	case "insertGUID":
		var b [16]byte
		rand.Read(b[:])
		b[6] = b[6]&0x0f | 0x40
		b[8] = b[8]&0x3f | 0x80
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	}
	return ""
}
