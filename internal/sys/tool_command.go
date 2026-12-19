package sys

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// StartProgram keeps user arguments separate from the executable name.
func StartProgram(name string, args []string) error {
	cmd := exec.Command(name, args...)
	if runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(cmd.Path), ".exe") {
		return exec.ErrNotFound
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
