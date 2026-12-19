package sys

import (
	"os"
	"os/exec"
)

// StartSelf passes paths as literal arguments, including spaces and shell characters.
func StartSelf(args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
