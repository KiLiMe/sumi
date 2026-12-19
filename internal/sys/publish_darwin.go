package sys

import "golang.org/x/sys/unix"

func publishNew(tmp, dest string) error { return unix.RenamexNp(tmp, dest, unix.RENAME_EXCL) }
