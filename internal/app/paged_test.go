package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	vgfx "github.com/vivaui/viva/gfx"

	"sumi/internal/i18n"
)

func writePagedFixture(t *testing.T, lines int, needleLines ...int) string {
	t.Helper()
	needles := map[int]bool{}
	for _, line := range needleLines {
		needles[line] = true
	}
	var b strings.Builder
	for i := 0; i < lines; i++ {
		if needles[i] {
			fmt.Fprintf(&b, "%04d needle line %s\n", i, strings.Repeat("x", 80))
		} else {
			fmt.Fprintf(&b, "%04d log line %s\n", i, strings.Repeat("y", 60))
		}
	}
	path := filepath.Join(t.TempDir(), "big.log")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func useSmallPagedThreshold(t *testing.T) {
	t.Helper()
	old := pagedOpenBytes
	pagedOpenBytes = 1024
	t.Cleanup(func() { pagedOpenBytes = old })
}

func waitPagedDone(t *testing.T, tab *tab) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !tab.paged.Progress().Done {
		if time.Now().After(deadline) {
			t.Fatal("paged index did not finish")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func waitPagedSearch(t *testing.T, a *App, tab *tab) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for tab.pagedState.search != nil {
		a.pollPaged()
		if time.Now().After(deadline) {
			t.Fatal("paged search did not finish")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestPagedViewerHeadless(t *testing.T) {
	useSmallPagedThreshold(t)
	path := writePagedFixture(t, 500, 123, 450)
	a := testApp(t)
	a.settings.LineNumbers = true
	a.open(path)
	tab := a.current()
	if tab == nil || tab.paged == nil {
		t.Fatal("large file did not open as paged")
	}
	if !tab.readOnly || tab.modified() {
		t.Fatal("paged tab must be read-only")
	}
	if a.enabled("saveFile") || a.enabled("copy") || !a.enabled("find") || !a.enabled("goToLine") {
		t.Fatal("wrong actions enabled for paged tab")
	}
	waitPagedDone(t, tab)
	s := openResizeSession(t, a, 1)
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	labels := s.Snapshot().Labels
	foundLine := false
	foundMode := false
	for _, label := range labels {
		if strings.HasPrefix(label.Value, "0000 log line") {
			foundLine = true
		}
		if label.Value == i18n.T("statusLargeMode") {
			foundMode = true
		}
	}
	if !foundLine || !foundMode {
		t.Fatalf("paged labels missing: line=%v mode=%v", foundLine, foundMode)
	}

	a.Do("pagedScroll:100")
	if tab.pagedState.top != 100 {
		t.Fatalf("scroll top = %d", tab.pagedState.top)
	}
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	for _, label := range s.Snapshot().Labels {
		if strings.HasPrefix(label.Value, "0100 log line") {
			goto scrolledFound
		}
	}
	t.Fatal("scrolled line not drawn")
scrolledFound:
	var editor vgfx.Rect
	for _, hit := range s.Snapshot().Hits {
		if hit.Label == "Editor" {
			editor = hit.Bounds
			break
		}
	}
	if editor.Width == 0 {
		t.Fatal("paged editor hit missing")
	}
	beforeTop := tab.pagedState.top
	cx, cy := editor.X+editor.Width/2, editor.Y+editor.Height/2
	if err := s.Move(cx, cy); err != nil {
		t.Fatal(err)
	}
	if err := s.Scroll(vgfx.ScrollEvent{X: cx, Y: cy, DeltaY: 120}); err != nil {
		t.Fatal(err)
	}
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	if tab.pagedState.top <= beforeTop {
		t.Fatalf("wheel did not scroll down: %d -> %d", beforeTop, tab.pagedState.top)
	}
	// A press and drag on the right-hand scrollbar moves to a later window.
	trackX := editor.X + editor.Width - 6
	if err := s.Press(trackX, editor.Y+40); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(trackX, editor.Y+editor.Height-40); err != nil {
		t.Fatal(err)
	}
	if err := s.Release(trackX, editor.Y+editor.Height-40); err != nil {
		t.Fatal(err)
	}
	s.Frame()
	if tab.pagedState.top < 400 {
		t.Fatalf("scrollbar drag only reached top %d", tab.pagedState.top)
	}
	if err := s.Click(cx, editor.Y+20); err != nil {
		t.Fatal(err)
	}
	if err := s.Keys("End"); err != nil {
		t.Fatal(err)
	}
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	if tab.pagedState.caretLine != 500 || tab.pagedState.top < 470 {
		t.Fatalf("End key caret=%d top=%d", tab.pagedState.caretLine, tab.pagedState.top)
	}
	if err := s.Keys("Home"); err != nil {
		t.Fatal(err)
	}
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	if tab.pagedState.caretLine != 0 || tab.pagedState.top != 0 {
		t.Fatalf("Home key caret=%d top=%d", tab.pagedState.caretLine, tab.pagedState.top)
	}

	tab.find.Goto, tab.find.GotoColumn = "450", "1"
	a.GoToLineApply()
	if tab.pagedState.caretLine != 449 {
		t.Fatalf("goto line = %d", tab.pagedState.caretLine)
	}

	tab.find.Session.Query.Insert("needle")
	a.FindNext()
	waitPagedSearch(t, a, tab)
	if tab.pagedState.hitLine != 450 {
		t.Fatalf("first search hit line %d", tab.pagedState.hitLine)
	}
	a.FindNext()
	waitPagedSearch(t, a, tab)
	if tab.pagedState.hitLine != 123 {
		t.Fatalf("wrapped search hit line %d", tab.pagedState.hitLine)
	}
	if err := s.Frame(); err != nil {
		t.Fatal(err)
	}
	foundNeedle := false
	for _, label := range s.Snapshot().Labels {
		if strings.Contains(label.Value, "needle") {
			foundNeedle = true
		}
	}
	if !foundNeedle {
		t.Fatal("search hit not visible after stepping")
	}
}

func TestPagedMonitorFollow(t *testing.T) {
	useSmallPagedThreshold(t)
	path := writePagedFixture(t, 100)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	tab := a.current()
	if tab == nil || tab.paged == nil {
		t.Fatal("not paged")
	}
	waitPagedDone(t, tab)
	a.Do("toggleFollow")
	if !tab.follow {
		t.Fatal("follow not enabled")
	}
	if _, err := file.WriteString("0100 appended error\n0101 appended error\n"); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	a.checkTab(tab)
	waitPagedDone(t, tab)
	if tab.paged.Progress().Lines != 103 {
		t.Fatalf("appended lines = %d", tab.paged.Progress().Lines)
	}
	_ = a.state()
	if tab.pagedState.caretLine != 102 {
		t.Fatalf("follow caret line = %d", tab.pagedState.caretLine)
	}
	view := a.pagedPage(tab)
	if view == nil || view.TotalLines != 103 {
		t.Fatalf("paged view %+v", view)
	}
	found := false
	for _, line := range view.Lines {
		if strings.Contains(line.Text, "0101 appended error") {
			found = true
		}
	}
	if !found {
		t.Fatal("followed tail not in window")
	}
}
