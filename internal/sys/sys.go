// Package sys is where the editor touches the machine: where its settings
// live, reading and writing them, and reading and writing the files the
// window edits. Every other package is free of the OS.
package sys

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"wtedit/internal/fault"
)

// Name is the directory of the settings, under the user's configuration
// directory.
const Name = "wt-edit"

// ConfigDir is the directory the settings live in: %APPDATA%\wt-edit on
// Windows, ~/.config/wt-edit on Linux, ~/Library/Application Support on
// macOS. It is made when it does not exist.
func ConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("no configuration directory: %w", err)
	}
	dir := filepath.Join(base, Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("no configuration directory: %w", err)
	}
	return dir, nil
}

// SettingsFile is the path of settings.json.
func SettingsFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// ReadFile reads a file the window edits.
func ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fault.Line(fault.OpenFile, path), err)
	}
	return data, nil
}

// WriteFile writes a file the window edits.
func WriteFile(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("%s: %w", fault.Line(fault.SaveFile, path), err)
	}
	return nil
}

// ReadSettings is the bytes of settings.json, and whether there is one.
func ReadSettings() ([]byte, bool, error) {
	path, err := SettingsFile()
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", fault.Line(fault.NoSettings, err.Error()), err)
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", fault.Line(fault.NoSettings, path), err)
	}
	return data, true, nil
}

// WriteSettings writes settings.json whole: it writes a temporary file
// beside the settings and renames it into place, so a crash mid-write
// leaves the old file rather than half of a new one.
func WriteSettings(data []byte) error {
	path, err := SettingsFile()
	if err != nil {
		return fmt.Errorf("%s: %w", fault.Line(fault.SettingsWrite, err.Error()), err)
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "settings-*.json")
	if err != nil {
		return fmt.Errorf("%s: %w", fault.Line(fault.SettingsWrite, path), err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // a successful rename leaves nothing to remove
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("%s: %w", fault.Line(fault.SettingsWrite, path), err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("%s: %w", fault.Line(fault.SettingsWrite, path), err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("%s: %w", fault.Line(fault.SettingsWrite, path), err)
	}
	return nil
}
