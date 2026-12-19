package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
	"sumi/internal/sys"
)

func TestCopyLeavesEditorUntouched(t *testing.T) {
	a := testApp(t)
	source := filepath.Join(t.TempDir(), "source")
	if err := os.WriteFile(source, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	a.open(source)
	tab := a.current()
	tab.doc.Insert("new \n")
	tab.ending = "\r\n"
	tab.enc = codec.UTF8BOM
	tab.draftID = "kept"
	a.settings.TrimTrailingWhitespace = true
	before, caret, stamp := tab.doc.String(), tab.doc.Caret(), tab.stamp
	old := saveFileDialog
	defer func() { saveFileDialog = old }()
	target := source
	saveFileDialog = func(vapp.SaveFileOptions) (string, error) { return target, nil }
	a.saveCopy()
	if !a.messageError || a.dialog.active {
		t.Fatal("allowed source")
	}
	target = source + ".alias"
	if os.Link(source, target) == nil {
		a.saveCopy()
		if !a.messageError || a.dialog.active {
			t.Fatal("allowed alias")
		}
	}
	target = source + ".copy"
	a.saveCopy()
	want := "\ufeff" + withEnding(before, tab.ending)
	check := func(path, value string) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil || string(data) != value {
			t.Fatalf("%q: %q %v", path, data, err)
		}
	}
	check(target, want)
	if err := os.WriteFile(target, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	a.saveCopy()
	if !a.dialog.active {
		t.Fatal("no overwrite prompt")
	}
	a.answerDialog(1)
	check(target, "other")
	a.saveCopy()
	a.answerDialog(0)
	check(target, want)
	check(source, "old")
	if a.current() != tab || tab.path != source || tab.doc.String() != before || !tab.modified() || tab.doc.Caret() != caret || tab.draftID != "kept" || tab.stamp != stamp {
		t.Fatal("copy changed source tab")
	}
}

func TestSelectionRoutes(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "local file.txt")
	if err := os.WriteFile(path, []byte("text"), 0600); err != nil {
		t.Fatal(err)
	}
	a.NewFile()
	tab := a.current()
	tab.path = filepath.Join(dir, "note")
	old := openExternalURL
	defer func() { openExternalURL = old }()
	var urls []string
	openExternalURL = func(value string) error { urls = append(urls, value); return nil }
	open := func(value string) {
		a.setDoc(tab, newEditor(value))
		tab.doc.SetSelection(text.Range{End: tab.doc.RuneIndex(len(value))})
		a.openSelection()
	}
	for _, s := range []string{"file:///tmp", "javascript:alert(1)", "mailto:x", "ftp://example.org", "//example.org", "https:opaque", "https:///missing", "https://:80", "https://a\nb"} {
		open(s)
	}
	open("HTTPS://example.org/a?b=1#c")
	open("http://localhost:8080/")
	open(".")
	if !a.side.shown || a.side.root != dir {
		t.Fatal(a.side.root)
	}
	open(` "local file.txt" `)
	if a.current().path != path || !slices.Equal(urls, []string{"https://example.org/a?b=1#c", "http://localhost:8080/"}) {
		t.Fatal(a.current().path, urls)
	}
}

func TestIndependentWindowLifecycle(t *testing.T) {
	a := testApp(t)
	path := filepath.Join(t.TempDir(), "file $name.txt")
	if err := os.WriteFile(path, []byte("disk"), 0600); err != nil {
		t.Fatal(err)
	}
	a.open(path)
	a.current().doc.Insert("unsaved")
	old, args := startWindowProcess, os.Args
	defer func() { startWindowProcess = old; os.Args = args }()
	var launch []string
	startWindowProcess = func(argv ...string) error { launch = argv; return nil }
	a.openNewWindow()
	if !independentLaunch(launch) || launch[1] != path || independentLaunch([]string{path}) {
		t.Fatal(launch)
	}
	os.Args = append([]string{"sumi"}, launch...)
	a.settings.SearchFindHistory = []string{"primary"}
	a.saveHistory()
	child := newApp()
	child.independent = independentLaunch(os.Args[1:])
	child.settingsFile = a.settingsFile
	if err := child.readPreferences(); err != nil {
		t.Fatal(err)
	}
	if len(child.settings.SearchFindHistory) != 0 {
		t.Fatal("read primary history")
	}
	if claim, ok := child.claimInstance(); claim != nil || !ok {
		t.Fatal("claimed instance")
	}
	base := t.TempDir()
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, base)
	}
	dir, err := sys.DraftsDir()
	if err != nil || !strings.HasPrefix(dir, base+string(filepath.Separator)) {
		t.Fatalf("unexpected draft directory %q: %v", dir, err)
	}
	protected := []string{lastSessionFile(), filepath.Join(dir, draftIndexName)}
	for _, name := range protected {
		if err := os.WriteFile(name, []byte("primary"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	child.settings.KeepUnsaved = false
	child.settings.ResumeSession = true
	child.start()
	child.keepUnsavedChanged()
	if len(child.tabs) != 1 || child.current().doc.String() != "disk" {
		t.Fatal("expected only disk file")
	}
	child.settings.SearchFindHistory = []string{"child"}
	child.saveHistory()
	child.current().doc.Insert("dirty")
	child.settings.KeepUnsaved = true
	child.trackDrafts()
	child.Close()
	if !child.dialog.active || child.dialog.keepDrafts != nil || child.draftsTimer != nil {
		t.Fatal("independent draft handling")
	}
	child.answerDialog(0)
	for _, name := range protected {
		if b, err := os.ReadFile(name); err != nil || string(b) != "primary" {
			t.Fatalf("changed %s: %q %v", name, b, err)
		}
	}
	if err := a.readPreferences(); err != nil || !slices.Equal(a.settings.SearchFindHistory, []string{"primary"}) {
		t.Fatal(err, a.settings.SearchFindHistory)
	}
}
