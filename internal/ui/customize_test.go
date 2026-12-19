package ui

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"

	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/store"
)

func TestCustomizeDraft(t *testing.T) {
	original := store.Toolbar{Buttons: []string{"copy", "paste"}}
	d := NewCustomizeDialog(original)
	d.move(-1)
	d.insert(action.ToolbarSeparator)
	d.insert("cut")
	d.move(1)
	d.remove()
	if !slices.Equal(original.Buttons, []string{"copy", "paste"}) || !slices.Equal(d.Toolbar.Buttons, []string{"paste", "|", "copy"}) {
		t.Fatal(original, d.Toolbar)
	}
	d.query = " CoPy "
	if slices.Contains(d.candidates(), "copy") {
		t.Fatal("duplicate candidate")
	}
	d.remove()
	if !slices.Contains(d.candidates(), "copy") {
		t.Fatal("missing candidate")
	}
	d.remove()
	d.remove()
	d.insert("copy")
	if d.current != 0 || len(d.Toolbar.Buttons) != 1 {
		t.Fatal(d.Toolbar)
	}
}

func TestToolbarPresets(t *testing.T) {
	for count, buttons := range map[int][]string{20: action.ToolbarStandard(), 23: action.ToolbarClassic(), 10: action.ToolbarCompact()} {
		n := 0
		for _, id := range buttons {
			if id != action.ToolbarSeparator {
				n++
			}
		}
		if n != count {
			t.Fatal(buttons, n)
		}
	}
}

type customizeActions struct {
	Actions
	last string
}

func (a *customizeActions) Do(id string) { a.last = id }

func TestCustomizeWindow(t *testing.T) {
	d := NewCustomizeDialog(store.DefaultToolbar())
	acts := new(customizeActions)
	page := ui.NewPage(ui.PageConfig{View: func() { d.Draw(acts) }})
	driver, err := app.NewDriver(desktop.Configure(page, app.Config{Width: 720, Height: 500}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	if err := driver.Type("reloadFile"); err != nil {
		t.Fatal(err)
	}
	if d.query != "reloadFile" {
		t.Fatal(d.query)
	}
	click := func(key string) {
		t.Helper()
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == i18n.T(key) {
				r := hit.Bounds
				if err := driver.Click(r.X+r.Width/2, r.Y+r.Height/2); err != nil {
					t.Fatal(err)
				}
				return
			}
		}
		t.Fatalf("missing %s", key)
	}
	click("toolbarAdd")
	if !slices.Contains(d.Toolbar.Buttons, "reloadFile") {
		t.Fatal(d.Toolbar.Buttons)
	}
	click("toolbarText")
	if !d.Toolbar.ShowText {
		t.Fatal("text disabled")
	}
	click("toolbarReset")
	if d.Toolbar.ShowText || slices.Contains(d.Toolbar.Buttons, "reloadFile") {
		t.Fatal(d.Toolbar)
	}
	click("cancel")
	if acts.last != "customizeCancel" {
		t.Fatal(acts.last)
	}
}
