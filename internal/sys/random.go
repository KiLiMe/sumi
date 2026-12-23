package sys

import (
	"fmt"
	"os"

	"sumi/internal/fault"
)

// RandomFile is a file open for paged reading. The window keeps only this
// handle and a sparse line index for a large file, not its bytes.
type RandomFile struct {
	file *os.File
	size int64
}

// OpenRandom opens path for random access without reading its contents.
func OpenRandom(path string) (*RandomFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, failed(fault.OpenFile, path, err)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		if err == nil {
			err = fmt.Errorf("not a regular file")
		}
		return nil, failed(fault.OpenFile, path, err)
	}
	return &RandomFile{file: f, size: info.Size()}, nil
}

func (f *RandomFile) ReadAt(p []byte, off int64) (int, error) { return f.file.ReadAt(p, off) }
func (f *RandomFile) Size() int64                             { return f.size }
func (f *RandomFile) Close() error                            { return f.file.Close() }
