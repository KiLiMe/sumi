package sys

import (
	"os"
	"path/filepath"
)

// A copy of sumi with a data directory beside the executable is portable:
// its settings and session live in data/config rather than under the user's
// configuration directory, so copying the folder to another machine carries
// them along. The data directory's presence is the whole test; a file that
// happens to be named data is not one.
const dataName = "data"

// executableDir is the folder the program runs from. A variable so a test
// can put a data directory beside a copy it controls.
var executableDir = func() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	// A link is not where the person unzipped: the data directory sits beside
	// the real executable, next to the files it was unpacked with.
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Dir(exe), nil
}

// DataDir is the data directory beside the executable of a portable copy, and
// "" for an installed one.
func DataDir() string {
	dir, err := executableDir()
	if err != nil {
		return ""
	}
	p := filepath.Join(dir, dataName)
	st, err := os.Stat(p)
	if err != nil || !st.IsDir() {
		return ""
	}
	return p
}

// Portable reports whether this copy keeps its files beside itself rather than
// under the user's configuration directory.
func Portable() bool { return DataDir() != "" }

// PortableConfigDir is the settings and session directory of a portable copy:
// data/config. It is "" for an installed copy, which uses the system's
// configuration directory.
func PortableConfigDir() string {
	d := DataDir()
	if d == "" {
		return ""
	}
	return filepath.Join(d, "config")
}
