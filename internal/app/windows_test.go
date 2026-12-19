package app

import (
	"testing"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/text"
	vui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"

	"sumi/internal/i18n"
	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

func TestFindWindowChangesDocumentWithoutReusingOffsets(t *testing.T) {
	a, editor, _ := openText(t, "first one one")
	first := a.current()
	first.doc.SetSelection(text.Range{Start: 6, End: 9})
	a.NewFile()
	second := a.current()
	second.doc.Insert("one one")
	second.doc.SetSelection(text.Range{Start: 0, End: 3})
	a.FirstTab()
	a.Replace()
	editor.Paint()
	if _, ok := roleHit(editor, i18n.T("searchText"), gfx.RoleTextField); ok {
		t.Fatal("find field rendered in editor")
	}
	f := toolDriver(t, a, a.findPage, 540, 360)
	setFindReplacement(t, a, "two")
	a.LastTab()
	f.Paint()
	if first.find.Open || !second.find.Replacing || second.find.Session.Query.String() != "one" || second.find.Session.Replacement.String() != "two" {
		t.Fatal("search did not follow active tab")
	}
	clickButton(t, f, i18n.T("searchReplaceInSelection"))
	if second.doc.String() != "two one" || first.doc.String() != "first one one" {
		t.Fatalf("wrong replacement scope: %q, %q", second.doc.String(), first.doc.String())
	}
	a.removeTab(second)
	if a.findTarget != first || !first.find.Open {
		t.Fatal("window did not return to remaining document")
	}
	a.removeTab(first)
	if a.findTarget != nil || first.find.Open {
		t.Fatal("search survived closing the final document")
	}
}

func TestToolWindowRestoration(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.openFont()
	b := store.WindowBounds{X: 120, Y: 85, Width: 700, Height: 480}
	a.fontWindow.bounds = b
	a.fontDialog.Size = "17"
	a.Do("fontApply")
	data, err := store.Marshal(a.settings)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := store.Parse(data)
	if err != nil || restored.SettingsWindow != b || restored.FontSize != 17 {
		t.Fatalf("restore %v, %v", restored, err)
	}
	screens := []vapp.Monitor{{Width: 1920, Height: 1080, Scale: 2}}
	if pt := toolOrigin(b, screens); pt == nil || pt.X != 120 || pt.Y != 85 {
		t.Fatal("lost valid origin")
	}
	b.X = 1800
	if toolOrigin(b, screens) != nil {
		t.Fatal("restored off-screen window")
	}
}

func TestToolWindowsWaitForExitDecision(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.current().doc.Insert("changed")
	a.Replace()
	a.openFont()
	a.requestClose(func() { t.Fatal("unexpected exit") })
	a.answerDialog(1)
	if a.fontDialog == nil || !a.current().find.Open {
		t.Fatal("cancel closed tools")
	}
	a.requestClose(func() {})
	a.answerDialog(0)
	if a.fontDialog != nil || a.findTarget != nil || a.current().find.Open {
		t.Fatal("tool survived exit")
	}
}

func TestViewTogglesStayOutOfPreferences(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	before := a.settings
	for _, id := range []string{"toggleWrap", "toggleLineNumbers", "toggleWhitespace"} {
		a.Do(id)
	}
	if a.settings.Wrap == before.Wrap || a.settings.LineNumbers == before.LineNumbers || a.settings.ShowWhitespace == before.ShowWhitespace {
		t.Fatal("view toggles did not update saved preferences")
	}
}

func TestToolWithoutGlobalPosition(t *testing.T) {
	saved := store.WindowBounds{X: 40, Y: 80, Width: 640, Height: 400}
	w := toolWindow{invalid: new(vapp.Invalidator), bounds: saved}
	c := vapp.Config{Width: 540, Height: 360, MinWidth: 440, MinHeight: 260}
	w.configureGeometry(&c, nil)
	if c.Origin != nil || c.Width != 640 || c.Height != 400 || c.OnResize == nil {
		t.Fatal("size restoration requires no screen coordinates")
	}
	c.OnResize(gfx.Size{Width: 720, Height: 480})
	c.OnResize(gfx.Size{})
	w.invalid = new(vapp.Invalidator)
	c.OnResize(gfx.Size{Width: 800, Height: 600})
	saved.Width, saved.Height = 720, 480
	if w.bounds != saved {
		t.Fatalf("unexpected geometry: %+v", w.bounds)
	}
}

func TestInitialWindowBackgroundMatchesTheme(t *testing.T) {
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			a := testApp(t)
			a.settings.Theme = mode
			a.theme = uiw.Theme(mode, a.systemDark())
			a.invalid = new(vapp.Invalidator)
			page := vui.NewPage(vui.PageConfig{View: a.page, Theme: &a.theme})
			s, err := headless.Open(desktop.Configure(page, a.mainWindowConfig()), nil, headless.Options{Scale: 1})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			frame := s.Snapshot()
			got := frame.Clear
			bg := a.theme.Background
			if got.Alpha != 1 || float32(got.Red) != bg.Red || float32(got.Green) != bg.Green || float32(got.Blue) != bg.Blue {
				t.Fatalf("clear %+v, page background %+v", got, bg)
			}
			for _, width := range []int{840, 1150} {
				if err := s.Resize(width, 600); err != nil {
					t.Fatal(err)
				}
				frame = s.Snapshot()
				full := gfx.Rect{Width: float32(frame.Width), Height: float32(frame.Height)}
				fills := 0
				for _, p := range frame.Primitives {
					if p.Bounds == full && !p.Clipped && p.Color == bg {
						fills++
					}
				}
				if fills != 1 {
					t.Fatalf("%dx%d: got %d full background fills, want one", frame.Width, frame.Height, fills)
				}
			}
		})
	}
}
