package app

import (
	"strings"
	"testing"

	vgfx "github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/window"
)

func TestTripleClickSelectsLine(t *testing.T) {
	a, driver, _ := openText(t, "first line\nsecond line\n")
	x, y := caretPoint(t, a, 10, 0)
	if err := driver.ClickCount(x, y, 3); err != nil {
		t.Fatal(err)
	}
	if got := selectionText(a.current()); got != "first line\n" {
		t.Fatalf("triple click selected %q, want %q", got, "first line\n")
	}
}

func TestDragSuspendsNativeTextInput(t *testing.T) {
	a, driver, _ := openText(t, "hello world\n")
	x, y := caretPoint(t, a, 20, 0)
	if err := driver.Press(x, y, vgfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	tab := a.current()
	if !tab.drag.active {
		t.Fatal("press did not start a drag")
	}
	if tab.view.Text(window.TextInputContext{}) != nil {
		t.Fatal("native text input stayed on during the drag")
	}
	if err := driver.Release(x, y, vgfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if tab.drag.active {
		t.Fatal("release did not end the drag")
	}
	if tab.view.Text(window.TextInputContext{}) == nil {
		t.Fatal("native text input stayed off after the drag")
	}
}

func TestSelectionFollowsWheelOnlyDuringDrag(t *testing.T) {
	a, d, _ := openText(t, strings.Repeat("中文 hello world and more\n", 100))
	x, y := caretPoint(t, a, 20, 100)
	tb := a.current()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 20; i++ {
		delta := float32(96)
		if i%2 != 0 {
			delta = -delta
		}
		must(d.Press(x, y, vgfx.PointerButtonPrimary))
		must(d.Move(x+55, y+30))
		before := tb.doc.Selection()
		wheel := vgfx.ScrollEvent{X: x + 55, Y: y + 30, DeltaY: delta}
		must(d.Scroll(wheel))
		after := tb.doc.Selection()
		idx, ok := tb.indexAt(wheel.X, wheel.Y)
		if !ok || before == after || tb.doc.Caret() != idx {
			t.Fatalf("round %d: selection %v -> %v, caret %d, pointer %d", i, before, after, tb.doc.Caret(), idx)
		}
		must(d.Release(wheel.X, wheel.Y, vgfx.PointerButtonPrimary))
		released := tb.doc.Selection()
		must(d.Scroll(wheel))
		if tb.drag.active || tb.doc.Selection() != released {
			t.Fatal("wheel changed released selection")
		}
	}
	must(d.Type("done"))
	if !strings.Contains(tb.doc.String(), "done") {
		t.Fatal("lost keyboard input")
	}
}
