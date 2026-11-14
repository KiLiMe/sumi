package ui

import (
	"github.com/egoist/mygo/ui"

	"wtedit/internal/action"
	"wtedit/internal/i18n"
)

// statusBar is the line under the editor: where the caret is, how much the
// file holds, and what the app has to say.
func statusBar(c *ui.Context, s State, tab Tab) {
	t := c.Theme()
	pos := tab.Editor.CursorPos()
	language := i18n.T("statusNoLanguage")
	if l := tab.Editor.Buffer.Language(); l != nil {
		language = l.Name
	}
	ui.Row(c).FillWidth().Shrink(0).Gap(16).Padding(4, 12).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
		ui.Text(c, i18n.F("statusPosition", map[string]any{"line": pos.Line + 1, "col": pos.Col + 1})).
			FontSize(11).TextColor(t.TextMuted)
		ui.Text(c, i18n.F("statusLines", map[string]any{"count": tab.Editor.Buffer.LineCount()})).
			FontSize(11).TextColor(t.TextMuted)
		if s.Message != "" {
			ui.Text(c, s.Message).FontSize(11).TextColor(t.Text)
		}
		ui.Box(c).Grow(1)
		if s.Tabs[s.Active].Editor.SoftWrap {
			ui.Text(c, i18n.T("statusWrap")).FontSize(11).TextColor(t.TextMuted)
		}
		ui.Text(c, language).FontSize(11).TextColor(t.TextMuted)
	})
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
		ui.Button(c, i18n.T("openFile")).OnClick(acts.OpenFile)
	})
}
