package sys

import (
	"os"

	"golang.org/x/sys/unix"
)

func publishNew(tmp, dest string) error {
	err := unix.Renameat2(unix.AT_FDCWD, tmp, unix.AT_FDCWD, dest, unix.RENAME_NOREPLACE)
	if err == unix.ENOSYS || err == unix.EINVAL || err == unix.EOPNOTSUPP {
		return os.Link(tmp, dest)
	}
	return err
}
