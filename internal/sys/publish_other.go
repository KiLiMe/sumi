//go:build !linux && !darwin && !windows

package sys

import "os"

func publishNew(tmp, dest string) error { return os.Link(tmp, dest) }
