package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sumi/internal/i18n"
)

func configBytes(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func putConfig(t *testing.T, path, src string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestConfigMigration(t *testing.T) {
	a := newApp()
	a.settingsFile = filepath.Join(t.TempDir(), "sumi.toml")
	old := `{"fontSize":17,"sideWidth":308,"search":{"closeAfter":true},"searchFindHistory":["secret"]}`
	legacy := a.configPath("settings.json")
	putConfig(t, legacy, old)
	if err := a.readPreferences(); err != nil {
		t.Fatal(err)
	}
	src := configBytes(t, a.settingsFile)
	if strings.Contains(src, "secret") || strings.Contains(src, "308") || configBytes(t, legacy) != old {
		t.Fatal(src)
	}
	putConfig(t, legacy, `{}`)
	b := newApp()
	b.settingsFile = a.settingsFile
	if err := b.readPreferences(); err != nil {
		t.Fatal(err)
	}
	if b.settings.FontSize != 17 || b.settings.SideWidth != 308 || !b.settings.Search.CloseAfterReplace || b.settings.SearchFindHistory[0] != "secret" {
		t.Fatal(b.settings)
	}
	b.settings.SideWidth = 410
	b.saveState()
	b.clearFindHistory("q")
	if configBytes(t, b.settingsFile) != src {
		t.Fatal("runtime activity changed TOML")
	}
}

func TestConfigConflictsAndReload(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	a.OpenSettings()
	tab := a.current()
	src := tab.doc.String()
	tab.doc.Insert("# mine\n")
	a.ToggleWrap()
	if a.settings.Wrap || configBytes(t, a.settingsFile) != src {
		t.Fatal("overwrote pending edits")
	}
	a.Do("selectAll")
	tab.doc.Insert("[font]\nsize = 90")
	if a.writeTab(tab, tab.path) || !tab.modified() || configBytes(t, tab.path) != src {
		t.Fatal("invalid config saved")
	}
	a.Do("selectAll")
	tab.doc.Insert("[font]\nsize = 19\n# mine\n[editor]\nwrap = false # keep\nextra = 7\n")
	if !a.writeTab(tab, tab.path) || a.settings.FontSize != 19 {
		t.Fatal(a.message)
	}
	a.ToggleWrap()
	if !a.settings.Wrap || tab.modified() || !strings.Contains(tab.doc.String(), "wrap = true # keep\nextra = 7") {
		t.Fatal(tab.doc.String(), a.message)
	}
	putConfig(t, tab.path, "[broken")
	a.ToggleWrap()
	a.reloadPreferences()
	if !a.settings.Wrap || configBytes(t, tab.path) != "[broken" {
		t.Fatal("lost external changes")
	}
	putConfig(t, tab.path, "[font]\nsize = 16")
	a.reloadSaid(tab)
	if a.settings.FontSize != 16 || a.settings.Wrap {
		t.Fatal(a.message)
	}
	a.resetPreferences()
	a.answerDialog(0)
	if a.settings.FontSize != 13 || configBytes(t, tab.path+".bak") != "[font]\nsize = 16" {
		t.Fatal(a.message)
	}
}

func TestSettingsMenuAndFont(t *testing.T) {
	a := testApp(t)
	a.NewFile()
	d := openTest(t, a)
	if err := d.Resize(520, 320); err != nil {
		t.Fatal(err)
	}
	d.Paint()
	for _, key := range []string{"settingsMenu", "chooseFont"} {
		if key == "chooseFont" {
			if b, ok := findHit(d, i18n.T("resetConfig")); !ok || b.Y+b.Height > 320 {
				t.Fatal("reset item outside menu", b)
			}
		}
		r, ok := findHit(d, i18n.T(key))
		if !ok || r.X+r.Width > 520 {
			t.Fatal(key, r)
		}
		if err := d.Click(r.X+r.Width/2, r.Y+r.Height/2); err != nil {
			t.Fatal(err)
		}
		d.Paint()
	}
	if a.fontDialog == nil {
		t.Fatal("font menu")
	}
	f := toolDriver(t, a, a.fontPage, 380, 240)
	f.Paint()
	a.fontDialog.Size = "18"
	f.Paint()
	clickButton(t, f, i18n.T("ok"))
	if a.fontDialog != nil || a.settings.FontSize != 18 {
		t.Fatal(a.message)
	}
}
