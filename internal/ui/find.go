package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
	"sumi/internal/search"
)

// FindState is the find, replace and go-to-line state of one tab, kept across
// frames: the search session that holds the two fields, the options and the
// matches, and what the dialog shows.
type FindState struct {
	Help      string
	Open      bool
	Replacing bool
	GotoOpen  bool
	// Goto and GotoColumn are the line and column fields of the go-to-line bar.
	// Goto also accepts the legacy "line:column" form when GotoColumn is empty.
	Goto        string
	GotoColumn  string
	GotoLines   int
	GotoInvalid bool
	GotoInline  bool
	// Notice is the line the dialog says after an action, "" for none.
	Notice string
	// Session holds the query, replacement, options, scope and matches.
	Session search.Session
	// QueryField and ReplacementField are the dialog's fields, bound to the
	// session's editors once, where the tab is made.
	QueryField       ui.Field
	ReplacementField ui.Field
	// FindHistoryOpen and ReplaceHistoryOpen say whether the history menu of
	// the query or replacement field is down.
	FindHistoryOpen    bool
	ReplaceHistoryOpen bool
	// FocusQuery, FocusReplacement and FocusGoto ask the drawing side to put
	// the keyboard in that field once it exists.
	FocusQuery       bool
	FocusReplacement bool
	FocusGoto        bool
	// NoWrap, CloseAfter and Monospace are the dialog's behavioural options.
	NoWrap            bool
	CloseAfter        bool
	CloseAfterReplace bool
	Monospace         bool
	// SelectionScope is the selection the editor held when the dialog opened,
	// in bytes: what Selection only and In Selection work on. HasSelection
	// says there was one.
	SelectionScope search.Match
	HasSelection   bool
	// ReplaceInitialized says the replace dialog has been used, so F4 knows
	// there is a replacement text to apply.
	ReplaceInitialized bool

	lastQuery   string
	lastOptions search.Options
}

// LoadOptions sets the dialog's options from the remembered ones and settles
// what the next change of options is compared against.
func (f *FindState) LoadOptions(options search.Options, noWrap, closeAfter, closeAfterReplace, monospace bool) {
	f.Session.Options = options
	f.NoWrap, f.Monospace = noWrap, monospace
	f.CloseAfter, f.CloseAfterReplace = closeAfter, closeAfterReplace
	f.lastOptions = options
}

// normalizeOptions keeps the mutually exclusive check boxes consistent the
// way the dialog does: turning a regular expression on clears wildcards and
// backslash transformation, and turning either of those on clears the
// expression. It compares against the options of the last frame so it knows
// which box was just turned on.
func (f *FindState) normalizeOptions() {
	current, previous := f.Session.Options, f.lastOptions
	switch {
	case current.Regexp && !previous.Regexp:
		current.TransformBackslashes = false
		current.Wildcard = false
	case current.TransformBackslashes && !previous.TransformBackslashes, current.Wildcard && !previous.Wildcard:
		current.Regexp = false
	}
	if current != f.Session.Options {
		f.Session.Options = current
	}
}

// applyScope gives the session the selection captured when the dialog opened
// while Selection only is on.
func (f *FindState) applyScope() {
	if f.Session.Scoped && f.HasSelection {
		f.Session.Scope = f.SelectionScope
	} else if f.Session.Scoped {
		f.Session.Scoped = false
	}
	if !f.Session.Scoped {
		f.Session.Scope = search.Match{}
	}
}

// Sync drops stale highlights without scanning the document or moving the caret.
func (f *FindState) Sync(ed *text.Editor) bool {
	value := ed.String()
	edited := f.Session.TextChanged(value)
	if edited {
		f.HasSelection = false
		f.SelectionScope = search.Match{}
		f.Session.Scoped = false
	}
	f.normalizeOptions()
	f.applyScope()
	query, options := f.Session.Query.String(), f.Session.Options
	stale := f.Session.Searched() && !f.Session.Current(value)
	if edited || stale || query != f.lastQuery || options != f.lastOptions {
		f.Notice = ""
	}
	f.lastQuery, f.lastOptions = query, options
	if edited || stale {
		f.Session.Reset(value)
	}
	return stale
}

func (f *FindState) Search(ed *text.Editor) {
	f.Sync(ed)
	f.Session.Update(ed.String())
}

// SetQuery puts value in the query field and reads it as plain text: what
// Save Find Text and the find-selection commands do. It clears the expression
// and backslash options, as Notepad4 clears the regular expression flags when
// it copies a selection into the search field.
func (f *FindState) SetQuery(value string) {
	f.QueryField.SetText(value)
	f.Session.Options.Regexp = false
	f.Session.Options.Wildcard = false
	f.Session.Options.TransformBackslashes = false
	f.Notice = ""
}

// CloseDialog takes the dialog down and forgets the transient state of this
// opening: notices, open menus and the captured selection. The two fields and
// the options stay, as Notepad4's dialog keeps them for F3 and the next open.
func (f *FindState) CloseDialog() {
	f.Help = ""
	f.Open = false
	f.Replacing = false
	f.Notice = ""
	f.FocusQuery, f.FocusReplacement = false, false
	f.FindHistoryOpen, f.ReplaceHistoryOpen = false, false
	f.Session.Scoped = false
	f.Session.Scope = search.Match{}
	f.SelectionScope = search.Match{}
	f.HasSelection = false
}

type FindHistory struct{ Queries, Replacements []string }

func ToolWaiting(loading bool) {
	key := "toolWaiting"
	if loading {
		key = "loadingFile"
	}
	ui.Column().Fill().Center().Background(ui.PageTheme().Background).Children(func() { ui.Text(i18n.T(key)) })
}

func FindPage(tab Tab, s FindHistory, acts Actions) {
	f := tab.Find
	if f.Help != "" {
		searchHelpPage(f)
		return
	}
	for _, key := range []struct {
		mods    gfx.Modifiers
		key, id string
	}{
		{ui.Primary, "f", "find"}, {ui.Primary, "h", "replace"},
		{0, "f3", "findNext"}, {ui.Shift, "f3", "findPrevious"},
		{0, "f4", "replaceNext"}, {0, "escape", "findClose"},
	} {
		if ui.Shortcut(key.mods, key.key) {
			acts.Do(key.id)
			if !f.Open {
				return
			}
		}
	}
	ui.Key(tab.Key)
	ui.Column().Fill().Background(ui.PageTheme().Background).Pad(10).Gap(6).Children(func() {
		ui.Row().FillWidth().Height(ui.PageBounds().Height - 52).Gap(10).Children(func() {
			ui.Scroll().Grow(1).FillHeight().Scrollbars().Children(func() {
				ui.Column().FillWidth().Gap(4).PadRight(6).Children(func() {
					findField(f, s, acts, false)
					if f.Replacing {
						findField(f, s, acts, true)
					}
					findOptions(f)
				})
			})
			ui.Scroll().Width(142).FillHeight().Scrollbars().Children(func() { findButtons(f, tab, acts) })
		})
		findStatusRow(f, tab, acts)
	})
}

// findField declares one of the two fields: its name, its history menu and
// the button that empties the history.
func findField(f *FindState, s FindHistory, acts Actions, replacement bool) {
	labelKey := "searchText"
	history, kind := s.Queries, "q"
	if replacement {
		labelKey = "searchReplacementText"
		history, kind = s.Replacements, "r"
	}
	label := i18n.T(labelKey)
	ui.Key(labelKey)
	ui.Column().FillWidth().Gap(1).Children(func() {
		ui.Row().FillWidth().Items(ui.Center).Gap(8).Children(func() {
			ui.Text(label).FontSize(12)
			if replacement {
				searchHelpButton(f, "helpReplacement")
			}
			ui.Row().Grow(1)
			empty := len(history) == 0
			if ui.Button(i18n.T("searchClearHistory")).Ghost().Small().MinHeight(0).Height(20).PadX(4).Disabled(empty).Clicked() {
				acts.Do("findClearHistory:" + kind)
			}
		})
		ui.Row().FillWidth().Gap(6).Items(ui.Center).Children(func() {
			searchInput(f, acts, replacement)
			historyButton(f, s, acts, replacement)
		})
	})
}

func searchInput(f *FindState, acts Actions, replacement bool) {
	label := i18n.T("searchText")
	if replacement {
		label = i18n.T("searchReplacementText")
	}
	var field ui.Box
	if replacement {
		field = ui.TextField(&f.ReplacementField, label, label).FillWidth()
	} else {
		field = ui.TextField(&f.QueryField, label, label).FillWidth().Invalid(f.Session.Err() != nil || (f.Session.Searched() && !f.Session.Empty() && len(f.Session.Matches()) == 0))
	}
	field = field.OnKey(findFieldKey(acts, replacement))
	if f.Monospace {
		field = field.Mono()
	}
	if !replacement && f.FocusQuery {
		field = field.RequestFocus()
		f.FocusQuery = false
	}
	if replacement && f.FocusReplacement {
		field = field.RequestFocus()
		f.FocusReplacement = false
	}
}

func historyButton(f *FindState, s FindHistory, acts Actions, replacement bool) {
	historyOpen, history, kind := &f.FindHistoryOpen, s.Queries, "q"
	historyLabel := i18n.T("searchQueryHistory")
	if replacement {
		historyLabel = i18n.T("searchReplacementHistory")
		historyOpen, history, kind = &f.ReplaceHistoryOpen, s.Replacements, "r"
	}
	button := ui.Button(historyLabel).Outline().IconOnly().Width(32).Height(32).Children(func() {
		ui.Icon(chevronDown).Size(14, 14)
	})
	if button.Clicked() {
		*historyOpen = !*historyOpen
	}
	ui.Menu(button, historyOpen, func(menu *ui.MenuItems) {
		if len(history) == 0 {
			menu.Item(i18n.T("searchEmptyHistory")).Disabled(true)
			return
		}
		for i, entry := range history {
			if menu.Item(historyPreview(entry)).Clicked() {
				acts.Do("findHistory:" + kind + ":" + strconv.Itoa(i))
			}
		}
	})
}

// chevronDown is the small arrow of the history menu button.
var chevronDown = gfx.Icon{
	ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(6, 9), gfx.LineTo(12, 15), gfx.LineTo(18, 9),
	},
}

// historyPreview shortens a remembered query for the history menu, showing
// control characters as escapes the way Notepad4's combo box does.
func historyPreview(value string) string {
	value = strings.NewReplacer("\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(value)
	runes := []rune(value)
	if len(runes) > 48 {
		return string(runes[:48]) + "…"
	}
	return value
}

// findFieldKey handles the named keys the dialog's fields own: Enter runs the
// default action of the field, Escape closes, and F3/F4 step. Ctrl+F and
// Ctrl+H are printable chords and hang off the window's shortcuts.
func findFieldKey(acts Actions, replacement bool) func(gfx.KeyEvent) gfx.EventResult {
	return func(ev gfx.KeyEvent) gfx.EventResult {
		if ev.Release {
			return gfx.EventResult{}
		}
		shift := ev.Modifiers&gfx.ModifierShift != 0
		primary := ev.Modifiers&(gfx.ModifierControl|gfx.ModifierMeta) != 0
		alt := ev.Modifiers&gfx.ModifierAlt != 0
		handled := gfx.EventResult{Handled: true, Repaint: true}
		switch {
		case ev.Key == gfx.KeyEscape:
			acts.Do("findClose")
			return handled
		case ev.Key == gfx.KeyF3 && !primary && !alt:
			if shift {
				acts.Do("findPrevious")
			} else {
				acts.Do("findNext")
			}
			return handled
		case ev.Key == gfx.KeyF4 && !primary && !alt:
			acts.Do("replaceNext")
			return handled
		case ev.Key == gfx.KeyEnter && !alt:
			switch {
			case replacement && primary:
				acts.Do("findReplaceAll")
			case replacement:
				acts.Do("findReplace")
			case shift:
				acts.Do("findPrevious")
			default:
				acts.Do("findNext")
			}
			return handled
		}
		return gfx.EventResult{}
	}
}

// Keep matching and behavior options together when the groups stack.
func findOptions(f *FindState) {
	option := func(value *bool, label, topic string) {
		ui.Row().Items(ui.Center).Gap(2).Children(func() { ui.Checkbox(value, i18n.T(label)); searchHelpButton(f, topic) })
	}
	matching := func() {
		ui.Checkbox(&f.Session.Options.CaseSensitive, i18n.T("searchMatchCase"))
		ui.Checkbox(&f.Session.Options.WholeWord, i18n.T("searchWholeWord"))
		ui.Checkbox(&f.Session.Options.WordStart, i18n.T("searchWordStart"))
		option(&f.Session.Options.Regexp, "searchRegexp", "helpRegexp")
		ui.Checkbox(&f.Session.Options.DotAll, i18n.T("searchRegexDotAll"))
		option(&f.Session.Options.TransformBackslashes, "searchTransformBackslashes", "helpEscapes")
	}
	behavior := func() {
		option(&f.Session.Options.Wildcard, "searchWildcard", "helpWildcard")
		ui.Checkbox(&f.NoWrap, i18n.T("searchNoWrap"))
		if f.Replacing {
			ui.Checkbox(&f.CloseAfterReplace, i18n.T("searchCloseAfterReplace"))
		} else {
			ui.Checkbox(&f.CloseAfter, i18n.T("searchCloseAfter"))
		}
		ui.Checkbox(&f.Monospace, i18n.T("searchMonospace"))
		ui.Checkbox(&f.Session.Scoped, i18n.T("searchSelectionScope")).Disabled(!f.HasSelection)
	}
	// Long translated labels need the full field width on small windows.
	if ui.PageBounds().Width < 540 {
		ui.Column().FillWidth().Gap(2).Children(func() {
			matching()
			behavior()
		})
		return
	}
	ui.Row().FillWidth().Gap(6).Children(func() {
		ui.Column().Grow(1).Gap(0).Children(matching)
		ui.Column().Grow(1).Gap(0).Children(behavior)
	})
}

// findStatusRow shows the count, the error or the last notice, and the button
// that switches between the find and replace dialogs.
func findStatusRow(f *FindState, tab Tab, acts Actions) {
	t := *ui.PageTheme()
	ui.Row().FillWidth().Items(ui.Center).Gap(10).Children(func() {
		status, danger := findStatus(f, tab)
		color := t.MutedForeground
		if danger {
			color = t.Danger
		}
		ui.Text(status).FontSize(12).Color(color).Grow(1).Ellipsis()
		label := i18n.T("searchSwitchToReplace")
		if f.Replacing {
			label = i18n.T("searchSwitchToFind")
		}
		if ui.Button(label).Outline().Small().Height(24).Clicked() {
			if f.Replacing {
				acts.Do("find")
			} else {
				acts.Do("replace")
			}
		}
	})
}

// findStatus is the dialog's status line and whether it is a failure.
func findStatus(f *FindState, tab Tab) (string, bool) {
	if f.Session.Err() != nil {
		return i18n.T("searchInvalidRegex"), true
	}
	if f.Notice != "" {
		return f.Notice, false
	}
	if f.Session.Empty() || !f.Session.Searched() {
		return "", false
	}
	current, total := 0, 0
	if tab.Doc != nil {
		current, total = f.Session.Position(tab.Doc)
	}
	if total == 0 {
		return i18n.T("searchNoResults"), true
	}
	totalText := strconv.Itoa(total)
	if f.Session.Truncated() {
		totalText += "+"
	}
	return fmt.Sprintf("%d / %s", current, totalText), false
}

// findButtons declares the action buttons in the dialog's right column.
func findButtons(f *FindState, tab Tab, acts Actions) {
	canFind := !f.Session.Empty() && f.Session.Err() == nil
	canReplace := canFind && !tab.ReadOnly
	ui.Column().FillWidth().Gap(4).Children(func() {
		if ui.Button(i18n.T("findNext")).FillWidth().PadX(4).Disabled(!canFind).Clicked() {
			acts.Do("findNext")
		}
		if ui.Button(i18n.T("findPrevious")).Outline().FillWidth().PadX(4).Disabled(!canFind).Clicked() {
			acts.Do("findPrevious")
		}
		if ui.Button(i18n.T("searchFindAll")).Outline().FillWidth().PadX(4).Disabled(!canFind || tab.PagedMode || tab.Paged != nil).Clicked() {
			acts.Do("findAll")
		}
		if f.Replacing {
			if ui.Button(i18n.T("searchReplace")).Outline().FillWidth().PadX(4).Disabled(!canReplace).Clicked() {
				acts.Do("findReplace")
			}
			if ui.Button(i18n.T("searchReplaceAll")).Outline().FillWidth().PadX(4).Disabled(!canReplace).Clicked() {
				acts.Do("findReplaceAll")
			}
			if ui.Button(i18n.T("searchReplaceInSelection")).Outline().FillWidth().PadX(4).Disabled(!canReplace || !f.HasSelection).Clicked() {
				acts.Do("findReplaceInSelection")
			}
		}
		if ui.Button(i18n.T("searchClose")).Outline().FillWidth().PadX(4).Clicked() {
			acts.Do("findClose")
		}
	})
}

func gotoFields(f *FindState, acts Actions) {
	t := *ui.PageTheme()
	gotoKey := func(ev gfx.KeyEvent) gfx.EventResult {
		switch ev.Key {
		case gfx.KeyEnter:
			acts.Do("goToLineApply")
			return gfx.EventResult{Handled: true, Repaint: true}
		case gfx.KeyEscape:
			acts.Do("goToLineClose")
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{}
	}
	ui.Text(i18n.T("goToLineLabel")).FontSize(11).Color(t.MutedForeground)
	field := ui.TextField(&f.Goto, i18n.T("goToLineNumber"), i18n.T("goToLinePlaceholder")).Width(130).OnKey(gotoKey)
	if f.FocusGoto {
		field = field.RequestFocus()
		f.FocusGoto = false
	}
	ui.TextField(&f.GotoColumn, i18n.T("goToColumnNumber"), i18n.T("goToColumnPlaceholder")).Width(130).OnKey(gotoKey)
	if f.GotoInvalid {
		ui.Text(i18n.T("goToLineInvalid")).FontSize(11).Color(t.Danger)
	} else if f.GotoLines > 0 {
		ui.Text(i18n.F("goToLineRange", map[string]any{"max": f.GotoLines})).FontSize(11).Color(t.MutedForeground)
	}
}

// GotoPage draws the independent go-to-line window, matching the compact
// utility-window interaction used by the find dialog.
func GotoPage(f *FindState, acts Actions) {
	if f == nil || !f.GotoOpen {
		return
	}
	ui.Column().Fill().Pad(16).Gap(12).Children(func() {
		ui.Text(i18n.T("goToLineLabel")).FontSize(16)
		ui.Row().Items(ui.Center).Gap(8).Children(func() { gotoFields(f, acts) })
	})
}

// gotoBar keeps the headless driver and embedded test page useful when no
// application window exists. Native runs use GotoPage in a separate window.
func gotoBar(f *FindState, acts Actions) {
	if f == nil || !f.GotoOpen || !f.GotoInline {
		return
	}
	ui.Row().FillWidth().PadX(8).PadTop(6).Items(ui.Center).Gap(8).Children(func() {
		ui.Row().Grow(1)
		gotoFields(f, acts)
	})
}
