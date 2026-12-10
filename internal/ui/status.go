package ui

import (
	"strconv"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/action"
	"sumi/internal/i18n"
)

// unknownNumber stands in for a count that is not known yet.
const unknownNumber = "…"

// statusBar is the line under the editor, in two clusters: where the caret
// is and how much is selected on the left, the file's format on the right.
// Each field is its own cell, as Notepad4's bar is, and the four that say
// how the file is read and shown open the list of what they can say.
func statusBar(m *Model, acts Actions, menus *barMenus, caret *ui.Memo[caretStats]) {
	ui.Show(func() bool { return current(m) != nil }, func() {
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(26), s.Align(s.Center),
			s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			cell(func() string {
				t := current(m)
				if t == nil {
					return ""
				}
				buf := t.Editor.Buffer
				pos := t.Editor.CursorPos()
				return i18n.F("statusLine", map[string]any{"line": pos.Line + 1, "lines": buf.LineCount()})
			}, s.Palette.TextMuted)
			rule()
			cell(func() string {
				t := current(m)
				if t == nil {
					return ""
				}
				buf := t.Editor.Buffer
				pos := t.Editor.CursorPos()
				return i18n.F("statusColumn", map[string]any{"col": columnOf(buf.Line(pos.Line), pos.Col)})
			}, s.Palette.TextMuted)
			rule()
			cell(func() string {
				stats := caret.Get()
				return i18n.F("statusChars", map[string]any{
					"chars":    number(stats.chars, stats.known),
					"selected": number(stats.selected, stats.known),
				})
			}, s.Palette.TextMuted)
			rule()
			cell(func() string {
				stats := caret.Get()
				return i18n.F("statusWords", map[string]any{
					"words":    number(stats.words, stats.known),
					"selected": number(stats.wordsSel, stats.known),
				})
			}, s.Palette.TextMuted)
			rule()
			cell(func() string {
				stats := caret.Get()
				return i18n.F("statusSelectedLines", map[string]any{"count": number(stats.lines, stats.known)})
			}, s.Palette.TextMuted)
			ui.Show(func() bool { return m.Message.Get() != "" }, func() {
				rule()
				cell(func() string { return m.Message.Get() }, s.Palette.Text)
			})
			ui.Box().Style(s.Grow(1))
			ui.Show(func() bool {
				t := current(m)
				return t != nil && t.Wrap
			}, func() {
				cell(i18n.T("statusWrap"), s.Palette.TextMuted)
				rule()
			})
			choiceCell(func() string {
				if t := current(m); t != nil {
					return languageLabel(t.Language)
				}
				return languageLabel("")
			}, menus.language, func() []choice {
				return languageChoices(acts, currentLanguageOf(currentPeek(m)))
			})
			rule()
			choiceCell(func() string {
				if t := current(m); t != nil {
					return t.Encoding
				}
				return ""
			}, menus.encoding, func() []choice {
				t := currentPeek(m)
				if t == nil {
					return nil
				}
				return encodingChoices(acts, t.Encoding, m.Encodings.Peek())
			})
			rule()
			choiceCell(func() string {
				if t := current(m); t != nil {
					return lineEndingName(t.Ending)
				}
				return ""
			}, menus.ending, func() []choice {
				t := currentPeek(m)
				if t == nil {
					return nil
				}
				return endingChoices(acts, t.Ending)
			})
			rule()
			choiceCell(func() string {
				return i18n.F("statusZoom", map[string]any{"percent": m.Zoom.Get()})
			}, menus.zoom, func() []choice {
				return zoomChoices(acts, m.Zoom.Peek())
			})
			rule()
			cell(func() string {
				t := current(m)
				if t == nil {
					return ""
				}
				t.Editor.Version()
				return i18n.F("statusBytes", map[string]any{"count": number(t.Editor.Buffer.Len(), !t.Loading)})
			}, s.Palette.TextMuted)
		})
	})
}

// currentLanguageOf is the scheme of a tab, "" for plain text.
func currentLanguageOf(t *Tab) string {
	if t == nil {
		return ""
	}
	return t.Language
}

// cell is one field of the bar. Tabular digits keep the fields beside it
// still as the numbers grow and shrink.
func cell[V s.StringValue, C s.ColorValue](text V, color C) ui.Element {
	return ui.Text(text).Style(s.FontSize(11), s.FontFeatures("tnum"), s.SingleLine(true), s.TextColor(color), s.Padding(0, 10))
}

// barMenus remembers which list of the bar is open. It lives with the view
// rather than with the model, which the app builds afresh as a tab moves: a
// list that closed itself as the caret moved would be no use.
type barMenus struct {
	language, encoding, ending, zoom *ui.Signal[bool]
}

// choice is one line of such a list.
type choice struct {
	label   string
	checked bool
	on      func()
}

// choiceCell is a field that opens the list of what it can say, so the
// encoding or the scheme of a file changes where it is read, not two
// menus away. The pointer marks it as a thing to press.
//
// The field is a box rather than the text alone: the whole cell takes the
// pointer, and a press on the padding beside the words counts too.
func choiceCell(text func() string, open *ui.Signal[bool], items func() []choice) {
	e := ui.Box().Style(s.Height(26), s.Padding(0, 10), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.Border)))
	e.OnClick(func() { open.Set(!open.Peek()) })
	e.Children(func() {
		ui.Text(text).Style(s.FontSize(11), s.FontFeatures("tnum"), s.SingleLine(true),
			s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text)))
	})
	ui.Popover(e, open, func(ui.Element) {
		// The editor knows more schemes than fit beside a file, so the
		// list scrolls within the window rather than running off it.
		ui.ScrollView().Style(s.MaxHeight(320)).Children(func() {
			for _, it := range items() {
				choiceItem(it, open)
			}
		})
	})
}

// choiceItem is one line of a list: a tick where the file stands now, and
// the choice to take instead.
func choiceItem(it choice, open *ui.Signal[bool]) {
	entry := ui.Row().Key(it.label).Style(s.Gap(6), s.Padding(5, 10), s.Radius(4), s.Width(170), s.Align(s.Center),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.Accent)))
	entry.OnClick(func() {
		open.Set(false)
		it.on()
	})
	entry.Children(func() {
		mark := ""
		if it.checked {
			mark = "✓"
		}
		ui.Text(mark).Style(s.Width(12), s.FontSize(11),
			s.TextColor(s.Palette.Text), s.Hover(s.TextColor(s.Palette.AccentText)))
		ui.Text(it.label).Style(s.FontSize(12),
			s.TextColor(s.Palette.Text), s.Hover(s.TextColor(s.Palette.AccentText)))
	})
}

// languageLabel names a scheme as the bar shows it: plain text for the tab
// the editor highlights nothing in.
func languageLabel(name string) string {
	if name == "" {
		return i18n.T("statusNoLanguage")
	}
	return name
}

// languageChoices lists the schemes the editor knows, plain text above
// them, as the menu does.
func languageChoices(acts Actions, current string) []choice {
	out := []choice{{label: i18n.T("statusNoLanguage"), checked: current == "", on: func() { acts.Do("language:") }}}
	for _, l := range editor.Languages() {
		out = append(out, choice{label: l.Name, checked: l.Name == current, on: func() { acts.Do("language:" + l.Name) }})
	}
	return out
}

// encodingChoices lists the encodings the file can be written with.
func encodingChoices(acts Actions, current string, names []string) []choice {
	out := make([]choice, 0, len(names))
	for _, name := range names {
		out = append(out, choice{label: name, checked: name == current, on: func() { acts.Do("encoding:" + name) }})
	}
	return out
}

// endingChoices lists the two line endings, running the actions the menu
// already has for them.
func endingChoices(acts Actions, current string) []choice {
	return []choice{
		{label: lineEndingName("\r\n"), checked: current == "\r\n", on: func() { acts.Do("lineEndingCrLf") }},
		{label: lineEndingName("\n"), checked: current != "\r\n", on: func() { acts.Do("lineEndingLf") }},
	}
}

// zoomSteps are the sizes the bar offers, as a percentage of the normal
// one.
var zoomSteps = []int{80, 100, 125, 150}

func zoomChoices(acts Actions, current int) []choice {
	out := make([]choice, 0, len(zoomSteps))
	for _, percent := range zoomSteps {
		out = append(out, choice{
			label:   strconv.Itoa(percent) + "%",
			checked: percent == current,
			on:      func() { acts.Do("zoom:" + strconv.Itoa(percent)) },
		})
	}
	return out
}

// rule separates two fields.
func rule() {
	ui.Box().Style(s.Width(1), s.Height(12), s.Background(s.Palette.Border))
}

// caretStats is what the bar says about the caret and the selection.
type caretStats struct {
	chars    int // characters up to the caret
	selected int // characters selected
	words    int // words in the file
	wordsSel int // words selected
	lines    int // lines the selection spans
	known    bool
}

// caretStatsOf counts the caret and the selection of ed. A text small enough
// is counted as the bar draws; a larger one is read off stats, the count made
// in the background, and says "…" until that count arrives.
func caretStatsOf(ed *editor.State, stats *TextStats) caretStats {
	buf := ed.Buffer
	sel := ed.Selection()
	start, end := sel.Anchor, sel.Head
	if start > end {
		start, end = end, start
	}
	if buf.Len() > CountLimit {
		if stats == nil {
			return caretStats{}
		}
		text := buf.String()
		out := caretStats{
			chars:    stats.CharsTo(text, end),
			selected: stats.CharsBetween(text, start, end),
			words:    stats.Words,
			wordsSel: stats.WordsIn(text, start, end),
			known:    true,
		}
		if start != end {
			out.lines = buf.Pos(end).Line - buf.Pos(start).Line + 1
		}
		return out
	}
	out := caretStats{
		chars:    utf8.RuneCountInString(buf.Slice(0, end)) + 1,
		selected: utf8.RuneCountInString(buf.Slice(start, end)),
		words:    countWords(buf.String()),
		known:    true,
	}
	if start != end {
		out.wordsSel = countWords(buf.Slice(start, end))
		out.lines = buf.Pos(end).Line - buf.Pos(start).Line + 1
	}
	return out
}

// countWords counts the words of text: a run of letters, digits or
// underscores, which is what every editor counts and what a Chinese
// sentence of no spaces counts as one word per run of characters.
func countWords(text string) int {
	words, inWord := 0, false
	for _, r := range text {
		letter := unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
		if letter && !inWord {
			words++
		}
		inWord = letter
	}
	return words
}

// columnOf is the caret's column in characters. Pos.Col counts bytes, which
// run ahead of what the eye sees on any line outside ASCII.
func columnOf(line string, byteCol int) int {
	if byteCol > len(line) {
		byteCol = len(line)
	}
	return utf8.RuneCountInString(line[:byteCol]) + 1
}

// lineEndingName names an ending as the bar shows it.
func lineEndingName(ending string) string {
	if ending == "\r\n" {
		return "CR+LF"
	}
	return "LF"
}

// number formats a count, or the unknown mark when it is not known.
func number(n int, known bool) string {
	if !known {
		return unknownNumber
	}
	return strconv.Itoa(n)
}

// emptyHint fills the window while no file is open: the one thing to do
// next, with the key that does it.
func emptyHint(acts Actions) {
	keys := ""
	if a, ok := action.ByID("openFile"); ok {
		keys = a.Key
	}
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		ui.Text(i18n.T("appName")).Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		ui.Text(i18n.F("emptyHint", map[string]any{"keys": keys})).
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Button(i18n.T("openFile")).OnClick(func() { acts.Do("openFile") })
	})
}
