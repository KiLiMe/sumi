package app

import (
	"testing"

	mygo "github.com/egoist/mygo/ui"
)

// TestFontNamesAreMonospaced: the editor offers only families that draw
// every character as wide as a digit, which is what a code editor needs.
func TestFontNamesAreMonospaced(t *testing.T) {
	allowed := map[string]bool{}
	for _, f := range mygo.FontFamilies() {
		if f.Monospaced {
			allowed[f.Name] = true
		}
	}
	for _, name := range fontNames() {
		if !allowed[name] {
			t.Errorf("font %q is not monospaced", name)
		}
	}
}
