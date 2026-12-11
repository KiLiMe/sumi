package sys

import (
	"os"
	"path/filepath"
	"testing"
)

// withExecutableDir makes the process look like it runs from dir, where a
// portable copy's data directory would be.
func withExecutableDir(t *testing.T, dir string) {
	t.Helper()
	old := executableDir
	executableDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { executableDir = old })
}

// TestPortableConfigDir: a directory named data beside the executable makes
// the copy portable, and settings and sessions move into data/config.
func TestPortableConfigDir(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, dataName)
	if err := os.Mkdir(data, 0o755); err != nil {
		t.Fatal(err)
	}
	withExecutableDir(t, root)

	if !Portable() {
		t.Fatal("Portable() = false with a data directory beside the exe")
	}
	if got := DataDir(); got != data {
		t.Errorf("DataDir() = %q, want %q", got, data)
	}
	want := filepath.Join(data, "config")
	if got := PortableConfigDir(); got != want {
		t.Errorf("PortableConfigDir() = %q, want %q", got, want)
	}
	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir: %v", err)
	}
	if dir != want {
		t.Errorf("ConfigDir() = %q, want %q", dir, want)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Errorf("ConfigDir did not make %q: %v", dir, err)
	}
	settings, err := SettingsFile()
	if err != nil {
		t.Fatalf("SettingsFile: %v", err)
	}
	if want := filepath.Join(dir, "settings.json"); settings != want {
		t.Errorf("SettingsFile() = %q, want %q", settings, want)
	}
}

// TestInstalledConfigDir: without a data directory, the files stay where an
// installed app keeps them, under the user's configuration directory.
func TestInstalledConfigDir(t *testing.T) {
	root := t.TempDir()
	withExecutableDir(t, root)
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	t.Setenv("HOME", base)
	t.Setenv("APPDATA", base)

	if Portable() {
		t.Fatal("Portable() = true with no data directory beside the exe")
	}
	if got := PortableConfigDir(); got != "" {
		t.Errorf("PortableConfigDir() = %q, want no override", got)
	}
	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir: %v", err)
	}
	if want := filepath.Join(base, Name); dir != want {
		t.Errorf("ConfigDir() = %q, want %q", dir, want)
	}
	// What "portable" means is a directory: a file named data says nothing.
	if err := os.WriteFile(filepath.Join(root, dataName), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if Portable() {
		t.Error("Portable() = true for a file named data")
	}
}
