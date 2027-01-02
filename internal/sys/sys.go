// Package sys is where the editor touches the machine: where its settings
// live, reading and writing them, and reading and writing the files the
// window edits. Every other package is free of the OS.
package sys

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"sumi/internal/codec"
	"sumi/internal/fault"
)

// ConfigureRenderer picks the renderer before the window opens. X11/XCB still
// forces software rendering: there Vulkan has to recreate its swapchain on
// every configure during a resize. Wayland keeps Viva's default hardware Vulkan
// (Viva falls back to the CPU renderer by itself when Vulkan is unavailable).
// Explicit renderer choices stay intact for driver troubleshooting.
func ConfigureRenderer() error {
	if runtime.GOOS != "linux" || os.Getenv("VIVA_LINUX_RENDERER") != "" || os.Getenv("VIVA_SOFTWARE_RENDERING") != "" {
		return nil
	}
	if usesWayland(os.Getenv) {
		return nil
	}
	return os.Setenv("VIVA_SOFTWARE_RENDERING", "1")
}

// usesWayland mirrors Viva's Linux runtime backend choice (tryWayland in
// internal/platform/linux/desktop_linux.go), so sumi forces the CPU renderer
// exactly when the window will run on XCB.
func usesWayland(getenv func(string) string) bool {
	if strings.EqualFold(getenv("XDG_SESSION_TYPE"), "x11") && getenv("DISPLAY") != "" {
		return false
	}
	for backend := range strings.SplitSeq(getenv("GDK_BACKEND"), ",") {
		switch strings.TrimSpace(backend) {
		case "x11":
			return false
		case "wayland":
			return true
		case "*":
			return hasWaylandDisplay(getenv)
		}
	}
	return hasWaylandDisplay(getenv)
}

// hasWaylandDisplay reports whether a session names a Wayland display, or has
// no DISPLAY an X server could be reached at.
func hasWaylandDisplay(getenv func(string) string) bool {
	return strings.EqualFold(getenv("XDG_SESSION_TYPE"), "wayland") ||
		getenv("WAYLAND_DISPLAY") != "" || getenv("WAYLAND_SOCKET") != "" || getenv("DISPLAY") == ""
}

// Name is the directory of the settings, under the user's configuration
// directory.
const Name = "sumi"

// wholeLimit is the size past which a file the window reads whole is
// refused: a session of tabs is a few hundred bytes, and a file of many
// megabytes picked by mistake should not be read into memory as one.
const wholeLimit = 4 << 20

// errTooBig is what a file past wholeLimit is refused with.
var errTooBig = errors.New("the file is too big to be read whole")

// ConfigDir is the directory the settings live in: data/config beside the
// executable of a portable copy, else %APPDATA%\sumi on Windows,
// ~/.config/sumi on Linux, or ~/Library/Application Support on macOS. It is
// made when it does not exist.
func ConfigDir() (string, error) {
	dir := PortableConfigDir()
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("no configuration directory: %w", err)
		}
		dir = filepath.Join(base, Name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("no configuration directory: %w", err)
	}
	return dir, nil
}

// DraftsDir is the folder of the recovery copies of unsaved text (ADR-024),
// beside the settings so that a portable copy carries them, made when it is not
// there.
func DraftsDir() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "drafts")
	if err := os.MkdirAll(path, 0o700); err != nil {
		return "", failed(fault.DraftWrite, path, err)
	}
	return path, nil
}

// ClearDrafts deletes every recovery copy: the setting that keeps them was
// turned off, or the window closed with the unsaved text discarded. A folder
// that is already gone is what was wanted either way.
func ClearDrafts() error {
	dir, err := DraftsDir()
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return failed(fault.DraftWrite, dir, err)
	}
	return nil
}

// SettingsFile is the path of sumi.toml.
func SettingsFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sumi.toml"), nil
}

// Remove deletes a file the window made for itself. A file that is already
// gone is not an error: removing it twice leaves what was wanted either way.
func Remove(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Inspect keeps directory handling and size checks on the same stat result.
func Inspect(path string) (fs.FileInfo, error) { return os.Stat(path) }

// ReadHead reads the first n bytes of a file: what tells a text file from a
// binary one before the rest of it is read. A file shorter than n gives what
// it has rather than an error, and a file that cannot be read is an error,
// since the read that follows would say the same.
func ReadHead(path string, n int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, failed(fault.OpenFile, path, err)
	}
	defer f.Close()
	head := make([]byte, n)
	read, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, failed(fault.OpenFile, path, err)
	}
	return head[:read], nil
}

func ReadBytes(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, failed(fault.OpenFile, path, err)
	}
	return data, nil
}

// WriteText writes text to a file the window edits, in enc. It writes a
// temporary file beside the target and renames it into place, so a crash
// mid-write leaves the old file rather than half of a new one; the bytes
// are flushed before the rename, so the new name never points at nothing.
func WriteText(path, text string, enc codec.Encoding) error {
	// Rename would replace the link itself. Only editor saves follow links.
	info, err := os.Lstat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return failed(fault.SaveFile, path, err)
	}
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		target, err := filepath.EvalSymlinks(path)
		if err != nil {
			return failed(fault.SaveFile, path, err)
		}
		path = target
	}
	return publishText(path, text, enc, os.Rename)
}

func publishText(path, value string, enc codec.Encoding, publish func(string, string) error) error {
	write := func(w io.Writer) error {
		if enc == codec.UTF8 || enc == "" {
			_, err := io.WriteString(w, value)
			return err
		}
		data, err := codec.Encode(value, enc)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	return publishAtomic(path, fault.SaveFile, os.ModePerm, write, publish)
}

// ReadWhole is the bytes of a file the window reads whole, such as a
// session: a file that cannot be read, or is too big to be one, is an error
// rather than a half-read file.
func ReadWhole(path string, code fault.Code) ([]byte, error) {
	fail := func(err error) ([]byte, error) { return nil, failed(code, path, err) }
	info, err := os.Stat(path)
	if err != nil {
		return fail(err)
	}
	if info.Size() > wholeLimit {
		return fail(errTooBig)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fail(err)
	}
	return data, nil
}

// WriteWhole writes a file the window holds whole, such as a session, the
// way WriteText writes text: a temporary file beside it, renamed into
// place, with the mode the file had.
func WriteWhole(path string, data []byte, code fault.Code) error {
	return writeAtomic(path, data, code)
}

// failed wraps err with the code and the path a failure is reported under: the
// line reads as the code and what it means, and err is still there to unwrap.
func failed(code fault.Code, path string, err error) error {
	return fmt.Errorf("%s: %w", fault.Line(code, path), err)
}

// CopyFile copies the file at from to to, for the backup a save keeps of the
// file it is about to write (ADR-024): the bytes are streamed, so a file of any
// size is copied with the memory of one buffer.
func CopyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return failed(fault.BackupFile, to, err)
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return failed(fault.BackupFile, to, err)
	}
	return writeAtomicWith(to, fault.BackupFile, info.Mode().Perm(), func(w io.Writer) error {
		_, err := io.Copy(w, in)
		return err
	})
}

// writeAtomic writes data to path through a temporary file beside it, so a
// crash mid-write leaves the old file rather than half of a new one.
func writeAtomic(path string, data []byte, code fault.Code) error {
	return writeAtomicWith(path, code, os.ModePerm, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// writeAtomicWith writes what write gives it to path through a temporary file
// beside it: a crash mid-write leaves the old file rather than half of a new
// one.
func writeAtomicWith(path string, code fault.Code, limit os.FileMode, write func(io.Writer) error) error {
	return publishAtomic(path, code, limit, write, os.Rename)
}

func publishAtomic(path string, code fault.Code, limit os.FileMode, write func(io.Writer) error, publish func(string, string) error) error {
	fail := func(err error) error { return failed(code, path, err) }
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		// Keep the mode the file had: the editor writes the text, not the
		// permissions the user set on it.
		mode = info.Mode().Perm()
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fail(err)
	}
	mode &= limit
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return fail(err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // a successful rename leaves nothing to remove
	if err := write(tmp); err != nil {
		tmp.Close()
		return fail(err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		return fail(err)
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		return fail(err)
	}
	if err := publish(tmpName, path); err != nil {
		return fail(err)
	}
	return nil
}

// ReadConfig distinguishes a missing file from a failed read so startup
// never replaces an inaccessible configuration with defaults.
func ReadConfig(path string) ([]byte, bool, error) {
	data, err := ReadWhole(path, fault.NoSettings)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	return data, err == nil, err
}

func WriteConfig(path string, data []byte) error {
	return writeAtomicWith(path, fault.SettingsWrite, 0600, func(w io.Writer) error { _, err := w.Write(data); return err })
}

// DirEntry is one line of a folder the side pane shows: its name, and
// whether it is a folder rather than a file.
type DirEntry struct {
	Name  string
	IsDir bool
}

// ListDir reads a folder for the side pane: its entries, folders first and
// then files, each in the order the file names compare in, whatever the
// case. It is what the pane shows, not a walk of the tree: a folder is read
// when it is opened.
func ListDir(path string) ([]DirEntry, error) {
	items, err := os.ReadDir(path)
	if err != nil {
		return nil, failed(fault.ReadDir, path, err)
	}
	type keyed struct {
		DirEntry
		key string
	}
	entries := make([]keyed, 0, len(items))
	for _, it := range items {
		entries = append(entries, keyed{DirEntry{Name: it.Name(), IsDir: itIsDir(path, it)}, strings.ToLower(it.Name())})
	}
	slices.SortFunc(entries, func(a, b keyed) int {
		if a.IsDir != b.IsDir {
			if a.IsDir {
				return -1
			}
			return 1
		}
		return strings.Compare(a.key, b.key)
	})
	out := make([]DirEntry, len(entries))
	for i, e := range entries {
		out[i] = e.DirEntry
	}
	return out, nil
}

// itIsDir tells whether an entry is a folder. A link is read rather than
// taken at its word: a shortcut to a folder opens, and one that leads
// nowhere is a file, so the pane does not promise a folder it cannot show.
func itIsDir(dir string, it os.DirEntry) bool {
	switch it.Type() {
	case os.ModeDir:
		return true
	case os.ModeSymlink:
		info, err := os.Stat(filepath.Join(dir, it.Name()))
		return err == nil && info.IsDir()
	}
	return false
}

// Stamp is what a file looked like when the window read it or wrote it: how
// big it was and when it was last written. A file whose stamp is no longer
// the one a tab recorded was written by another program in between, which
// is what the window tells apart from its own saving.
type Stamp struct {
	Size    int64
	Written int64 // nanoseconds since the epoch
}

// Known tells whether the stamp was taken of a file at all: the zero stamp
// is a tab whose file has not been read yet, or is gone.
func (s Stamp) Known() bool { return s != Stamp{} }

// Stat is the stamp of the file at path; a file that is not there is an
// error, which is how the window learns a file went away.
func Stat(path string) (Stamp, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Stamp{}, failed(fault.OpenFile, path, err)
	}
	return Stamp{Size: info.Size(), Written: info.ModTime().UnixNano()}, nil
}
