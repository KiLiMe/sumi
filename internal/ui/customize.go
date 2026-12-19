package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/store"
)

type CustomizeDialog struct {
	Toolbar            store.Toolbar
	query, filter      string
	available, current int
	left, right        ui.ListState
}

func NewCustomizeDialog(current store.Toolbar) *CustomizeDialog {
	// Moving and deleting items mutate the slice even when the dialog is canceled.
	current.Buttons = slices.Clone(current.Buttons)
	d := &CustomizeDialog{Toolbar: current}
	d.selectCurrent(len(current.Buttons) - 1)
	return d
}

func (d *CustomizeDialog) candidates() []string {
	q := strings.ToLower(strings.TrimSpace(d.query))
	return slices.DeleteFunc(action.ToolbarCandidates(), func(id string) bool {
		return slices.Contains(d.Toolbar.Buttons, id) || (q != "" && !strings.Contains(strings.ToLower(id), q) && !strings.Contains(strings.ToLower(i18n.T(id)), q))
	})
}

func (d *CustomizeDialog) selectCurrent(i int) {
	d.current = min(max(i, 0), len(d.Toolbar.Buttons)-1)
	if d.current >= 0 {
		d.right.ScrollTo(d.current, ui.ListCenter)
	}
}

func (d *CustomizeDialog) insert(id string) {
	i := d.current + 1
	d.Toolbar.Buttons = slices.Insert(d.Toolbar.Buttons, i, id)
	d.selectCurrent(i)
}

func (d *CustomizeDialog) remove() {
	d.Toolbar.Buttons = slices.Delete(d.Toolbar.Buttons, d.current, d.current+1)
	d.selectCurrent(d.current)
}

func (d *CustomizeDialog) move(delta int) {
	b := d.Toolbar.Buttons
	i, j := d.current, d.current+delta
	b[i], b[j] = b[j], b[i]
	d.selectCurrent(j)
}

func (d *CustomizeDialog) Draw(acts Actions) {
	if ui.Shortcut(0, "escape") {
		acts.Do("customizeCancel")
		return
	}
	t := ui.PageTheme()
	ui.Column().Fill().Background(t.Background).Pad(14).Gap(10).Children(func() {
		ui.Row().FillWidth().Gap(6).Children(func() {
			for _, p := range []struct {
				key     string
				buttons func() []string
			}{{"toolbarStandard", action.ToolbarStandard}, {"toolbarClassic", action.ToolbarClassic}, {"toolbarCompact", action.ToolbarCompact}} {
				if ui.Button(i18n.T(p.key)).Outline().Clicked() {
					d.Toolbar.Buttons = p.buttons()
					d.selectCurrent(0)
				}
			}
			ui.Row().Grow(1)
			if ui.Button(i18n.T("toolbarReset")).Outline().Clicked() {
				d.Toolbar = store.DefaultToolbar()
				d.selectCurrent(0)
			}
		})
		label := i18n.T("toolbarSearch")
		ui.TextField(&d.query, label, label).FillWidth().AutoFocus().OnKey(func(e gfx.KeyEvent) gfx.EventResult {
			if !e.Release && e.Key == gfx.KeyEscape {
				acts.Do("customizeCancel")
				return gfx.EventResult{Handled: true}
			}
			return gfx.EventResult{}
		})
		ids := d.candidates()
		if d.query != d.filter {
			d.filter = d.query
			d.available = 0
			d.left.ScrollTo(0, ui.ListStart)
		}
		d.available = max(0, min(d.available, len(ids)-1))
		ui.Row().FillWidth().Grow(1).Gap(10).Children(func() {
			customizeList("toolbarAvailable", ids, &d.left, &d.available)
			ui.Column().Width(124).Gap(6).Children(func() {
				button := func(key string, disabled bool) bool {
					return ui.Button(i18n.T(key)).Outline().FillWidth().Disabled(disabled).Clicked()
				}
				if button("toolbarAdd", len(ids) == 0) {
					d.insert(ids[d.available])
				}
				if button("toolbarRemove", d.current < 0) {
					d.remove()
				}
				if button("toolbarSeparator", false) {
					d.insert(action.ToolbarSeparator)
				}
				if button("toolbarUp", d.current <= 0) {
					d.move(-1)
				}
				if button("toolbarDown", d.current < 0 || d.current+1 >= len(d.Toolbar.Buttons)) {
					d.move(1)
				}
			})
			customizeList("toolbarCurrent", d.Toolbar.Buttons, &d.right, &d.current)
		})
		ui.Row().FillWidth().Items(ui.Center).Gap(10).Children(func() {
			ui.Checkbox(&d.Toolbar.Visible, i18n.T("toggleToolbar"))
			ui.Checkbox(&d.Toolbar.ShowText, i18n.T("toolbarText"))
			ui.Row().Grow(1)
			label := i18n.T("toolbarSize")
			ui.Text(label)
			ui.Select(&d.Toolbar.IconSize, []int{16, 18, 20, 22, 24, 28, 32}, strconv.Itoa).Width(80).Label(label)
		})
		ui.Row().FillWidth().Gap(8).Children(func() {
			ui.Row().Grow(1)
			if ui.Button(i18n.T("cancel")).Outline().Clicked() {
				acts.Do("customizeCancel")
			}
			if ui.Button(i18n.T("ok")).Clicked() {
				acts.Do("customizeApply")
			}
		})
	})
}

func customizeList(key string, ids []string, state *ui.ListState, index *int) {
	t := ui.PageTheme()
	ui.Column().Grow(1).FillHeight().Gap(5).Children(func() {
		ui.Text(i18n.T(key))
		ui.Column().FillWidth().Grow(1).Background(t.Card).Radius(4).Pad(3).Children(func() {
			if len(ids) == 0 {
				if key == "toolbarAvailable" {
					ui.Text(i18n.T("toolbarEmpty")).Color(t.MutedForeground)
				}
				return
			}
			ui.List(state, len(ids), func(row ui.ListRow) {
				row.Element.Height(26)
				id := ids[row.Index]
				ui.Key(key + strconv.Itoa(row.Index))
				if id == action.ToolbarSeparator {
					id = "toolbarSeparator"
				}
				label := i18n.T(id)
				b := ui.ButtonBase(label).FillWidth().Height(26).MinHeight(0).PadLeft(6).Radius(3).Children(func() { ui.Text(label).FontSize(13) })
				if row.Index == *index {
					b = b.Background(t.Accent)
				} else {
					b = b.Hover(ui.Look{}.Background(t.Hover))
				}
				if b.Clicked() {
					*index = row.Index
				}
			}).Grow(1).FillWidth()
		})
	})
}
