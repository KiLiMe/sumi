package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"sumi/internal/i18n"
)

// tabStrip is the row of tabs above the editor: the file in front stands
// out, the rest are muted while the pointer leaves them alone, and each
// carries its close button. The row scrolls sideways once the tabs outgrow
// the window, and the one in front comes into view when it changes.
func tabStrip(m *Model, acts Actions) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(4, 8), s.Align(s.Center),
		s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.Gap(4)).Children(func() {
			ui.For(m.Tabs, func(t Tab) int { return t.ID }, func(t Tab) { tabRow(m, acts, t) })
			// The button that opens a tab stands after the last one, in the
			// strip the tabs scroll in, rather than at the window's edge: it
			// belongs to the tabs, not to the bar.
			newTabButton(acts)
		})
	})
}

// tabRow is one tab: its name, the mark of the tab in front under it, and
// the button that closes it.
func tabRow(m *Model, acts Actions, tab Tab) {
	front := ui.NewMemo(func() bool { return m.Active.Get() == tab.ID })
	hover := ui.NewSignal(false)
	closeHover := ui.NewSignal(false)
	row := ui.ButtonBase().
		Style(s.Gap(6), s.Height(32), s.Padding(0, 8), s.Radius(4), s.NoShrink(true), s.MinWidth(76), s.MaxWidth(180),
			s.Cursor(s.CursorPointer),
			s.Background(func() s.Color {
				if front.Get() {
					return s.Palette.Background
				}
				return s.Transparent
			}),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Background(s.Palette.SurfacePressed))).
		Role(ui.RoleTab).Label(tab.Title).AccessSelected(front).
		OnClick(func() { acts.SelectTab(tab.ID) }).
		OnHover(hover.Set)
	// The strip brings the tab in front into view as it changes, and only
	// then: doing it as the view is made would pull the row back from a
	// scroll of the user's own.
	ui.Watch(front.Get, func(on, _ bool) {
		if !on {
			return
		}
		// The row has no place yet as the view is made: it comes into view
		// as the window draws it.
		c := ui.Current()
		c.Post(func() {
			if row.Valid() {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
	})
	// The app counts a text too big for the bar as it draws, a moment
	// after it holds still: the version of the text is what it hears of.
	ui.Watch(tab.Editor.Version, func(_, _ uint64) {
		if tab.Touch != nil {
			tab.Touch()
		}
	})
	row.Children(func() {
		// A name too long for the tab keeps its start and its extension: an
		// end ellipsis could leave the dot of ".md" before the mark, which
		// reads as four dots.
		ui.Text(tab.Title).TruncateMiddle().Style(s.FontSize(12), s.SingleLine(true),
			s.TextColor(func() s.Color {
				if front.Get() {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}),
			s.FontWeight(func() s.Weight {
				if front.Get() {
					return s.Semibold
				}
				return s.Regular
			}))
		ui.Show(func() bool { return front.Get() }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(8), s.Right(8), s.Bottom(0), s.Height(2), s.Radius(1),
				s.Background(s.Palette.Accent)).IgnoreInput(true).AccessHidden(true)
		})
		// Reserve the close target's width even when it shows only the
		// unsaved mark.
		ui.ButtonBase().
			Style(s.Width(22), s.Height(22), s.Padding(0), s.Radius(4), s.NoShrink(true), s.Cursor(s.CursorPointer),
				s.Background(s.Transparent),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Pressed(s.Background(s.Palette.SurfacePressed))).
			Label(i18n.T("closeTab")).OnClick(func() { acts.CloseTab(tab.ID) }).
			OnHover(closeHover.Set).
			Children(func() {
				ui.Text(func() string {
					if hover.Get() || closeHover.Get() {
						return "×"
					}
					// Reading the version follows the edits, so a file that
					// gains or loses its changes takes the mark as it does.
					tab.Editor.Version()
					if tab.Modified != nil && tab.Modified() {
						return "•"
					}
					return ""
				}).Style(s.FontSize(14), s.TextColor(func() s.Color {
					if hover.Get() || closeHover.Get() {
						return s.Palette.TextMuted
					}
					return s.Palette.Accent
				}))
			})
	})
}

// newTabButton is the button that opens a tab.
func newTabButton(acts Actions) {
	label := i18n.T("newFile")
	ui.ButtonBase().
		Style(s.Width(28), s.Height(28), s.Padding(0), s.Radius(4), s.NoShrink(true), s.Cursor(s.CursorPointer),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Background(s.Palette.SurfacePressed))).
		Label(label).Tooltip(label).OnClick(func() { acts.Do("newFile") }).
		Children(func() {
			ui.Icon(newTabIcon()).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		})
}
