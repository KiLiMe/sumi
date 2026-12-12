package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecentTabFollowsDocument(t *testing.T) {
	a := tabsOf("a", "b", "c", "d")
	a.SelectTab(0)
	a.SelectTab(2)
	a.MoveTab(0, 3)
	for _, want := range []string{"a", "c"} {
		a.Do("recentTab")
		if a.current().title != want {
			t.Fatalf("got %s, want %s", a.current().title, want)
		}
	}
	a.CloseTab(3)
	a.Do("recentTab")
	if a.current().title == "c" {
		t.Fatal("closed document blocked switching")
	}
}

func TestReopenClosedFiles(t *testing.T) {
	noRealSettings(t)
	a := newApp()
	dir := t.TempDir()
	for _, name := range []string{"first", "second"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		a.open(path)
	}
	a.CloseAllTabs()
	if err := os.WriteFile(filepath.Join(dir, "second"), []byte("updated"), 0600); err != nil {
		t.Fatal(err)
	}
	a.NewFile()
	a.CloseTab(0)
	for _, want := range []string{"updated", "first"} {
		a.Do("reopenTab")
		if a.current() == nil || a.current().buf.String() != want {
			t.Fatalf("want %s, got %v", want, titlesOf(a))
		}
	}
	if a.enabled("reopenTab") {
		t.Fatal("empty history still enabled")
	}
}
