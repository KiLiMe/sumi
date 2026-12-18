package ui

import (
	"slices"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
	"sumi/internal/languages"
)

type syntaxRow struct {
	group, name string
	header      bool
}
type SyntaxDialog struct {
	Auto, Default bool
	query, filter string
	common, all   []string
	expanded      map[string]bool
	rows          []syntaxRow
	index         int
	list          ui.ListState
	focusSearch   bool
}

const frequent = "*"

var syntaxFile = lineIcon(
	gfx.MoveTo(3, 1), gfx.LineTo(10, 1), gfx.LineTo(13, 4), gfx.LineTo(13, 15), gfx.LineTo(3, 15), gfx.ClosePath(),
	gfx.MoveTo(5.5, 6), gfx.LineTo(10.5, 6), gfx.MoveTo(5.5, 8.5), gfx.LineTo(10.5, 8.5), gfx.MoveTo(5.5, 11), gfx.LineTo(9, 11),
)

func NewSyntaxDialog(current string, common []string, auto bool) *SyntaxDialog {
	d := &SyntaxDialog{Auto: auto, common: common, expanded: map[string]bool{frequent: true}}
	for _, l := range languages.All() {
		d.all = append(d.all, l.Name)
	}
	if current != "" && !slices.Contains(common, current) {
		d.expanded[current[:1]] = true
	}
	d.rebuild()
	for i, r := range d.rows {
		if !r.header && r.name == current {
			d.selectRow(i)
			break
		}
	}
	return d
}

func (d *SyntaxDialog) rebuild() {
	d.rows = nil
	d.filter = strings.TrimSpace(d.query)
	if d.filter != "" {
		if strings.Contains(strings.ToLower(languageLabel("")), strings.ToLower(d.filter)) || strings.EqualFold(strings.TrimPrefix(d.filter, "."), "txt") {
			d.rows = append(d.rows, syntaxRow{})
		}
		for _, name := range languages.Search(d.filter) {
			d.rows = append(d.rows, syntaxRow{name: name})
		}
		return
	}
	d.rows = append(d.rows, syntaxRow{})
	group := func(key string, names []string) {
		d.rows = append(d.rows, syntaxRow{group: key, header: true})
		if d.expanded[key] {
			for _, name := range names {
				d.rows = append(d.rows, syntaxRow{group: key, name: name})
			}
		}
	}
	group(frequent, d.common)
	for names := d.all; len(names) > 0; {
		key := names[0][:1]
		n := 1
		for n < len(names) && strings.HasPrefix(names[n], key) {
			n++
		}
		group(key, names[:n])
		names = names[n:]
	}
}

func (d *SyntaxDialog) selectRow(i int) {
	d.index = max(0, min(i, len(d.rows)-1))
	if len(d.rows) > 0 {
		d.list.ScrollTo(d.index, ui.ListCenter)
	}
}

func (d *SyntaxDialog) Choice() (string, bool) {
	if d.index >= len(d.rows) || d.rows[d.index].header {
		return "", false
	}
	return d.rows[d.index].name, true
}

func (d *SyntaxDialog) activate(acts Actions) {
	if d.index >= len(d.rows) {
		return
	}
	r := d.rows[d.index]
	if !r.header {
		acts.Do("syntaxApply")
		return
	}
	d.expanded[r.group] = !d.expanded[r.group]
	d.rebuild()
}

func (d *SyntaxDialog) key(e gfx.KeyEvent, acts Actions) gfx.EventResult {
	if e.Release {
		return gfx.EventResult{}
	}
	switch e.Key {
	case gfx.KeyUp:
		d.selectRow(d.index - 1)
	case gfx.KeyDown:
		d.selectRow(d.index + 1)
	case gfx.KeyEnter:
		d.activate(acts)
	case gfx.KeyEscape:
		acts.Do("syntaxCancel")
	default:
		return gfx.EventResult{}
	}
	return gfx.EventResult{Handled: true, Repaint: true}
}

func (d *SyntaxDialog) Draw(acts Actions) {
	if ui.Shortcut(0, "escape") {
		acts.Do("syntaxCancel")
		return
	}
	t := ui.PageTheme()
	label := i18n.T("syntaxSearch")
	ui.Column().Fill().Background(t.Background).Pad(12).Gap(7).Children(func() {
		field := ui.TextField(&d.query, label, label).FillWidth().NavigationKeys().AutoFocus().OnKey(func(e gfx.KeyEvent) gfx.EventResult { return d.key(e, acts) })
		if d.focusSearch {
			field = field.RequestFocus()
			d.focusSearch = false
		}
		if strings.TrimSpace(d.query) != d.filter {
			d.rebuild()
			d.selectRow(0)
		}
		if field.Submitted() {
			d.activate(acts)
		}
		ui.Column().FillWidth().Grow(1).Background(t.Card).Radius(4).Pad(3).Children(func() {
			if len(d.rows) == 0 {
				ui.Text(i18n.T("syntaxEmpty")).Color(t.MutedForeground).Pad(6)
				return
			}
			rows := d.rows
			ui.List(&d.list, len(rows), func(row ui.ListRow) {
				row.Element.Height(22)
				r := rows[row.Index]
				ui.Key(r.group + ":" + r.name)
				title := languageLabel(r.name)
				arrow := ""
				pad := float32(5)
				if r.header {
					title = r.group
					if title == frequent {
						title = i18n.T("syntaxCommon")
					}
					arrow = "▸"
					if d.expanded[r.group] {
						arrow = "▾"
					}
				} else if r.group != "" {
					pad += 15
				}
				b := ui.ButtonBase(title).FillWidth().Height(22).MinHeight(0).Label(title).PadLeft(pad).Radius(3).Children(func() {
					ui.Row().FillWidth().Items(ui.Center).Children(func() {
						ui.Text(arrow).FontSize(11).Width(15).Color(t.MutedForeground)
						if r.header {
							ui.Icon(OpenFile).Size(14, 14).Color(t.Primary)
						} else {
							ui.Icon(syntaxFile).Size(14, 14).Color(t.MutedForeground)
						}
						ui.Text(title).FontSize(13).Color(t.Foreground).PadLeft(5)
					})
				})
				if row.Index == d.index {
					b = b.Background(t.Accent)
				} else {
					b = b.Hover(ui.Look{}.Background(t.Hover))
				}
				if b.Clicked() {
					d.focusSearch = true
					d.index = row.Index
					if r.header || b.DoubleClicked() {
						d.activate(acts)
					}
				}
			}).Grow(1).FillWidth()
		})
		ui.Checkbox(&d.Default, i18n.T("syntaxDefault"))
		ui.Checkbox(&d.Auto, i18n.T("syntaxAuto"))
		ui.Row().FillWidth().Gap(8).Children(func() {
			ui.Row().Grow(1)
			_, ok := d.Choice()
			if ui.Button(i18n.T("ok")).Disabled(!ok).Clicked() {
				acts.Do("syntaxApply")
			}
			if ui.Button(i18n.T("cancel")).Outline().Clicked() {
				acts.Do("syntaxCancel")
			}
		})
	})
}
