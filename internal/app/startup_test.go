package app

import (
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"sumi/internal/session"
)

func TestSettingsDoNotWaitForFonts(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	if a.fonts.ready != nil {
		t.Fatal("editor built settings or started font discovery")
	}
	a.settings.FontFamily = "Saved"
	gate := make(chan struct{})
	release := sync.OnceFunc(func() { close(gate) })
	defer release()
	a.fonts.load(func() []string { <-gate; return []string{"Zulu", "alpha"} }, nil)
	ready := a.fonts.ready
	a.openFont()
	check := func(want ...string) {
		t.Helper()
		names, labels := a.fontFamilyChoices()
		if !slices.Equal(names, want) || len(labels) != len(want) {
			t.Fatal(names, want)
		}
	}
	check("", "Saved")
	a.closeFont()
	release()
	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("font scan did not complete")
	}
	a.openFont()
	if a.fonts.ready != ready {
		t.Fatal("reopening settings restarted font scan")
	}
	check("", "alpha", "Zulu", "Saved")
	a.settings.FontFamily = "alpha"
	check("", "alpha", "Zulu")
}

func TestRestoreSessionUsesExistingTab(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	first, second := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte("hello"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.open(second)
	path := filepath.Join(dir, "test.sumisession")
	if err := a.writeSession(path, []session.File{{Path: second, Caret: 3}, {Path: first}, {Path: filepath.Join(dir, "missing")}}, 0); err != nil {
		t.Fatal(err)
	}
	opened, gone, ok := a.loadSession(path, true)
	if !ok || opened != 2 || gone != 1 || len(a.tabs) != 2 || a.current().path != second || a.current().doc.Caret() != 3 {
		t.Fatalf("opened=%d gone=%d tabs=%d active=%d", opened, gone, len(a.tabs), a.active)
	}
}
