package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	vapp "github.com/vivaui/viva/app"
)

func TestPlatformActions(t *testing.T) {
	a := testApp(t)
	printOld, openOld, topOld, startOld := showPrintPreview, openDiskFile, setWindowTopmost, startWindowProcess
	defer func() {
		showPrintPreview, openDiskFile, setWindowTopmost, startWindowProcess = printOld, openOld, topOld, startOld
	}()
	var args []string
	startWindowProcess = func(argv ...string) error { args = argv; return nil }
	a.Do("newWindow")
	if len(args) != 1 || !independentLaunch(args) {
		t.Fatal(args)
	}
	var level bool
	setWindowTopmost = func(_ *vapp.Window, on bool) error { level = on; return nil }
	a.Do("alwaysOnTop")
	if !level || !a.alwaysOnTop {
		t.Fatal("not pinned")
	}
	a.Do("alwaysOnTop")
	if level || a.alwaysOnTop {
		t.Fatal("still pinned")
	}
	setWindowTopmost = func(*vapp.Window, bool) error { return errors.New("denied") }
	a.Do("alwaysOnTop")
	if a.alwaysOnTop || !a.messageError {
		t.Fatal("ignored failure")
	}
	path := filepath.Join(t.TempDir(), "a & b.txt")
	if err := os.WriteFile(path, []byte("disk"), 0600); err != nil {
		t.Fatal(err)
	}
	a.open(path)
	tab := a.current()
	tab.doc.Insert("edit")
	var title, text, opened string
	showPrintPreview = func(name, value string) error { title, text = name, value; return nil }
	openDiskFile = func(name string) error { opened = name; return nil }
	a.Do("printFile")
	a.Do("launchFile")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "disk" || opened != path || title != filepath.Base(path) || text != tab.doc.String() || text == "disk" {
		t.Fatal(title, text, opened, err)
	}
	a.NewFile()
	opened = ""
	a.Do("launchFile")
	if opened != "" {
		t.Fatal(opened)
	}
}
