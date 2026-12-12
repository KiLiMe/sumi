package ui

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"sumi/internal/i18n"
)

const searchHistoryLimit = 12

func rememberSearch(history *[]string, text string) {
	if index := slices.Index(*history, text); index >= 0 {
		*history = slices.Delete(*history, index, index+1)
	}
	*history = slices.Insert(*history, 0, text)
	if len(*history) > searchHistoryLimit {
		*history = slices.Delete(*history, searchHistoryLimit, len(*history))
	}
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

type searchResult struct {
	status     string
	count      int
	invalid    bool
	canReplace bool
	hasScope   bool
}

// SearchPanel shares the tool window's query and history between tabs. Finder
// operations run in the editor's frame so MyGo owns highlighting and undo.
type SearchPanel struct {
	state                                         *editor.State
	open, replacing, focusQuery                   bool
	query                                         editor.FindQuery
	replacement                                   string
	queries, replacements                         []string
	inSelection, monospace, closeAfter, showTotal bool
	selections                                    []editor.Selection
	observed                                      []editor.Selection
	version                                       uint64
	pending                                       searchAction
	result                                        searchResult
}

// Bind routes the editor's finder through the tool window while retaining
// MyGo's match highlighting in the editor itself.
func (p *SearchPanel) Bind(state *editor.State, changed func(), closeWindow func()) {
	state.RenderFindBar = func(_ *ui.Context, bar ui.Element, f *editor.FindBar) {
		bar.Absolute().Left(0).Top(0).Size(0, 0).Clip().PassThrough()
		if !p.open || p.state != state {
			*f.InSelection() = false
			f.Close()
			return
		}
		p.update(f, changed, closeWindow)
	}
}

func (p *SearchPanel) Open(state *editor.State, replace bool) {
	if !p.open {
		p.open = true
		p.attach(state)
	}
	p.SetMode(replace)
}

func (p *SearchPanel) SetMode(replace bool) {
	p.replacing = replace
	p.focusQuery = true
}

func (p *SearchPanel) Close() {
	p.open = false
	p.state = nil
	p.pending = 0
	p.result = searchResult{}
}

// Follow retargets an open tool window when the user switches editor tabs: it
// shows the query that tab was searched with, since what one file is searched
// for is not what the next one is (ADR-025).
func (p *SearchPanel) Follow(state *editor.State) {
	if p.open && p.state != state {
		p.attach(state)
	}
}

// attach points the panel at a tab: the text it shows is the tab's own, and the
// options — case, word, regular expression — are the window's, since they say
// how to search rather than what for. The histories stay the window's too: they
// are what has been looked for, not what is being looked for here.
func (p *SearchPanel) attach(state *editor.State) {
	p.state = state
	p.pending = 0
	p.showTotal = false
	p.inSelection = false
	p.selections = nil
	p.observed = nil
	if state == nil {
		return
	}
	p.version = state.Buffer.Version()
	p.observed = state.Selections()
	p.selections = scopeOf(p.observed)
	p.query.Text = state.FindQuery().Text
	state.SetFindQuery(p.query)
	state.Run(editor.Find)
}

// scopeOf is the selections a replace in the selection may touch: the ones
// that select something, on a copy, since the editor owns the slice it gave.
func scopeOf(selections []editor.Selection) []editor.Selection {
	return slices.DeleteFunc(slices.Clone(selections), func(s editor.Selection) bool { return s.Anchor == s.Head })
}

func (p *SearchPanel) update(f *editor.FindBar, changed, closeWindow func()) {
	if p.state.FindQuery() != p.query {
		p.state.SetFindQuery(p.query)
	}
	*f.Replacement() = p.replacement
	if p.version != p.state.Buffer.Version() {
		p.inSelection = false
		p.selections = nil
		p.version = p.state.Buffer.Version()
	}
	// Main-window selection changes can set a new scope while the tool is open.
	selection := p.state.Selections()
	if !slices.Equal(selection, p.observed) {
		p.observed = selection
		p.selections = scopeOf(selection)
		p.inSelection = false
	}
	if p.inSelection && !*f.InSelection() {
		p.state.SetSelections(p.selections...)
		p.observed = p.state.Selections()
	}
	*f.InSelection() = p.inSelection

	action := p.pending
	p.pending = 0
	count, _ := f.Matches()
	if action != 0 && p.query.Text != "" && f.Err() == nil {
		if p.run(f, action, count) {
			f.Close()
			closeWindow()
			return
		}
		if p.version != p.state.Buffer.Version() {
			// A replacement changed the text under the scope: the selections
			// it named are gone, and the placement is the user's again.
			p.selections = nil
			p.inSelection = false
			*f.InSelection() = false
			p.version = p.state.Buffer.Version()
		}
		p.observed = p.state.Selections()
		count, _ = f.Matches()
	}
	status := f.Status()
	if p.showTotal && f.Err() == nil {
		status = i18n.F("searchTotal", map[string]any{"count": count})
	}
	result := searchResult{status, count, f.Err() != nil, f.CanReplace(), len(p.selections) != 0}
	if result != p.result {
		p.result = result
		changed()
	}
}

func (p *SearchPanel) run(f *editor.FindBar, action searchAction, count int) bool {
	replacing := action >= searchReplaceOne
	if replacing && !f.CanReplace() {
		return false
	}
	rememberSearch(&p.queries, p.query.Text)
	if replacing {
		rememberSearch(&p.replacements, p.replacement)
	}
	before := p.state.Buffer.Version()
	switch action {
	case searchNext:
		f.Next()
	case searchPrevious:
		f.Previous()
	case searchAll:
		p.showTotal = true
	case searchSelectAll:
		if count > 0 {
			f.SelectAll()
			return true
		}
	case searchReplaceOne:
		f.Replace()
	case searchReplaceAll:
		f.ReplaceAll()
	case searchReplaceSelection:
		if len(p.selections) > 0 {
			// The scope is the selections taken when the tool was opened, not
			// whatever a replacement left behind, and the bar's own flag goes
			// back to the user's choice afterwards.
			if !*f.InSelection() {
				p.state.SetSelections(p.selections...)
				*f.InSelection() = true
			}
			f.ReplaceAll()
			*f.InSelection() = p.inSelection
		}
	}
	return p.closeAfter && (p.state.Buffer.Version() != before || count > 0 && (action == searchNext || action == searchPrevious))
}

// View builds the native tool window's content. The caller owns focus,
// placement and the lifetime of the system window.
func (p *SearchPanel) View(c *ui.Context, theme string, refresh, closeWindow func(), switchMode func(bool)) {
	t := fluentTheme(theme, c.Theme().Dark)
	c.SetTheme(t)
	if c.Shortcut(0, ui.KeyEscape) {
		closeWindow()
		return
	}
	before, replacement, scope := p.query, p.replacement, p.inSelection
	submit := func(action searchAction) {
		if p.state != nil {
			p.pending = action
			refresh()
		}
	}
	ui.Column(c).Fill().Background(t.Background).Padding(16, 14).Gap(12).Children(func() {
		ui.Row(c).Gap(14).FillWidth().Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(10).Children(func() {
				p.field(c, "searchText", "searchQueryHistory", &p.query.Text, &p.queries, p.result.invalid, p.focusQuery, func() {
					switch mods := c.Modifiers(); {
					case mods&ui.Shift != 0:
						submit(searchPrevious)
					case mods&ui.Alt != 0:
						submit(searchSelectAll)
					default:
						submit(searchNext)
					}
				})
				if p.replacing {
					p.field(c, "searchReplacementText", "searchReplacementHistory", &p.replacement, &p.replacements, false, false, func() {
						if c.Modifiers()&ui.Cmd != 0 {
							submit(searchReplaceAll)
						} else {
							submit(searchReplaceOne)
						}
					})
				}
				p.options(c)
			})
			p.buttons(c, submit)
		})
		ui.Box(c).Grow(1)
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, p.result.status).Role(ui.RoleStatus).TextColor(t.TextMuted).Grow(1)
			label := "searchSwitchToReplace"
			if p.replacing {
				label = "searchSwitchToFind"
			}
			if ui.Button(c, i18n.T(label)).Height(28).Clicked() {
				switchMode(!p.replacing)
			}
		})
	})
	if before != p.query || replacement != p.replacement || scope != p.inSelection {
		p.showTotal = false
		refresh()
	}
}

func (p *SearchPanel) field(c *ui.Context, label, historyLabel string, value *string, history *[]string, invalid, focus bool, submit func()) {
	ui.Column(c.Key(label)).Gap(4).FillWidth().Children(func() {
		name := i18n.T(label)
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, name).Grow(1)
			if ui.Button(c, i18n.T("searchClearHistory")).Height(22).MinHeight(0).Padding(6, 0).Disabled(len(*history) == 0).Clicked() {
				*history = nil
			}
		})
		ui.Row(c).Gap(6).FillWidth().Children(func() {
			in := ui.TextInput(c, value).Label(name).Grow(1).MinWidth(0).Height(30).Invalid(invalid)
			if p.monospace {
				in.Font("monospace")
			}
			if focus {
				p.focusQuery = false
				in.Focus().SetTextSelection(0, utf8.RuneCountInString(*value))
			}
			if in.Submitted() {
				submit()
			}
			ui.PopoverMenuButton(c, "", func(menu *ui.Menu) {
				for _, entry := range *history {
					if menu.Item(historyPreview(entry)).Chosen() {
						*value = entry
					}
				}
			}).Label(i18n.T(historyLabel)).Disabled(len(*history) == 0)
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

func (p *SearchPanel) options(c *ui.Context) {
	ui.Row(c).Gap(12).FillWidth().Children(func() {
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Checkbox(c, &p.query.CaseSensitive, i18n.T("searchMatchCase"))
			ui.Checkbox(c, &p.query.WholeWord, i18n.T("searchWholeWord"))
			ui.Checkbox(c, &p.query.Regexp, i18n.T("searchRegexp"))
		})
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Checkbox(c, &p.inSelection, i18n.T("searchSelectionScope")).Disabled(!p.result.hasScope)
			ui.Checkbox(c, &p.closeAfter, i18n.T("searchCloseAfter"))
			ui.Checkbox(c, &p.monospace, i18n.T("searchMonospace"))
		})
	})
}

func (p *SearchPanel) buttons(c *ui.Context, submit func(searchAction)) {
	ui.Column(c).Width(154).Shrink(0).Gap(5).AlignItems(ui.Stretch).Children(func() {
		button := func(label string, enabled bool, action searchAction) {
			if ui.Button(c, i18n.T(label)).Height(29).KeepFocus().Disabled(!enabled).Clicked() {
				submit(action)
			}
		}
		valid := p.state != nil && p.query.Text != "" && !p.result.invalid
		button("findNext", valid, searchNext)
		button("findPrevious", valid, searchPrevious)
		button("searchFindAll", valid, searchAll)
		if !p.replacing {
			button("searchSelectAll", p.result.count > 0, searchSelectAll)
			return
		}
		canReplace := p.result.canReplace && p.result.count > 0
		button("searchReplaceOnce", canReplace, searchReplaceOne)
		button("searchReplaceAll", canReplace, searchReplaceAll)
		button("searchReplaceInSelection", valid && p.result.canReplace && p.result.hasScope, searchReplaceSelection)
	})
}
