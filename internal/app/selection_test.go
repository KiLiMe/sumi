package app

import (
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
