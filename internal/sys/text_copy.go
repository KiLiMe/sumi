package sys

import (
	"errors"
	"os"

	"sumi/internal/codec"
)

// CopyDestination refuses links so an overwrite cannot redirect a copy to its source.
func CopyDestination(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err == nil && !info.Mode().IsRegular() {
		return nil, &os.PathError{Op: "save", Path: path, Err: os.ErrInvalid}
	}
	return info, err
}

func WriteTextCopy(path, value string, enc codec.Encoding, confirmed os.FileInfo) error {
	return publishText(path, value, enc, func(tmp, dest string) error {
		// The destination may have appeared since the save dialog closed.
		if confirmed == nil {
			return publishNew(tmp, dest)
		}
		now, err := CopyDestination(dest)
		if err != nil {
			return err
		}
		if now == nil || !os.SameFile(confirmed, now) || now.Size() != confirmed.Size() || !now.ModTime().Equal(confirmed.ModTime()) {
			return os.ErrExist
		}
		return os.Rename(tmp, dest)
	})
}
