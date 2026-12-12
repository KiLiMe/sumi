package app

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestForwardedFilesWithoutExtensions(t *testing.T) {
	noRealSettings(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "Local State")
	second := filepath.Join(dir, "Variations")
	for _, p := range []string{first, second} {
		if err := os.WriteFile(p, []byte(`{}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a := newApp()
	uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(first)}).String()
	a.openLaunch([]string{uri, "Variations"}, dir)
	if len(a.tabs) != 2 || a.tabs[0].path != first || a.current().path != second {
		t.Fatalf("tabs %v, active %d", titlesOf(a), a.active)
	}
}
