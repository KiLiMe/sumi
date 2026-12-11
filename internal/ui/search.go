package ui

import (
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/i18n"
)

const searchHistoryLimit = 12

// rememberSearch puts text at the front of a history, and keeps the list
// short: the newest few are what a user reaches for.
func rememberSearch(history *ui.Signal[[]string], text string) {
	if text == "" {
		return
	}
	list := history.Peek()
	if index := slices.Index(list, text); index >= 0 {
		list = slices.Delete(list, index, index+1)
	}
	list = slices.Insert(list, 0, text)
	if len(list) > searchHistoryLimit {
		list = list[:searchHistoryLimit]
	}
	history.Set(list)
}

type searchAction int

const (
	searchNext searchAction = iota + 1
	searchPrevious
	searchAll
	searchSelectAll
	searchReplaceOne
	searchReplaceAll
	searchReplaceSelection
)

// SearchPanel shares the tool window's query and history between tabs. The
// editor's own finder does the searching, so MyGo owns the highlighting and
// the undo steps; this panel is the window over it.
type SearchPanel struct {
	state *editor.State
	// bar is the editor's find bar, taken as the editor shows it: it holds
	// the finder's state, and the moves over it.
	bar *editor.FindBar

	open, focusQuery bool
	gen              *ui.Signal[int]

	query, replacement    *ui.Signal[string]
	queries, replacements *ui.Signal[[]string]
	caseSensitive         *ui.Signal[bool]
	wholeWord             *ui.Signal[bool]
	regexp                *ui.Signal[bool]
	inSelection           *ui.Signal[bool]
	closeAfter            *ui.Signal[bool]
	monospace             *ui.Signal[bool]
	replacing             *ui.Signal[bool]
	total                 *ui.Signal[string]
	// theme is the window's appearance, "" for the system's, which the
	// panel follows as it changes.
	theme *ui.Signal[string]
}

// NewSearchPanel returns a panel with no finder behind it yet.
func NewSearchPanel() *SearchPanel {
	return &SearchPanel{
		gen:           ui.NewSignal(0),
		query:         ui.NewSignal(""),
		replacement:   ui.NewSignal(""),
		queries:       ui.NewSignalFunc([]string(nil), slices.Equal),
		replacements:  ui.NewSignalFunc([]string(nil), slices.Equal),
		caseSensitive: ui.NewSignal(false),
		wholeWord:     ui.NewSignal(false),
		regexp:        ui.NewSignal(false),
		inSelection:   ui.NewSignal(false),
		closeAfter:    ui.NewSignal(false),
		monospace:     ui.NewSignal(false),
		replacing:     ui.NewSignal(false),
		total:         ui.NewSignal(""),
		theme:         ui.NewSignal(""),
	}
}

// Bind routes the editor's finder through the panel's window while keeping
// MyGo's match highlighting in the editor itself: the editor's own bar is
// made invisible, and the panel shows what it says and does what it takes.
func (p *SearchPanel) Bind(state *editor.State) {
	state.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		bar.Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(0), s.Height(0), s.Overflow(s.Clip)).
			PassThrough(true)
		if p.bar == f {
			return
		}
		p.bar = f
		// The finder is the editor's, and it is there as the editor draws
		// its next frame: the panel is made anew then, with it.
		c := ui.Current()
		c.Post(func() {
			p.sync()
			p.gen.Update(func(n int) int { return n + 1 })
		})
	}
}

// SetTheme gives the panel the window's appearance, "" for the system's.
func (p *SearchPanel) SetTheme(mode string) { p.theme.Set(mode) }

// Open opens the panel over state, replacing or only finding.
func (p *SearchPanel) Open(state *editor.State, replace bool) {
	p.open = true
	p.SetMode(replace)
	p.attach(state, true)
}

// SetMode says whether the panel replaces too, and puts the query in front
// for the typing that follows.
func (p *SearchPanel) SetMode(replace bool) {
	p.replacing.Set(replace)
	p.total.Set("")
	p.focusQuery = true
	// The fields and the buttons are the mode's: the panel is made anew
	// with them, and the query comes back in front.
	p.gen.Update(func(n int) int { return n + 1 })
}

// Close closes the panel, and the finder with it.
func (p *SearchPanel) Close() {
	if !p.open && p.state == nil {
		return
	}
	p.open = false
	p.total.Set("")
	if p.bar != nil {
		p.bar.Close()
	}
	p.state = nil
}

// Follow retargets an open panel when the user switches editor tabs.
func (p *SearchPanel) Follow(state *editor.State) {
	if p.open && p.state != state {
		// The query and the options stay the panel's as it follows another
		// tab: only a panel that opens takes its query from the selection.
		p.attach(state, false)
	}
}

// attach points the panel at state's finder, seeding the finder with what
// the panel holds, and takes what the finder makes of it: a panel that opens
// with no query of its own takes the finder's.
func (p *SearchPanel) attach(state *editor.State, seed bool) {
	if state == nil {
		return
	}
	if p.state != state {
		// The finder behind the panel is the editor's: another editor's
		// comes as that editor draws.
		p.bar = nil
	}
	p.state = state
	p.total.Set("")
	state.Run(editor.Find)
	// A query of the panel's is what it searches for; one that opens with
	// none keeps what the finder took from the selection, which is what
	// the user means to look for.
	if query := p.query.Peek(); !seed || query != "" {
		state.SetFindQuery(editor.FindQuery{
			Text:          query,
			CaseSensitive: p.caseSensitive.Peek(),
			WholeWord:     p.wholeWord.Peek(),
			Regexp:        p.regexp.Peek(),
		})
	}
	// The view is made anew for the tab the panel follows.
	p.gen.Update(func(n int) int { return n + 1 })
	// The editor shows its bar as the next frame is made, which is where
	// the panel takes it: flush that now, before the panel is drawn.
	ui.Flush()
	p.sync()
}

// sync copies what the editor's finder holds into the panel: the bar seeds
// its query from the selection as it opens, which is what the user means.
func (p *SearchPanel) sync() {
	if p.bar == nil {
		return
	}
	p.query.Set(p.bar.Query().Peek())
	p.replacement.Set(p.bar.Replacement().Peek())
	p.caseSensitive.Set(p.bar.CaseSensitive().Peek())
	p.wholeWord.Set(p.bar.WholeWord().Peek())
	p.regexp.Set(p.bar.Regexp().Peek())
	p.inSelection.Set(p.bar.InSelection().Peek())
}

// status is what the finder says of the search, or what the panel counted
// for Find All.
func (p *SearchPanel) status() string {
	if total := p.total.Get(); total != "" {
		return total
	}
	if p.bar != nil {
		return p.bar.Status().Get()
	}
	return ""
}

// invalid is the finder's regular expression that is not one, nil while the
// panel has no finder behind it.
func (p *SearchPanel) invalid() *ui.Signal[bool] {
	if p.bar == nil {
		return nil
	}
	return p.bar.Invalid()
}

// findState is what the panel sets of the finder, as one value so that the
// watch writing it back runs once for a change of any of them.
type findState struct {
	query, replacement                            string
	caseSensitive, wholeWord, regexp, inSelection bool
	replacing                                     bool
}

// push writes the panel's fields to the editor's finder.
func (p *SearchPanel) push() {
	if p.bar == nil {
		return
	}
	pushFindState(p.bar, findState{
		query:         p.query.Peek(),
		replacement:   p.replacement.Peek(),
		caseSensitive: p.caseSensitive.Peek(),
		wholeWord:     p.wholeWord.Peek(),
		regexp:        p.regexp.Peek(),
		inSelection:   p.inSelection.Peek(),
		replacing:     p.replacing.Peek(),
	})
}

// pushFindState writes one state of the panel to a finder.
func pushFindState(bar *editor.FindBar, st findState) {
	bar.Query().Set(st.query)
	bar.Replacement().Set(st.replacement)
	bar.CaseSensitive().Set(st.caseSensitive)
	bar.WholeWord().Set(st.wholeWord)
	bar.Regexp().Set(st.regexp)
	bar.InSelection().Set(st.inSelection)
	bar.Replacing().Set(st.replacing)
}

// submit runs one move of the panel on the editor's finder.
func (p *SearchPanel) submit(action searchAction, closeWindow func()) {
	if p.state == nil || p.bar == nil {
		return
	}
	p.push()
	ui.Flush()
	bar := p.bar
	p.total.Set("")
	before := p.state.Version()
	count, _ := bar.Matches()
	switch action {
	case searchNext:
		bar.Next()
		p.remember()
	case searchPrevious:
		bar.Previous()
	case searchAll:
		p.total.Set(i18n.F("searchTotal", map[string]any{"count": count}))
		return
	case searchSelectAll:
		bar.SelectAll()
		closeWindow()
		return
	case searchReplaceOne:
		bar.Replace()
		p.remember()
	case searchReplaceAll:
		bar.ReplaceAll()
		p.remember()
	case searchReplaceSelection:
		p.inSelection.Set(true)
		p.push()
		ui.Flush()
		bar.ReplaceAll()
		p.remember()
	}
	if p.closeAfter.Peek() && (p.state.Version() != before || count > 0 && (action == searchNext || action == searchPrevious)) {
		closeWindow()
	}
}

// remember keeps the query and the replacement the user just used.
func (p *SearchPanel) remember() {
	rememberSearch(p.queries, p.query.Peek())
	rememberSearch(p.replacements, p.replacement.Peek())
}

// View builds the native tool window's content. The caller owns focus,
// placement and the lifetime of the system window.
func (p *SearchPanel) View(closeWindow func(), switchMode func(bool)) func() {
	return func() {
		c := ui.Current()
		ui.Effect(func() {
			c.SetTheme(fluentTheme(p.theme.Get(), c.Theme().Dark))
		})
		ui.Shortcut(0, ui.KeyEscape, closeWindow)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
			s.Padding(16, 14), s.Gap(12)).Children(func() {
			ui.Dynamic(func() {
				// The panel is made anew as it follows another tab: the
				// finder behind it, and the signals it shows, are that tab's.
				p.gen.Get()
				p.content(closeWindow, switchMode)
			})
		})
	}
}

// content is the panel's fields and its buttons.
func (p *SearchPanel) content(closeWindow func(), switchMode func(bool)) {
	p.watch()
	submit := func(action searchAction) { p.submit(action, closeWindow) }
	ui.Row().Style(s.Gap(14), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(10)).Children(func() {
			p.field("searchText", "searchQueryHistory", p.query, p.queries, p.invalid(), func() {
				switch mods := ui.Current().Modifiers(); {
				case mods&ui.Shift != 0:
					submit(searchPrevious)
				case mods&ui.Alt != 0:
					submit(searchSelectAll)
				default:
					submit(searchNext)
				}
			})
			ui.Show(p.replacing, func() {
				p.field("searchReplacementText", "searchReplacementHistory", p.replacement, p.replacements, nil, func() {
					if ui.Current().Modifiers()&ui.Cmd != 0 {
						submit(searchReplaceAll)
					} else {
						submit(searchReplaceOne)
					}
				})
			})
			p.options()
		})
		ui.Dynamic(func() {
			// The moves that replace are the replacing panel's.
			p.replacing.Get()
			p.buttons(submit)
		})
	})
	ui.Box().Style(s.Grow(1))
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(p.status).Role(ui.RoleStatus).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1))
		ui.Button(func() string {
			if p.replacing.Get() {
				return i18n.T("searchSwitchToFind")
			}
			return i18n.T("searchSwitchToReplace")
		}).Style(s.Height(28)).OnClick(func() { switchMode(!p.replacing.Peek()) })
	})
}

// watch follows the panel's fields into the editor's finder, and the
// finder's answer back into the panel.
func (p *SearchPanel) watch() {
	bar := p.bar
	if bar == nil {
		return
	}
	ui.WatchFunc(func() findState {
		return findState{
			query:         p.query.Get(),
			replacement:   p.replacement.Get(),
			caseSensitive: p.caseSensitive.Get(),
			wholeWord:     p.wholeWord.Get(),
			regexp:        p.regexp.Get(),
			inSelection:   p.inSelection.Get(),
			replacing:     p.replacing.Get(),
		}
	}, func(st, _ findState) {
		pushFindState(bar, st)
	}, func(a, b findState) bool { return a == b })
}

// field is one text of the panel, its history, and the list that puts one
// of the history back in it.
func (p *SearchPanel) field(label, historyLabel string, value *ui.Signal[string], history *ui.Signal[[]string], invalid *ui.Signal[bool], submit func()) {
	ui.Column().Key(label).Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
		name := i18n.T(label)
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text(name).Style(s.Grow(1))
			ui.Button(i18n.T("searchClearHistory")).Style(s.Height(22), s.MinHeight(0), s.Padding(6, 0)).
				Disabled(func() bool { return len(history.Get()) == 0 }).
				OnClick(func() { history.Set(nil) })
		})
		ui.Row().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			in := ui.TextInput(value).OnSubmit(submit)
			if p.focusQuery {
				p.focusQuery = false
				in.SetTextSelection(0, utf8.RuneCountInString(value.Peek()))
				in.AutoFocus()
			}
			el := in.Label(name)
			if invalid != nil {
				el = el.Invalid(invalid)
			}
			el.Style(s.Grow(1), s.MinWidth(0), s.Height(30),
				s.Font(func() string {
					if p.monospace.Get() {
						return "monospace"
					}
					return ""
				}))
			ui.PopoverMenuButton("", func(menu *ui.Menu) {
				for _, entry := range history.Peek() {
					menu.Item(historyPreview(entry)).OnClick(func() { value.Set(entry) })
				}
			}).Label(i18n.T(historyLabel)).Disabled(func() bool { return len(history.Get()) == 0 })
		})
	})
}

func historyPreview(value string) string {
	if value == "" {
		return i18n.T("searchEmptyReplacement")
	}
	value = strings.NewReplacer("\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(value)
	runes := []rune(value)
	if len(runes) > 48 {
		return string(runes[:48]) + "…"
	}
	return value
}

// options are the toggles of the search.
func (p *SearchPanel) options() {
	ui.Row().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
			ui.Checkbox(p.caseSensitive, i18n.T("searchMatchCase"))
			ui.Checkbox(p.wholeWord, i18n.T("searchWholeWord"))
			ui.Checkbox(p.regexp, i18n.T("searchRegexp"))
		})
		ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
			ui.Checkbox(p.inSelection, i18n.T("searchSelectionScope")).Disabled(func() bool {
				if p.state == nil {
					return true
				}
				return !hasScope(p.state)
			})
			ui.Checkbox(p.closeAfter, i18n.T("searchCloseAfter"))
			ui.Checkbox(p.monospace, i18n.T("searchMonospace"))
		})
	})
}

// hasScope reports whether the editor has a selection to search in.
func hasScope(st *editor.State) bool {
	for _, sel := range st.Selections() {
		if sel.Anchor != sel.Head {
			return true
		}
	}
	return false
}

// buttons are the moves of the panel, each lit when it can make it.
func (p *SearchPanel) buttons(submit func(searchAction)) {
	valid := func() bool {
		if p.state == nil || p.bar == nil || p.query.Get() == "" {
			return false
		}
		return !p.bar.Invalid().Get()
	}
	canReplace := func() bool {
		return p.state != nil && p.bar != nil && p.bar.CanReplace()
	}
	ui.Column().Style(s.Width(154), s.NoShrink(true), s.Gap(5), s.Align(s.Stretch)).Children(func() {
		button := func(label string, enabled func() bool, action searchAction) {
			ui.Button(i18n.T(label)).Style(s.Height(29)).KeepFocus().Disabled(func() bool { return !enabled() }).
				OnClick(func() { submit(action) })
		}
		button("findNext", valid, searchNext)
		button("findPrevious", valid, searchPrevious)
		button("searchFindAll", valid, searchAll)
		if p.replacing.Peek() {
			can := func() bool { return canReplace() && valid() }
			button("searchReplaceOnce", can, searchReplaceOne)
			button("searchReplaceAll", can, searchReplaceAll)
			button("searchReplaceInSelection", func() bool {
				return can() && p.state != nil && hasScope(p.state)
			}, searchReplaceSelection)
			return
		}
		button("searchSelectAll", valid, searchSelectAll)
	})
}
