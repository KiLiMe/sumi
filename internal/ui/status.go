package ui

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
	"sumi/internal/languages"
)

// unknownNumber stands in for a count that is not known yet.
const unknownNumber = "…"

// The fields of the status bar that open a choice, indexed in statusOpen.
const (
	statusLanguage = iota
	statusEncoding
	statusEnding
	statusZoom
	statusChoiceCount
)

// statusBar is the line under the editor, in two clusters: where the caret
// is and how much is selected on the left, the file's format on the right.
func statusBar(m *Model, s State, tab Tab, acts Actions) {
	t := *ui.PageTheme()
	text := ""
	caret := 0
	line, col, lines := 1, 1, 1
	readOnly := tab.ReadOnly
	if tab.Doc != nil {
		text = tab.Doc.String()
		caret = tab.Doc.ByteOffset(tab.Doc.Caret())
		// Input may change the document between building State and painting the bar.
		if tab.Stats != nil && tab.Doc.TrackEdits() != tab.StatsVersion {
			tab.Stats = nil
		}
		line, col, lines = position(tab, text, caret)
	}
	idle := s.Message == "" && s.Confirmation == ""
	detailed := ui.SizeClass() >= ui.Expanded && idle
	medium := ui.SizeClass() >= ui.Medium
	language := languageLabel(tab.Language)
	if tab.Unlit {
		language = i18n.F("languageUnlit", map[string]any{"name": language})
	}
	row := ui.Row().FillWidth().Height(26).Items(ui.Center).Background(t.Card)
	ui.Row().FillWidth().Height(1).Background(t.Border)
	row.Children(func() {
		cell(i18n.F("statusLine", map[string]any{"line": line, "lines": lines}), t.MutedForeground).Shrink(0)
		rule(t)
		cell(i18n.F("statusColumn", map[string]any{"col": col}), t.MutedForeground).Shrink(0)
		rule(t)
		if detailed && tab.Doc != nil {
			stats := caretStatsOf(tab, text, caret)
			cell(i18n.F("statusChars", map[string]any{
				"chars":    number(stats.chars, stats.known),
				"selected": number(stats.selected, stats.known),
			}), t.MutedForeground)
			rule(t)
			cell(i18n.F("statusWords", map[string]any{
				"words":    number(stats.words, stats.known),
				"selected": number(stats.wordsSel, stats.known),
			}), t.MutedForeground)
			rule(t)
			cell(i18n.F("statusSelectedLines", map[string]any{"count": number(stats.lines, stats.known)}), t.MutedForeground)
		}
		if s.Message != "" {
			color := t.Foreground
			if s.MessageError {
				color = t.Danger
			}
			ui.Text(s.Message).FontSize(11).Color(color).Grow(1).Ellipsis().EllipsisTooltip(true).PadX(10)
			label := i18n.T("dismissMessage")
			closeBtn := ui.Button(label).Ghost().IconOnly().Tooltip(label).Width(24).Height(22).Pad(0).Shrink(0).Children(func() { ui.Text("×").FontSize(15).Color(t.Foreground) })
			if closeBtn.Clicked() {
				acts.Do("dismissMessage")
			}
		} else if s.Confirmation != "" {
			ui.Text(s.Confirmation).Color(t.Primary).FontSize(11).PadX(10).Grow(1).Ellipsis().EllipsisTooltip(true)
		} else {
			ui.Row().Grow(1)
		}
		if readOnly {
			cell(i18n.T("statusReadOnly"), t.MutedForeground)
			rule(t)
		}
		if !medium && s.Message != "" {
			return
		}
		if tab.Wrap && medium && idle {
			cell(i18n.T("statusWrap"), t.MutedForeground)
			rule(t)
		}
		choiceCell(m, statusLanguage, language, func(menu *ui.MenuItems) {
			if it := menu.Item(i18n.T("statusNoLanguage")).Chosen(tab.Language == ""); it.Clicked() {
				m.statusOpen[statusLanguage] = false
				acts.Do("language:")
			}
			for _, l := range languages.All() {
				if it := menu.Item(l.Name).Chosen(tab.Language == l.Name); it.Clicked() {
					m.statusOpen[statusLanguage] = false
					acts.Do("language:" + l.Name)
				}
			}
		})
		rule(t)
		if readOnly {
			cell(tab.Encoding, t.MutedForeground)
			rule(t)
			cell(lineEndingName(tab.Ending), t.MutedForeground)
		} else {
			choiceCell(m, statusEncoding, tab.Encoding, func(menu *ui.MenuItems) {
				for _, name := range s.Encodings {
					if it := menu.Item(name).Chosen(tab.Encoding == name); it.Clicked() {
						m.statusOpen[statusEncoding] = false
						acts.Do("encoding:" + name)
					}
				}
			})
			rule(t)
			choiceCell(m, statusEnding, lineEndingName(tab.Ending), func(menu *ui.MenuItems) {
				if it := menu.Item(lineEndingName("\r\n")).Chosen(tab.Ending == "\r\n"); it.Clicked() {
					m.statusOpen[statusEnding] = false
					acts.Do("lineEndingCrLf")
				}
				if it := menu.Item(lineEndingName("\n")).Chosen(tab.Ending != "\r\n"); it.Clicked() {
					m.statusOpen[statusEnding] = false
					acts.Do("lineEndingLf")
				}
			})
		}
		rule(t)
		choiceCell(m, statusZoom, i18n.F("statusZoom", map[string]any{"percent": tab.Zoom}), func(menu *ui.MenuItems) {
			for _, step := range []int{80, 100, 125, 150} {
				if it := menu.Item(strconv.Itoa(step) + "%").Chosen(tab.Zoom == step); it.Clicked() {
					m.statusOpen[statusZoom] = false
					acts.Do("zoom:" + strconv.Itoa(step))
				}
			}
		})
		if medium && idle {
			rule(t)
			cell(i18n.F("statusBytes", map[string]any{"count": number(len(text), !tab.Loading)}), t.MutedForeground)
		}
	})
}

func cell(text string, color ui.Color) ui.Box {
	return ui.Text(text).FontSize(11).Color(color).PadX(10).Ellipsis()
}

func rule(t ui.Theme) {
	ui.Row().Width(1).Height(12).Background(t.Border)
}

// position finds the line, column and total line count of a byte offset in
// text that holds \n breaks.
func position(tab Tab, text string, off int) (line, col, lines int) {
	if st := tab.Stats; st != nil {
		i := st.line(off)
		return i + 1, tab.Doc.Caret() - st.Chars[i] - i + 1, len(st.Starts)
	}
	before := text[:off]
	line = strings.Count(before, "\n") + 1
	start := 0
	if line > 1 {
		start = strings.LastIndexByte(before, '\n') + 1
	}
	col = tab.Doc.Caret() - tab.Doc.RuneIndex(start) + 1
	lines = line + strings.Count(text[off:], "\n")
	return
}

// caretStats is what the bar says about the caret and the selection.
type caretStats struct {
	chars    int
	selected int
	words    int
	wordsSel int
	lines    int
	known    bool
}

func caretStatsOf(tab Tab, text string, caret int) caretStats {
	out := caretStats{known: true}
	start, end := caret, caret
	if tab.Doc != nil {
		sel := tab.Doc.Selection()
		start = tab.Doc.ByteOffset(sel.Start)
		end = tab.Doc.ByteOffset(sel.End)
		if start > end {
			start, end = end, start
		}
	}
	if len(text) > CountLimit {
		if tab.Stats == nil {
			return caretStats{}
		}
		// Selection endpoints already count runes, including line breaks.
		sel := tab.Doc.Selection()
		last := tab.Stats.line(end)
		out.chars = sel.End - last + 1
		out.selected = out.chars - 1 - (sel.Start - tab.Stats.line(start))
		out.words = tab.Stats.Words
		out.wordsSel = tab.Stats.WordsIn(text, start, end)
		out.lines = tab.Stats.LinesIn(start, end)
		return out
	}
	out.chars = utf8.RuneCountInString(text[:end]) + 1
	out.selected = utf8.RuneCountInString(text[start:end])
	out.words = countWords(text)
	if start != end {
		out.wordsSel = countWords(text[start:end])
		out.lines = strings.Count(text[start:end], "\n") + 1
	}
	return out
}

func countWords(text string) int {
	words, inWord := 0, false
	for _, r := range text {
		letter := isWordRune(r)
		if letter && !inWord {
			words++
		}
		inWord = letter
	}
	return words
}

func lineEndingName(ending string) string {
	if ending == "\r\n" {
		return "CR+LF"
	}
	return "LF"
}

func number(n int, known bool) string {
	if !known {
		return unknownNumber
	}
	return strconv.Itoa(n)
}

func languageLabel(name string) string {
	if name == "" {
		return i18n.T("statusNoLanguage")
	}
	return name
}

// choiceCell is a status bar field that opens the list of what it can say, so
// the encoding or the scheme of a file changes where it is read.
func choiceCell(m *Model, index int, text string, build func(*ui.MenuItems)) {
	btn := ui.Button(text).Text().Small().Height(22).MinHeight(0).PadX(8).
		Label(text).Tooltip(text)
	if btn.Clicked() {
		for i := range m.statusOpen {
			if i != index {
				m.statusOpen[i] = false
			}
		}
		m.statusOpen[index] = !m.statusOpen[index]
	}
	ui.Menu(btn, &m.statusOpen[index], build)
}
