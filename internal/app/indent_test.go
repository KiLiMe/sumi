package app

import (
	"testing"

	"sumi/internal/codec"
)

func checkIndent(t *testing.T, a *App, file *tab, hard bool, width int) {
	t.Helper()
	code, ok := file.doc.Code()
	if !ok || code.HardTabs != hard || code.TabWidth != width || file.tabWidth(a.settings) != width {
		t.Fatalf("code=%+v enabled=%t display width=%d, want hard=%t width=%d", code, ok, file.tabWidth(a.settings), hard, width)
	}
}

func TestIndentPreferences(t *testing.T) {
	a := newApp()
	a.settings.TabSize = 6
	file := a.newTab("example.txt", "example.txt", codec.Decoded{Text: "a\n  b"})
	fresh := a.newTab("", "", codec.Decoded{})
	a.tabs = []*tab{file, fresh}
	checkIndent(t, a, file, false, 6)
	next := a.settings
	next.HardTabs = true
	a.applyPreferences(next)
	checkIndent(t, a, file, true, 6)
	next.DetectIndent = true
	a.applyPreferences(next)
	checkIndent(t, a, file, false, 2)
	checkIndent(t, a, fresh, true, 6)
	for _, value := range []string{"", "a\nb", "\t\n    \na", " a\n b"} {
		a.put(file, codec.Decoded{Text: value})
		checkIndent(t, a, file, true, 6)
	}
	a.put(file, codec.Decoded{Text: "a\n    b"})
	checkIndent(t, a, file, false, 4)
	next.HardTabs = false
	a.applyPreferences(next)
	a.put(file, codec.Decoded{Text: "a\n\tb"})
	checkIndent(t, a, file, true, 6)
	next.TabSize = 8
	a.applyPreferences(next)
	checkIndent(t, a, file, true, 8)
	next.DetectIndent = false
	a.applyPreferences(next)
	checkIndent(t, a, file, false, 8)
}

func TestIndentTransform(t *testing.T) {
	a := newApp()
	a.settings.DetectIndent = true
	file := a.newTab("example.txt", "example.txt", codec.Decoded{Text: "a\n  b\n\tc"})
	a.tabs = []*tab{file}
	checkIndent(t, a, file, false, 2)
	a.applyTransform("tabsToSpaces", transformKind("tabsToSpaces"), "", "")
	if got := file.doc.String(); got != "a\n  b\n  c" {
		t.Fatalf("converted text = %q", got)
	}
}
