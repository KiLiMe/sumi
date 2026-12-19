package ui

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"

	"sumi/internal/action"
	"sumi/internal/i18n"
	"sumi/internal/store"
)

func TestToolbarFit(t *testing.T) {
	items := toolbarEntries([]string{"|", "openFile", "|", "|", "unknown", "saveFile", "|"}, 18, false)
	if len(items) != 2 || items[0].divider || !items[1].divider {
		t.Fatalf("unexpected grouping: %+v", items)
	}
	for width, want := range map[float32]int{85: 2, 84: 1, 74: 1, 73: 0} {
		if got := toolbarFit(items, width); got != want {
			t.Errorf("width %g fits %d, want %d", width, got, want)
		}
	}
}

func TestToolbarPresetIcons(t *testing.T) {
	for _, preset := range [][]string{action.ToolbarStandard(), action.ToolbarClassic(), action.ToolbarCompact()} {
		for _, id := range preset {
			if id == action.ToolbarSeparator {
				continue
			}
			if _, ok := toolbarActions[id]; !ok {
				t.Errorf("missing action %s", id)
			}
			if _, ok := extraToolbarIcons[id]; ok {
				continue
			}
			found := false
			for _, item := range toolbarItems {
				if item.id == id {
					found = true
				}
			}
			if !found {
				t.Errorf("missing icon %s", id)
			}
		}
	}
}

type toolbarRecorder struct {
	Actions
	last string
}

func (r *toolbarRecorder) Do(id string) { r.last = id }

func TestToolbarInteraction(t *testing.T) {
	for _, tc := range []struct {
		name       string
		width      int
		x          float32
		right      bool
		pick, want string
	}{
		{"open", 480, 20, false, "", "openFile"},
		{"disabled", 480, 66, false, "", ""},
		{"files", 480, 42, false, "openFolder", "openFolder"},
		{"fold", 480, 118, false, "foldAll", "foldAll"},
		{"customize", 480, 20, true, "customizeToolbar", "customizeToolbar"},
		{"empty", 480, 250, true, "customizeToolbar", "customizeToolbar"},
		{"overflow", 100, 64, false, "toggleFold", "toggleFold"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m Model
			var r toolbarRecorder
			theme := fluentLight()
			s := State{Toolbar: store.Toolbar{Visible: true, IconSize: 18, Buttons: []string{"openFile", "saveFile", "toggleFold"}}, Enabled: func(id string) bool { return id != "saveFile" }}
			page := ui.NewPage(ui.PageConfig{Theme: &theme, View: func() { ui.Column().Fill().Children(func() { m.toolbar(s, &r) }) }})
			session, err := headless.Open(desktop.Configure(page, app.Config{Width: tc.width, Height: 320}), nil, headless.Options{Scale: 1})
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			click := session.Click
			if tc.right {
				click = session.RightClick
			}
			if err := click(tc.x, 18); err != nil {
				t.Fatal(err)
			}
			if tc.pick != "" {
				if err := session.ClickLabel(i18n.T(tc.pick)); err != nil {
					t.Fatal(err)
				}
			}
			if r.last != tc.want {
				t.Fatalf("got %q, want %q", r.last, tc.want)
			}
		})
	}
}

func TestClassicOptionalCommands(t *testing.T) {
	ids := append(action.ToolbarClassic(), "printFile", "toggleFavorite", "launchFile", "alwaysOnTop")
	seen := map[string]bool{}
	for _, id := range ids {
		if id == action.ToolbarSeparator {
			continue
		}
		if _, ok := toolbarActions[id]; !ok || !hasToolbarIcon(id) || seen[id] {
			t.Errorf("missing or duplicate toolbar command %q", id)
		}
		seen[id] = true
	}
	if len(seen) != 27 {
		t.Fatal(len(seen))
	}
}
