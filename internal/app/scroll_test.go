package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	vgfx "github.com/vivaui/viva/gfx"
)

func TestEditorScrollbarsDrag(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&b, "line %02d %s\n", i, strings.Repeat("x", 140))
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "long.txt")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.open(path)
	driver := openTest(t, a)
	var bx, by, bw, bh float32
	for _, hit := range driver.Snapshot().Hits {
		if hit.Role == vgfx.RoleTextField && hit.Bounds.Width > 100 {
			bx, by, bw, bh = hit.Bounds.X, hit.Bounds.Y, hit.Bounds.Width, hit.Bounds.Height
		}
	}
	if bw == 0 {
		t.Fatal("no editor bounds")
	}
	if a.current().view.Code.MaxScrollY() <= 0 || a.current().view.Code.MaxScrollX() <= 0 {
		t.Fatalf("expected scrollable content: Y=%v X=%v", a.current().view.Code.MaxScrollY(), a.current().view.Code.MaxScrollX())
	}
	// Vertical scrollbar sits at the right edge of the editor.
	vx := bx + bw - 6
	vy := by + 40
	if err := driver.Press(vx, vy, vgfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if err := driver.Move(vx, vy+240); err != nil {
		t.Fatal(err)
	}
	if err := driver.Release(vx, vy+240, vgfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if got := a.current().view.Code.ScrollY(); got <= 0 {
		t.Fatalf("dragging the vertical scrollbar did not scroll: %v", got)
	}
	// Horizontal scrollbar sits at the bottom edge of the editor.
	hx := bx + bw/2
	hy := by + bh - 6
	if err := driver.Press(hx, hy, vgfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if err := driver.Move(hx+200, hy); err != nil {
		t.Fatal(err)
	}
	if err := driver.Release(hx+200, hy, vgfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if got := a.current().view.Code.ScrollX(); got <= 0 {
		t.Fatalf("dragging the horizontal scrollbar did not scroll: %v", got)
	}
}
