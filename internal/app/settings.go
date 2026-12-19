package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"

	"sumi/internal/codec"
	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
)

func newApp() *App { return &App{settings: store.Default()} }

func (a *App) configPath(name string) string {
	return filepath.Join(filepath.Dir(a.settingsFile), name)
}

func (a *App) loadSettings() {
	path, err := sys.SettingsFile()
	a.settingsFile = path
	if err == nil {
		err = a.readPreferences()
	}
	if err != nil {
		a.configError = err
		log.Print(err)
	}
}

func (a *App) readPreferences() error {
	data, exists, err := sys.ReadConfig(a.settingsFile)
	if err != nil {
		return err
	}
	if a.independent {
		// Only the primary process owns migration and runtime data.
		if !exists {
			return nil
		}
		next, err := store.ParseConfig(data, a.settings)
		if err == nil {
			a.settings, a.configSource = next, data
		}
		return err
	}
	if !exists {
		legacy, ok, err := sys.ReadConfig(a.configPath("settings.json"))
		if err != nil {
			return err
		}
		if ok {
			s, err := store.Parse(legacy)
			if err != nil {
				return fmt.Errorf("settings.json: %w", err)
			}
			a.settings, _ = store.Validate(s)
		}
	}
	for _, file := range []struct {
		name  string
		read  func([]byte) error
		value func() any
	}{
		{"state.json", a.settings.ReadState, func() any { return a.settings.State() }},
		{"history.json", a.settings.ReadHistory, func() any { return a.settings.History() }},
	} {
		b, ok, err := sys.ReadConfig(a.configPath(file.name))
		if err != nil {
			if !exists {
				return err
			}
			log.Print(err)
			continue
		}
		if ok {
			if err := file.read(b); err != nil {
				log.Printf("%s: %v", file.name, err)
			}
		} else if !exists {
			if err := a.writeRuntime(file.name, file.value()); err != nil {
				return err
			}
		}
	}
	if !exists {
		// Write TOML last. An interrupted migration can safely retry from JSON.
		data, err = store.ConfigText(a.settings)
		if err != nil {
			return err
		}
		if err = sys.WriteText(a.settingsFile, string(data), codec.UTF8); err != nil {
			return err
		}
	}
	s, err := store.ParseConfig(data, a.settings)
	if err != nil {
		return err
	}
	a.settings = s
	a.configSource = data
	return nil
}

func (a *App) writeRuntime(name string, value any) error {
	if a.independent || a.settingsFile == "" {
		return nil
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return sys.WriteConfig(a.configPath(name), append(data, '\n'))
}

func (a *App) saveState() {
	if err := a.writeRuntime("state.json", a.settings.State()); err != nil {
		a.sayError(err.Error())
		return
	}
	a.stateDirty = false
}

func (a *App) saveHistory() {
	if err := a.writeRuntime("history.json", a.settings.History()); err != nil {
		a.sayError(err.Error())
	}
	a.redraw()
}

func (a *App) configTab() *tab {
	if a.settingsFile != "" {
		if i := a.tabIndex(a.settingsFile); i >= 0 {
			return a.tabs[i]
		}
	}
	return nil
}

func (a *App) OpenSettings() {
	if a.settingsFile == "" {
		a.loadSettings()
	}
	if a.settingsFile != "" {
		a.open(a.settingsFile)
	}
	if a.configError != nil {
		a.sayError(a.configError.Error())
	}
}

// Never patch a stale snapshot or overwrite edits in the configuration tab.
func (a *App) commitPreferences(next store.Settings) bool {
	if a.settingsFile == "" {
		if a.configError != nil {
			a.sayError(a.configError.Error())
			return false
		}
		a.applyPreferences(next)
		return true
	}
	if t := a.configTab(); t != nil && (t.modified() || t.loading || t.reloading) {
		a.sayError(i18n.T("configDirty"))
		return false
	}
	disk, ok, err := sys.ReadConfig(a.settingsFile)
	if err != nil {
		a.sayError(err.Error())
		return false
	}
	if !ok || a.configError != nil || !bytes.Equal(disk, a.configSource) {
		a.sayError(i18n.T("configChanged"))
		return false
	}
	data, err := store.PatchConfig(disk, a.settings, next)
	if err == nil {
		err = sys.WriteText(a.settingsFile, string(data), codec.UTF8)
	}
	if err != nil {
		a.sayError(err.Error())
		return false
	}
	a.acceptConfig(data, next)
	return true
}

func (a *App) acceptConfig(data []byte, next store.Settings) {
	a.configError = nil
	a.configSource = data
	if t := a.configTab(); t != nil && !t.modified() && !t.loading {
		doc := codec.Decode(data)
		value, _ := normalizeText(doc.Text)
		if value != t.doc.String() {
			caret := t.doc.Caret()
			a.put(t, doc)
			t.doc.MoveTo(caret, false)
		} else {
			a.stamp(t)
		}
	}
	a.applyPreferences(next)
}

func (a *App) applyPreferences(next store.Settings) {
	before := a.settings
	a.settings = next
	if next.Language != before.Language {
		i18n.SetLocale(next.Language)
	}
	if next.TabSize != before.TabSize || next.HardTabs != before.HardTabs || next.DetectIndent != before.DetectIndent {
		for _, t := range a.tabs {
			a.applyCode(t)
		}
	}
	if next.AutoSaveMinutes != before.AutoSaveMinutes {
		a.armAutoSave()
	}
	if next.KeepUnsaved != before.KeepUnsaved {
		a.keepUnsavedChanged()
	}
	if next.Search != before.Search && a.findTarget != nil {
		a.loadFindOptions(a.findTarget)
	}
	a.redraw()
}

func (a *App) reloadPreferences() {
	if t := a.configTab(); t != nil && (t.modified() || t.loading || t.reloading) {
		a.sayError(i18n.T("configDirty"))
		return
	}
	data, ok, err := sys.ReadConfig(a.settingsFile)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	if !ok {
		a.sayError(i18n.T("configMissing"))
		return
	}
	next, err := store.ParseConfig(data, a.settings)
	if err != nil {
		a.configError = err
		a.sayError(err.Error())
		return
	}
	a.acceptConfig(data, next)
	a.message = ""
	a.confirm(i18n.T("configReloaded"))
}

func (a *App) resetPreferences() {
	a.ask("resetConfig", "resetConfigAsk", "resetConfigYes", true, nil, func() {
		if a.settingsFile == "" {
			return
		}
		if t := a.configTab(); t != nil && (t.modified() || t.loading || t.reloading) {
			a.sayError(i18n.T("configDirty"))
			return
		}
		old, ok, err := sys.ReadConfig(a.settingsFile)
		if err == nil && ok {
			err = sys.WriteConfig(a.settingsFile+".bak", old)
		}
		if err != nil {
			a.sayError(err.Error())
			return
		}
		data, err := store.ConfigText(store.Default())
		if err == nil {
			err = sys.WriteText(a.settingsFile, string(data), codec.UTF8)
		}
		if err != nil {
			a.sayError(err.Error())
			return
		}
		next, _ := store.ParseConfig(data, a.settings)
		a.acceptConfig(data, next)
		a.message = ""
		a.confirm(i18n.T("configReloaded"))
	})
}
