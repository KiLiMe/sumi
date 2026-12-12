package ui

import (
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/languages"
)

// unknownNumber stands in for a count that is not known yet.
const unknownNumber = "…"

// statusBar is the line under the editor, in two clusters: where the caret
// is and how much is selected on the left, the file's format on the right.
// Each field is its own cell, as Notepad4's bar is, and the four that say
// how the file is read and shown open the list of what they can say.
func statusBar(c *ui.Context, s State, tab Tab, m *barMenus, acts Actions) {
	t := c.Theme()
	buf := tab.Editor.Buffer
	pos := tab.Editor.CursorPos()
	width, _ := c.Size()
	detailed := width >= 800
	// The scheme is known by its name; the bar and its list show the name of
	// the language of the window for the tab that has none, and a scheme the
	// text is too long a line for says so beside its name.
	language := languageLabel(tab.Language)
	if tab.Unlit {
		language = i18n.F("languageUnlit", map[string]any{"name": language})
	}
	row := ui.Row(c).FillWidth().Shrink(0).Height(26).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
	row.Children(func() {
		cell(c, i18n.F("statusLine", map[string]any{"line": pos.Line + 1, "lines": buf.LineCount()}), t.TextMuted)
		rule(c, t)
		cell(c, i18n.F("statusColumn", map[string]any{"col": columnOf(buf.Line(pos.Line), pos.Col)}), t.TextMuted)
		rule(c, t)
		if detailed {
			stats := caretStatsOf(tab.Editor, tab.Stats)
			cell(c, i18n.F("statusChars", map[string]any{
				"chars":    number(stats.chars, stats.known),
				"selected": number(stats.selected, stats.known),
			}), t.TextMuted)
			rule(c, t)
			cell(c, i18n.F("statusWords", map[string]any{
				"words":    number(stats.words, stats.known),
				"selected": number(stats.wordsSel, stats.known),
			}), t.TextMuted)
			rule(c, t)
			cell(c, i18n.F("statusSelectedLines", map[string]any{"count": number(stats.lines, stats.known)}), t.TextMuted)
		}
		if s.Message != "" {
			if detailed {
				rule(c, t)
			}
			cell(c, s.Message, t.Text).Grow(1).MaxWidth(max(80, width-710)).Tooltip(s.Message)
		}
		ui.Box(c).Grow(1)
		if tab.Editor.ReadOnly {
			cell(c, i18n.T("statusReadOnly"), t.TextMuted)
			rule(c, t)
		}
		if tab.Editor.SoftWrap && width >= 650 {
			cell(c, i18n.T("statusWrap"), t.TextMuted)
			rule(c, t)
		}
		choiceCell(c, t, language, &m.language, languageChoices(acts, tab.Language))
		rule(c, t)
		if tab.Editor.ReadOnly {
			cell(c, tab.Encoding, t.TextMuted)
			rule(c, t)
			cell(c, lineEndingName(tab.Ending), t.TextMuted)
			rule(c, t)
		} else {
			choiceCell(c, t, tab.Encoding, &m.encoding, encodingChoices(acts, tab.Encoding, s.Encodings))
			rule(c, t)
			choiceCell(c, t, lineEndingName(tab.Ending), &m.ending, endingChoices(acts, tab.Ending))
			rule(c, t)
		}
		choiceCell(c, t, i18n.F("statusZoom", map[string]any{"percent": tab.Zoom}), &m.zoom, zoomChoices(acts, tab.Zoom))
		if width >= 650 {
			rule(c, t)
			cell(c, i18n.F("statusBytes", map[string]any{"count": number(buf.Len(), !tab.Loading)}), t.TextMuted)
		}
	})
}

// cell is one field of the bar. Tabular digits keep the fields beside it
// still as the numbers grow and shrink.
func cell(c *ui.Context, text string, color ui.Color) ui.Element {
	return ui.Text(c, text).FontSize(11).FontFeatures("tnum").SingleLine().TextColor(color).Padding(0, 10)
}

// barMenus remembers which list of the bar is open. It lives with the view
// rather than with State, which the app builds afresh every frame: a list
// that closed itself as the caret moved would be no use.
type barMenus struct {
	language, encoding, ending, zoom bool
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
func choiceCell(c *ui.Context, t *ui.Theme, text string, open *bool, items []choice) {
	e := ui.Box(c).Height(26).Padding(0, 10).Center()
	if e.Hovered() {
		e.Background(t.Border)
	}
	e.OnClick(func() { *open = !*open })
	e.Children(func() {
		color := t.TextMuted
		if e.Hovered() {
			color = t.Text
		}
		ui.Text(c, text).FontSize(11).FontFeatures("tnum").SingleLine().TextColor(color)
	})
	ui.Popover(c, e, open, func() {
		// The editor knows more schemes than fit beside a file, so the
		// list scrolls within the window rather than running off it.
		ui.Scroll(c).MaxHeight(320).Children(func() {
			for _, it := range items {
				choiceItem(c, t, it, open)
			}
		})
	})
}

// choiceItem is one line of a list: a tick where the file stands now, and
// the choice to take instead.
func choiceItem(c *ui.Context, t *ui.Theme, it choice, open *bool) {
	entry := ui.Row(c.Key(it.label)).Gap(6).Padding(5, 10).Radius(4).Width(170).
		AlignItems(ui.Center)
	if entry.Hovered() {
		entry.Background(t.Accent)
	}
	if entry.Clicked() {
		*open = false
		it.on()
	}
	entry.Children(func() {
		color := t.Text
		if entry.Hovered() {
			color = t.AccentText
		}
		mark := ""
		if it.checked {
			mark = "✓"
		}
		ui.Text(c, mark).Width(12).FontSize(11).TextColor(color)
		ui.Text(c, it.label).FontSize(12).TextColor(color)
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
	for _, l := range languages.All() {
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
func rule(c *ui.Context, t *ui.Theme) {
	ui.Box(c).Width(1).Height(12).Background(t.Border)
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
	out := caretStats{known: true}
	if buf.Len() > CountLimit {
		if stats == nil {
			return caretStats{}
		}
		text := buf.String()
		out.chars = stats.CharsTo(text, end)
		out.selected = stats.CharsBetween(text, start, end)
		out.words = stats.Words
		out.wordsSel = stats.WordsIn(text, start, end)
	} else {
		out.chars = utf8.RuneCountInString(buf.Slice(0, end)) + 1
		out.selected = utf8.RuneCountInString(buf.Slice(start, end))
		out.words = countWords(buf.String())
		if start != end {
			out.wordsSel = countWords(buf.Slice(start, end))
		}
	}
	if start != end {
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
func emptyHint(c *ui.Context, acts Actions) {
	t := c.Theme()
	keys := ""
	if a, ok := action.ByID("openFile"); ok {
		keys = a.Key
	}
	ui.Column(c).Grow(1).FillWidth().Center().Gap(12).Children(func() {
		ui.Text(c, i18n.T("appName")).FontSize(20).Bold().TextColor(t.TextMuted)
		ui.Text(c, i18n.F("emptyHint", map[string]any{"keys": keys})).
			FontSize(12).TextColor(t.TextMuted)
		ui.Button(c, i18n.T("openFile")).OnClick(func() { acts.Do("openFile") })
	})
}
