// Package session reads and writes a session file: the list of files a
// window had open, in the order its tabs had them. It is a pure package,
// like internal/store: it takes bytes and gives bytes back, and internal/app
// does the reading and the writing.
package session

import (
	"encoding/json"
	"fmt"
)

// Version is the format this package writes. Version 1 named its files
// without their carets, version 2 without the encoding and the scheme the
// window was told to use, and version 3 without the zoom of the text; those
// files are still read, and written again as version 4.
const Version = 4

// File is one file a session holds: where it is, where the caret was, and what
// the window was told about how to read and write it.
type File struct {
	// Path is the file, as an absolute path.
	Path string `json:"path"`
	// Viva counts runes, including for a backwards selection.
	Caret int   `json:"caret,omitempty"`
	View  *View `json:"view,omitempty"`
	// Encoding is how the file is written, as the status bar names it. It is
	// the encoding the window had, which a re-read of the file might pick
	// differently: "" leaves the choice to the file, as it was before the
	// window was told.
	Encoding string `json:"encoding,omitempty"`
	// Language is the scheme the tab was read with, when the user picked one:
	// a scheme a file's name and text do not lead to cannot be found again.
	// "" leaves it to the file.
	Language string `json:"language,omitempty"`
	// Zoom is how large the text of the tab was drawn, in percent of the size
	// of the settings. It is the tab's own, and the settings do not say it
	// (ADR-025); omitted, and the size of the settings is what it was.
	Zoom int `json:"zoom,omitempty"`
}

// View is optional so sessions without a selection or scroll offset retain
// their existing representation. An anchor of zero is a real selection.
type View struct {
	Anchor int     `json:"anchor"`
	X      float32 `json:"x,omitempty"`
	Y      float32 `json:"y,omitempty"`
}

// UnmarshalJSON reads a File, and also the bare path a version 1 session
// wrote in its place: a session the window wrote before carets were kept is
// still a session the user can open.
func (f *File) UnmarshalJSON(data []byte) error {
	var path string
	if err := json.Unmarshal(data, &path); err == nil {
		*f = File{Path: path}
		return nil
	}
	type plain File
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*f = File(p)
	return nil
}

// Session is what a session file holds.
type Session struct {
	// Version is the format of the file, Version for a file this package
	// writes.
	Version int `json:"version"`
	// Files are the files the window had open, in the order of its tabs.
	Files []File `json:"files"`
	// Active is the tab that was in front, an index into Files.
	Active   int      `json:"active"`
	Folder   string   `json:"folder,omitempty"`
	Expanded []string `json:"expanded,omitempty"`
}

// Parse reads a session file. A file that is not JSON, or is not a session
// of a version this package knows, is an error: opening a session means
// opening the files it names, and a file that cannot be read must not be
// quietly read as an empty one.
func Parse(data []byte) (Session, error) {
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return Session{}, err
	}
	// Older versions are read as far as they go: their files have no carets
	// (1), no encoding or scheme (2), and no zoom (3). A newer one is not read
	// at all: its fields may mean something else.
	if s.Version < 1 || s.Version > Version {
		return Session{}, fmt.Errorf("session version %d, want %d or older", s.Version, Version)
	}
	s = s.Clean()
	return s, nil
}

// Marshal writes the session as the file holds it, one entry per line and a
// newline at the end.
func Marshal(s Session) ([]byte, error) {
	s = s.Clean()
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Clean drops what a session cannot hold: an empty path, which names no
// file, and a repeat, which would open a second tab of a file the window
// already has one tab of. The version is set and Active is kept inside the
// list, since a hand-written file may say anything.
func (s Session) Clean() Session {
	s.Version = Version
	files := make([]File, 0, len(s.Files))
	seen := make(map[string]bool, len(s.Files))
	for _, f := range s.Files {
		if f.Path == "" || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		if f.Caret < 0 {
			f.Caret = 0
		}
		files = append(files, f)
	}
	s.Files = files
	if s.Active < 0 || s.Active >= len(files) {
		s.Active = 0
	}
	return s
}
